package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type OrderInput struct {
	CustomerID string `json:"customer_id" jsonschema:"Customer identifier"`
}

type Order struct {
	ID     string  `json:"id"`
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}

type OrderOutput struct {
	CustomerID string  `json:"customer_id"`
	Orders     []Order `json:"orders"`
}

type CustomerInput struct {
	CustomerID string `json:"customer_id" jsonschema:"Customer identifier"`
}

type CustomerOutput struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
}

func getOrders(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input OrderInput,
) (*mcp.CallToolResult, OrderOutput, error) {

	return nil, OrderOutput{
		CustomerID: input.CustomerID,
		Orders: []Order{
			{
				ID:     "ORD-001",
				Amount: 120.50,
				Status: "completed",
			},
			{
				ID:     "ORD-002",
				Amount: 75.00,
				Status: "pending",
			},
		},
	}, nil
}

func getCustomer(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input CustomerInput,
) (*mcp.CallToolResult, CustomerOutput, error) {

	return nil, CustomerOutput{
		ID:   input.CustomerID,
		Name: "John Smith",
		City: "Amsterdam",
	}, nil
}

func main() {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "orders-mcp-server",
			Version: "1.0.0",
		},
		nil,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_orders",
			Description: "Get orders belonging to a customer",
		},
		getOrders,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_customer",
			Description: "Get customer information by customer ID",
		},
		getCustomer,
	)

	log.Println("MCP server started")

	if err := server.Run(
		context.Background(),
		&mcp.StdioTransport{},
	); err != nil {
		log.Fatal(err)
	}
}