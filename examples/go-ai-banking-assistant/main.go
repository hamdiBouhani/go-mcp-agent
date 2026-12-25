package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"time"
)

// minorUnits avoids float64 calculations. Money in this application is stored
// and calculated as integer cents, for example 142.35 EUR is 14235 cents.
type minorUnits int64

// account represents a synthetic bank account. ownerUserID is checked by every
// banking operation, so the model and HTTP caller cannot select another owner.
type account struct {
	ID          string     `json:"id"`
	OwnerUserID string     `json:"owner_user_id"`
	Currency    string     `json:"currency"`
	Balance     minorUnits `json:"balance_minor"`
}

// transaction is immutable synthetic transaction history.
type transaction struct {
	ID         string     `json:"id"`
	AccountID  string     `json:"account_id"`
	Amount     minorUnits `json:"amount_minor"`
	Currency   string     `json:"currency"`
	Merchant   string     `json:"merchant"`
	Category   string     `json:"category"`
	OccurredAt time.Time  `json:"occurred_at"`
}

// categoryTotal is a deterministic spending result produced by Go.
type categoryTotal struct {
	Category string     `json:"category"`
	Amount   minorUnits `json:"amount_minor"`
}

// spendingSummary contains only calculated values, never model estimates.
type spendingSummary struct {
	AccountID  string          `json:"account_id"`
	Currency   string          `json:"currency"`
	Month      string          `json:"month"`
	TotalSpent minorUnits      `json:"total_spent_minor"`
	Categories []categoryTotal `json:"categories"`
}

// bankService owns the synthetic data and performs authorization in Go.
type bankService struct {
	accounts     map[string]account
	transactions []transaction
}

var errNotFound = errors.New("account not found")
var errForbidden = errors.New("account access denied")

// newBankService creates fixed synthetic fixtures. This is intentionally
// in-memory so the MVP can run without a database.
func newBankService() *bankService {
	return &bankService{
		accounts: map[string]account{
			"acct-001": {
				ID:          "acct-001",
				OwnerUserID: "demo-user-001",
				Currency:    "EUR",
				Balance:     245678,
			},
		},
		transactions: []transaction{
			{ID: "txn-001", AccountID: "acct-001", Amount: -4235, Currency: "EUR", Merchant: "Fresh Market", Category: "Groceries", OccurredAt: time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)},
			{ID: "txn-002", AccountID: "acct-001", Amount: -5500, Currency: "EUR", Merchant: "Metro Transit", Category: "Transport", OccurredAt: time.Date(2026, 12, 5, 8, 30, 0, 0, time.UTC)},
			{ID: "txn-003", AccountID: "acct-001", Amount: -6200, Currency: "EUR", Merchant: "Town Electricity", Category: "Utilities", OccurredAt: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)},
			{ID: "txn-004", AccountID: "acct-001", Amount: 350000, Currency: "EUR", Merchant: "Fictional Salary", Category: "Income", OccurredAt: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)},
			{ID: "txn-005", AccountID: "acct-001", Amount: -10000, Currency: "EUR", Merchant: "Central Rent", Category: "Housing", OccurredAt: time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)},
		},
	}
}

// getAccount first verifies ownership, then returns the balance.
func (b *bankService) getAccount(userID, accountID string) (account, error) {
	value, exists := b.accounts[accountID]
	if !exists {
		return account{}, errNotFound
	}
	if value.OwnerUserID != userID {
		return account{}, errForbidden
	}
	return value, nil
}

// listTransactions validates account ownership and returns a small deterministic
// result ordered newest first.
func (b *bankService) listTransactions(userID, accountID string, limit int) ([]transaction, error) {
	if _, err := b.getAccount(userID, accountID); err != nil {
		return nil, err
	}
	if limit < 1 {
		return nil, errors.New("limit must be at least 1")
	}
	if limit > 100 {
		return nil, errors.New("limit must not exceed 100")
	}

	result := make([]transaction, 0, limit)
	for i := 0; i < len(b.transactions) && len(result) < limit; i++ {
		if b.transactions[i].AccountID == accountID {
			result = append(result, b.transactions[i])
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].OccurredAt.After(result[j].OccurredAt)
	})
	return result, nil
}

// spendingSummary computes totals in Go. Negative amounts are expenses and
// positive amounts such as salary are intentionally excluded.
func (b *bankService) spendingSummary(userID, accountID, month string) (spendingSummary, error) {
	ownerAccount, err := b.getAccount(userID, accountID)
	if err != nil {
		return spendingSummary{}, err
	}
	if _, err := time.Parse("2006-01", month); err != nil {
		return spendingSummary{}, errors.New("month must use YYYY-MM")
	}

	totals := make(map[string]minorUnits)
	var grandTotal minorUnits
	for _, item := range b.transactions {
		if item.AccountID != accountID {
			continue
		}
		if item.OccurredAt.Format("2006-01") != month {
			continue
		}
		if item.Amount >= 0 {
			continue
		}

		expense := -item.Amount
		totals[item.Category] += expense
		grandTotal += expense
	}

	categories := make([]categoryTotal, 0, len(totals))
	for category, amount := range totals {
		categories = append(categories, categoryTotal{
			Category: category,
			Amount:   amount,
		})
	}

	// Map iteration is random; sorting makes API and MCP responses reproducible.
	sortCategoryTotals(categories)
	return spendingSummary{
		AccountID:  accountID,
		Currency:   ownerAccount.Currency,
		Month:      month,
		TotalSpent: grandTotal,
		Categories: categories,
	}, nil
}

// sortCategoryTotals orders categories alphabetically for stable responses.
func sortCategoryTotals(values []categoryTotal) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j].Category < values[j-1].Category; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// formatMoney converts minor units to a human-readable decimal string.
// It never converts money to float64, avoiding rounding errors.
func formatMoney(currency string, amount minorUnits) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = -amount
	}
	return fmt.Sprintf("%s%s %d.%02d", sign, currency, amount/100, amount%100)
}

// main starts either the HTTP MVP or the local read-only MCP server.
// Run the HTTP API with:
//
//	go run ./
//
// Run the MCP server with:
//
//	go run ./ --mcp
func main() {
	bank := newBankService()

	// A --mcp flag keeps MCP protocol output on stdio separate from HTTP logs.
	if len(os.Args) > 1 && os.Args[1] == "--mcp" {
		if err := runMCPServer(bank); err != nil {
			log.Fatal(err)
		}
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/chat", chatHandler(bank))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	address := os.Getenv("BANK_API_ADDR")
	if address == "" {
		address = ":8080"
	}
	server := &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	log.Printf("banking API listening on %s", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
