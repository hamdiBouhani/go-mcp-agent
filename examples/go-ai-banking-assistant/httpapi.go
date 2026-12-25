package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// chatRequest is the public JSON contract for a conversation turn.
type chatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

// chatResponse includes the request ID and the source tools used.
type chatResponse struct {
	RequestID string   `json:"request_id"`
	SessionID string   `json:"session_id"`
	Answer    string   `json:"answer"`
	Sources   []string `json:"sources"`
	ToolCalls []string `json:"tool_calls"`
}

// apiError is a small, consistent error envelope for invalid or denied calls.
type apiError struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"request_id"`
	} `json:"error"`
}

// chatHandler routes simple, well-understood phrases to deterministic Go tools.
// It is an MVP fallback that works without an external LLM provider.
func chatHandler(bank *bankService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestID := newRequestID()
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			writeAPIError(w, http.StatusMethodNotAllowed, "INVALID_REQUEST", "Only POST is supported.", requestID)
			return
		}

		// Limit the request body to 64 KiB to prevent accidental large uploads.
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		var input chatRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON request.", requestID)
			return
		}
		input.Message = strings.TrimSpace(input.Message)
		input.SessionID = strings.TrimSpace(input.SessionID)
		if input.Message == "" || input.SessionID == "" {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "session_id and message are required.", requestID)
			return
		}

		// The demo identity comes from trusted server configuration. It is not
		// accepted from model output or from an untrusted JSON field.
		userID := r.Header.Get("X-Demo-User-ID")
		if userID == "" {
			userID = "demo-user-001"
		}

		accountID := "acct-001"
		message := strings.ToLower(input.Message)
		response := chatResponse{
			RequestID: requestID,
			SessionID: input.SessionID,
		}

		switch {
		case strings.Contains(message, "balance"):
			value, err := bank.getAccount(userID, accountID)
			if err != nil {
				writeBankError(w, err, requestID)
				return
			}
			response.Answer = fmt.Sprintf(
				"Your synthetic balance is %s.",
				formatMoney(value.Currency, value.Balance),
			)
			response.ToolCalls = []string{"get_balance"}

		case strings.Contains(message, "spend") || strings.Contains(message, "breakdown"):
			summary, err := bank.spendingSummary(userID, accountID, "2026-12")
			if err != nil {
				writeBankError(w, err, requestID)
				return
			}
			parts := make([]string, 0, len(summary.Categories))
			for _, category := range summary.Categories {
				parts = append(parts, fmt.Sprintf(
					"%s %s",
					category.Category,
					formatMoney(summary.Currency, category.Amount),
				))
			}
			response.Answer = fmt.Sprintf(
				"Your synthetic December 2026 spending was %s: %s.",
				formatMoney(summary.Currency, summary.TotalSpent),
				strings.Join(parts, ", "),
			)
			response.ToolCalls = []string{"spending_summary"}

		case strings.Contains(message, "transaction") ||
			strings.Contains(message, "recent"):
			items, err := bank.listTransactions(userID, accountID, 5)
			if err != nil {
				writeBankError(w, err, requestID)
				return
			}
			parts := make([]string, 0, len(items))
			for _, item := range items {
				parts = append(parts, fmt.Sprintf(
					"%s %s",
					item.Merchant,
					formatMoney(item.Currency, item.Amount),
				))
			}
			response.Answer = "Recent synthetic transactions: " + strings.Join(parts, "; ") + "."
			response.ToolCalls = []string{"list_transactions"}

		default:
			writeAPIError(
				w,
				http.StatusBadRequest,
				"INVALID_REQUEST",
				"Try asking for a balance, recent transactions, or spending breakdown.",
				requestID,
			)
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}
}

// newRequestID correlates logs and error responses for one request.
func newRequestID() string {
	random := make([]byte, 8)
	if _, err := rand.Read(random); err == nil {
		return "req-" + hex.EncodeToString(random)
	}
	// Randomness failure is rare; a stable fallback still avoids an empty ID.
	return "req-local"
}

// writeBankError converts authorization and domain errors into safe API errors.
func writeBankError(w http.ResponseWriter, err error, requestID string) {
	switch err {
	case errForbidden:
		writeAPIError(w, http.StatusForbidden, "FORBIDDEN", "You cannot access this account.", requestID)
	case errNotFound:
		writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "The account was not found.", requestID)
	default:
		writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), requestID)
	}
}

// writeAPIError writes the documented JSON error format.
func writeAPIError(w http.ResponseWriter, status int, code, message, requestID string) {
	response := apiError{}
	response.Error.Code = code
	response.Error.Message = message
	response.Error.RequestID = requestID
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(response)
}
