# go-ai-banking-assistant

This example implements a small, synthetic MVP from the PRD. It uses integer
minor currency units, server-side account ownership checks, a JSON HTTP chat
endpoint, and a read-only MCP server.

No real money, credentials, or customer data are used.

## Run the HTTP API

```powershell
go run ./examples/go-ai-banking-assistant
```

The API listens on `http://localhost:8080` by default. Set `BANK_API_ADDR`
to change the address.

### Try a request

```powershell
$body = @{
  session_id = "demo-session-001"
  message = "What is my balance?"
} | ConvertTo-Json

Invoke-RestMethod `
  -Uri "http://localhost:8080/api/v1/chat" `
  -Method Post `
  -ContentType "application/json" `
  -Body $body
```

Supported questions are account balance, recent transactions, and a December
2026 spending breakdown.

## Run the MCP server

```powershell
go run ./examples/go-ai-banking-assistant --mcp
```

The MCP server exposes:

- `get_balance`
- `list_transactions`
- `spending_summary`

All tools operate only on the synthetic `demo-user-001` account.

## Run tests

```powershell
go test ./examples/go-ai-banking-assistant
```
