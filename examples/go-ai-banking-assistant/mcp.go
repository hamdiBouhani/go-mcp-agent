package main

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// balanceInput is deliberately small. Account ownership is enforced by the
// trusted demo user, not by model-generated account authorization fields.
type balanceInput struct {
	AccountID string `json:"account_id" jsonschema:"Synthetic account identifier"`
}

type balanceOutput struct {
	AccountID string     `json:"account_id"`
	Currency  string     `json:"currency"`
	Balance   minorUnits `json:"balance_minor"`
}

type transactionInput struct {
	AccountID string `json:"account_id" jsonschema:"Synthetic account identifier"`
	Limit     int    `json:"limit" jsonschema:"Maximum number of transactions"`
}

type transactionOutput struct {
	AccountID    string        `json:"account_id"`
	Transactions []transaction `json:"transactions"`
}

type summaryInput struct {
	AccountID string `json:"account_id" jsonschema:"Synthetic account identifier"`
	Month     string `json:"month" jsonschema:"Month in YYYY-MM format"`
}

// getBalance exposes a read-only MCP operation. The hard-coded demo user
// represents server-established authentication context for this educational app.
func getBalance(bank *bankService) func(context.Context, *mcp.CallToolRequest, balanceInput) (*mcp.CallToolResult, balanceOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input balanceInput) (*mcp.CallToolResult, balanceOutput, error) {
		value, err := bank.getAccount("demo-user-001", input.AccountID)
		if err != nil {
			return nil, balanceOutput{}, err
		}
		return nil, balanceOutput{
			AccountID: value.ID,
			Currency:  value.Currency,
			Balance:   value.Balance,
		}, nil
	}
}

// listTransactionItems is the MCP wrapper for the authorized domain service.
func listTransactionItems(bank *bankService) func(context.Context, *mcp.CallToolRequest, transactionInput) (*mcp.CallToolResult, transactionOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input transactionInput) (*mcp.CallToolResult, transactionOutput, error) {
		items, err := bank.listTransactions("demo-user-001", input.AccountID, input.Limit)
		if err != nil {
			return nil, transactionOutput{}, err
		}
		return nil, transactionOutput{
			AccountID:    input.AccountID,
			Transactions: items,
		}, nil
	}
}

// spendingSummaryTool exposes the deterministic category calculation over MCP.
func spendingSummaryTool(bank *bankService) func(context.Context, *mcp.CallToolRequest, summaryInput) (*mcp.CallToolResult, spendingSummary, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input summaryInput) (*mcp.CallToolResult, spendingSummary, error) {
		summary, err := bank.spendingSummary("demo-user-001", input.AccountID, input.Month)
		if err != nil {
			return nil, spendingSummary{}, err
		}
		return nil, summary, nil
	}
}

// runMCPServer creates an MCP server and exposes only the three read-only tools
// defined by the PRD. Stdio is useful because an MCP client can launch the
// server as a local subprocess.
func runMCPServer(bank *bankService) error {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "go-ai-banking-assistant",
			Version: "1.0.0",
		},
		nil,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_balance",
			Description: "Get the balance of an authorized synthetic account",
		},
		getBalance(bank),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "list_transactions",
			Description: "List recent transactions for an authorized synthetic account",
		},
		listTransactionItems(bank),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "spending_summary",
			Description: "Calculate a deterministic monthly spending summary",
		},
		spendingSummaryTool(bank),
	)

	return server.Run(context.Background(), &mcp.StdioTransport{})
}
