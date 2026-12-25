# go-mcp-agent

## Run the agent

The agent uses OpenAI's Responses API and requires an OpenAI API key. The
default model is `gpt-6.3-astra`; set `OPENAI_MODEL` to use another model
available to your account. `OPENAI_BASE_URL` is optional and defaults to
`https://api.openai.com/v1`.

In PowerShell:

```powershell
$env:OPENAI_API_KEY = "your-api-key"
go run ./cmd/agent "Find customer CUST-123 orders"
```

See [OpenAI's model list](https://developers.openai.com/api/docs/models) for
current model IDs.