# Agent execution flow

```mermaid
flowchart TD
    U[User question] --> A[cmd/agent starts with a 2-minute context]
    A --> M[Launch MCP server over stdio]
    M --> C[Connect MCP client session]
    C --> O[Create orchestrator]
    O --> E{OPENAI_API_KEY set?}
    E -- No --> X[Exit with configuration error]
    E -- Yes --> CFG[Read OPENAI_MODEL and OPENAI_BASE_URL<br/>defaults: gpt-6.3-astra and OpenAI API]
    CFG --> D[Discover MCP tools]
    D --> AL[Keep allowlisted tools<br/>get_orders and get_customer]
    AL --> Q[Add question to Responses API input]
    Q --> R[POST /responses with instructions and tool definitions]
    R --> S{Response completed?}
    S -- No --> ERR[Return API or response-status error]
    S -- Yes --> F{Function calls returned?}
    F -- No --> FINAL[Print assistant text]
    F -- Yes --> L{Tool-call limit exceeded?}
    L -- Yes --> ERR
    L -- No --> V{Each call has a call ID and name?}
    V -- No --> ERR
    V -- Yes --> T[Execute allowlisted tool through MCP<br/>15-second tool timeout]
    T --> OUT[Append function_call_output to input]
    OUT --> Q
    D -. Discovery or connection error .-> ERR
```

## Runtime notes

- The agent process starts `go run ./cmd/server` as its MCP stdio subprocess.
- `OPENAI_API_KEY` is required. `OPENAI_MODEL` defaults to `gpt-6.3-astra`;
  `OPENAI_BASE_URL` defaults to `https://api.openai.com/v1`.
- Each OpenAI request has a 60-second HTTP timeout. The agent's overall context
  deadline is 2 minutes.
- The orchestrator executes at most 10 tool calls per question. Tool results
  are returned to the model, which may request more tools before producing a
  final answer.
- Tool names outside the explicit `get_orders` / `get_customer` allowlist are
  not executed.
