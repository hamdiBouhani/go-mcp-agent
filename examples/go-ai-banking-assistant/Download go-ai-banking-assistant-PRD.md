# Product Requirements Document (PRD)

# go-ai-banking-assistant

**Version:** 1.0  
**Status:** Draft  
**Product type:** Educational, portfolio-ready AI banking assistant  
**Primary language:** Go  
**Data policy:** Synthetic banking data only

## 1. Executive Summary

`go-ai-banking-assistant` is a Go-based conversational banking assistant that demonstrates production-oriented AI engineering patterns. Users can ask about fictional accounts and transactions, analyse spending, and search banking policy documents. The system uses an LLM for natural-language interaction, tool calling for deterministic backend operations, MCP for exposing tools, RAG for document-grounded answers, and optional agent orchestration for multi-step workflows.

The project is a **simulation**, not a regulated banking product. No real bank integrations, real money movement, or actual customer data are in scope.

## 2. Problem Statement

Developers learning AI systems often see isolated examples of prompts, tools, RAG, and agents without understanding how they fit together in a secure, testable Go backend. This project offers one cohesive codebase that can be built in stages, tested locally, and used to demonstrate engineering skills.

## 3. Goals and Success Criteria

### Goals
1. Demonstrate LLM integration and structured outputs in Go.
2. Implement reliable function calling with schema validation and explicit authorisation.
3. Expose read-only banking operations through an MCP server.
4. Answer policy questions using RAG with citations to source documents.
5. Implement bounded, observable multi-step agent workflows.
6. Apply testing, tracing, metrics, security controls, and reproducible local deployment.

### Proposed acceptance targets (project goals, not existing performance claims)
- All critical deterministic business rules covered by automated tests.
- At least 90% pass rate on a curated evaluation set of 50 synthetic banking questions before an MVP release.
- 100% of account-data tool calls enforce server-side user/account access checks.
- 100% of policy answers identify supporting document references or explicitly say the answer is unknown.
- Zero real-money transfer functionality.
- Local setup and smoke tests documented and repeatable on Windows PowerShell.

## 4. Target Users

- **Primary:** Go developers learning AI engineering through implementation.
- **Secondary:** Reviewers and hiring teams evaluating Go architecture, security, and AI integration.
- **Demo persona:** A fictional customer with synthetic accounts, transactions, and banking policy questions.

## 5. Scope

### In scope
- Synthetic accounts and transaction history.
- Conversational balance and transaction queries.
- Spending categorisation and summaries.
- Structured LLM outputs and function calling.
- MCP server exposing authorised read-only tools.
- Policy-document ingestion, embeddings, vector retrieval, and RAG.
- Optional hybrid retrieval and reranking.
- Bounded agent execution and reporting delegation.
- Session state, approval demonstration for simulated actions, and observability.
- Automated unit, integration, contract, security, and LLM evaluation tests.

### Out of scope
- Real bank connectivity or production financial advice.
- Real payments, transfers, or irreversible account changes.
- Storing genuine credentials, personal financial data, or customer records.
- Autonomous actions without server-side policy enforcement.
- Claims of regulatory compliance or suitability for production banking.

## 6. User Stories and Acceptance Criteria

| ID | User story | Acceptance criteria | Priority |
|---|---|---|---|
| US-01 | As a demo user, I can ask for my account balance. | Correct synthetic balance; access checks enforced; errors handled. | P0 |
| US-02 | I can list recent transactions. | Date, limit, and account filters validated; deterministic ordering. | P0 |
| US-03 | I can ask for a monthly spending breakdown. | Totals computed in Go, not invented by the LLM; currency displayed. | P0 |
| US-04 | I can ask questions about fictional banking policies. | Response grounded in retrieved passages with document references. | P1 |
| US-05 | I can continue a conversation with follow-up filters. | Session preserves relevant filters; no cross-user leakage. | P1 |
| US-06 | An agent can coordinate several read-only tools. | Tool allowlist, step limit, timeout, and audit trail applied. | P1 |
| US-07 | A reporting agent can generate a synthetic spending report. | Structured hand-off and deterministic report calculations. | P2 |
| US-08 | I can request a simulated transfer. | No transfer occurs; any simulated execution requires verified approval. | P2 |
| US-09 | As a developer, I can diagnose an LLM request. | Trace spans, latency, token usage when available, and error metrics. | P1 |
| US-10 | As a developer, I can evaluate changes. | Versioned evaluation dataset and repeatable pass/fail reporting. | P1 |

## 7. Functional Requirements

### FR-01: Conversational API
- `POST /api/v1/chat` accepts a session ID and user message.
- Returns assistant response, optional source references, and request ID.
- Rejects invalid payloads; applies request timeouts and size limits.
- Authentication context is established by the backend, never trusted from model-generated arguments.

### FR-02: Banking domain API
- Read account balance and account details from synthetic data.
- List transactions by account and date range with pagination.
- Compute spending totals and categories using deterministic Go services.
- Use integer minor currency units or decimal-safe arithmetic, never `float64` for monetary calculations.

### FR-03: LLM gateway
- Provider abstraction for chat, structured output, and tool calling.
- Configurable model and credentials via environment variables.
- Tool-call arguments validated against JSON schemas.
- Safe handling of malformed model responses, rate limits, and provider errors.
- Bounded retries only for retryable operations.

### FR-04: MCP server
- Expose `get_balance`, `list_transactions`, and `spending_summary` as read-only MCP tools.
- Define clear input/output schemas and error responses.
- Carry authenticated identity through trusted transport/context.
- Enforce permissions within each tool handler.
- Provide a local MCP client smoke test.

### FR-05: RAG and document search
- Ingest fictional Markdown/PDF policy documents.
- Extract text, split into chunks, generate embeddings, and store source metadata.
- Store embeddings in PostgreSQL with pgvector.
- Retrieve top matching chunks and include references in responses.
- Treat retrieved content as untrusted data, not instructions.
- Support re-indexing when documents change.

### FR-06: Agent orchestration
- Support a controlled loop: model decision -> validated tool call -> result -> final response.
- Enforce tool allowlists, maximum steps, deadlines, and cancellation.
- Persist bounded conversation state with user ownership.
- Require explicit authenticated approval for any future simulated state-changing action.

### FR-07: Evaluation and monitoring
- Capture request and tool traces using OpenTelemetry.
- Track latency, tool failures, and token usage when reported by the provider.
- Provide an evaluation runner for expected tools, arithmetic accuracy, groundedness, and refusal cases.
- Redact secrets and sensitive payloads from logs and traces.

## 8. Non-Functional Requirements

- **Security:** Deny by default; least-privilege tool access; no model-controlled authorisation.
- **Reliability:** Graceful provider failures; bounded retries; idempotency for any future write actions.
- **Performance:** Define latency budgets after baseline measurements; expose per-stage timings.
- **Maintainability:** Interfaces at external boundaries; small packages; table-driven tests.
- **Portability:** Docker Compose for local services; PowerShell setup instructions.
- **Privacy:** Synthetic data only; secrets via environment variables; configurable retention.
- **Observability:** Correlation IDs, structured logs, distributed tracing, basic metrics.

## 9. Proposed Architecture

```text
Client / CLI
    |
    v
Go HTTP API (Gin or net/http)
    |
    +--> Auth and session middleware
    |
    v
Conversation / Agent Orchestrator
    |             |
    |             +--> LLM Provider Adapter
    |
    +--> Tool Registry / MCP Client
    |             |
    |             +--> Go MCP Server
    |                       |
    |                       +--> Banking Domain Services
    |                                  |
    |                                  +--> PostgreSQL (synthetic data)
    |
    +--> RAG Service
                  |
                  +--> Embedding Adapter
                  +--> PostgreSQL + pgvector

OpenTelemetry spans and metrics across request boundaries
```

### Architectural principles
- The LLM proposes actions; Go services validate and execute them.
- Monetary calculations, permissions, and state changes remain deterministic.
- MCP is a protocol boundary, not an authorisation system.
- RAG retrieves evidence; it does not guarantee truth or prevent prompt injection.
- Start as a modular monolith plus MCP server; split into services only when justified.

## 10. Suggested Repository Layout

```text
go-ai-banking-assistant/
├── cmd/
│   ├── api/main.go
│   ├── mcp-server/main.go
│   ├── ingest/main.go
│   └── eval/main.go
├── internal/
│   ├── config/
│   ├── httpapi/
│   ├── auth/
│   ├── banking/
│   ├── llm/
│   ├── tools/
│   ├── mcp/
│   ├── rag/
│   ├── agents/
│   ├── sessions/
│   ├── storage/
│   └── telemetry/
├── migrations/
├── docs/policies/
├── testdata/
│   ├── fixtures/
│   └── evaluations/
├── deploy/
│   └── compose.yaml
├── .env.example
├── go.mod
├── Makefile
└── README.md
```

## 11. Data Model (Initial)

| Entity | Key fields | Notes |
|---|---|---|
| DemoUser | id, display_name | Fictional user only. |
| Account | id, owner_user_id, currency, balance_minor | Balance in minor units. |
| Transaction | id, account_id, amount_minor, currency, merchant, category, occurred_at | Signed amounts; immutable demo history. |
| Conversation | id, owner_user_id, created_at, expires_at | Session ownership and retention. |
| Message | id, conversation_id, role, content, created_at | Redacted or synthetic only. |
| Document | id, title, version, source_path | Fictional policy source. |
| DocumentChunk | id, document_id, chunk_index, content, embedding | pgvector dimension configured to model. |
| ToolAudit | id, user_id, tool_name, outcome, request_id, created_at | Avoid logging sensitive arguments. |

## 12. API Contracts (Draft)

### `POST /api/v1/chat`

Request:

```json
{
  "session_id": "demo-session-001",
  "message": "How much did I spend on groceries last month?"
}
```

Response:

```json
{
  "request_id": "req-demo-001",
  "session_id": "demo-session-001",
  "answer": "Your synthetic grocery spending last month was EUR 142.35.",
  "sources": [],
  "tool_calls": ["list_transactions", "spending_summary"]
}
```

Values are illustrative and must be computed from seeded demo fixtures during implementation.

### Error contract

```json
{
  "error": {
    "code": "TOOL_UNAVAILABLE",
    "message": "The requested operation could not be completed.",
    "request_id": "req-demo-001"
  }
}
```

## 13. AI Concepts Mapped to Features

| Concept | Demonstration |
|---|---|
| LLM fundamentals | Chat endpoint, token usage, model configuration |
| Prompt engineering | Versioned system prompts and prompt tests |
| Structured outputs | Validated transaction category JSON |
| Function calling | LLM requests a balance or transactions tool |
| MCP | Go MCP server exposes authorised tools |
| Embeddings | Document chunk vectorisation |
| Vector database | pgvector semantic retrieval |
| RAG | Policy Q&A with source references |
| Hybrid search / reranking | Optional keyword + vector retrieval and result ranking |
| AI agents | Bounded multi-tool expense analysis |
| Agent orchestration | Specialised transaction and reporting workflows |
| Memory / state | Follow-up filters in a user-owned session |
| A2A | Optional separate reporting agent via protocol-compliant integration |
| Human-in-the-loop | Approval workflow for simulated actions |
| LLM evaluation | Curated questions, expected tool calls, groundedness checks |
| Observability | OpenTelemetry traces and metrics |
| Prompt injection protection | Untrusted document handling and tool isolation |
| Guardrails / permissions | Auth checks and input/output validation |
| Cost / latency optimisation | Token budgets, caching, routing experiments |
| Deployment / scaling | Compose, health checks, stateless API scaling |

## 14. Delivery Roadmap

### Milestone 1: Deterministic Go foundation (P0)
- Initialise Go module, configuration, logging, HTTP API, migrations, and Compose.
- Seed synthetic users, accounts, and transactions.
- Implement and test balance, transaction, and spending services.
- **Exit:** All domain APIs work without an LLM.

### Milestone 2: LLM and function calling (P0)
- Add provider adapter, prompt templates, JSON schemas, and tool dispatch.
- Implement `/api/v1/chat` with read-only tools.
- **Exit:** Natural-language requests produce correct tool calls and answers; invalid calls fail safely.

### Milestone 3: MCP integration (P1)
- Add Go MCP server and client integration tests.
- Expose read-only banking tools with access checks.
- **Exit:** An MCP client can discover and invoke tools with synthetic data.

### Milestone 4: RAG (P1)
- Ingest fictional policies, generate embeddings, and store pgvector records.
- Implement retrieval, grounded prompts, and citations.
- **Exit:** Policy answers reference retrieved documents; unknown questions yield uncertainty.

### Milestone 5: Agents and session state (P1)
- Add bounded agent loops, state storage, and report generation.
- **Exit:** Multi-step spending analysis completes within configured limits.

### Milestone 6: Advanced integrations (P2)
- Explore hybrid search, reranking, A2A, and simulated approvals.
- **Exit:** Each optional capability has an isolated demo and tests.

### Milestone 7: Production engineering (P1)
- Add tracing, metrics, evaluation runner, security tests, CI, and runbooks.
- **Exit:** Quality gates pass and the demo is reproducible from README instructions.

## 15. Test Strategy

- **Unit:** Money calculations, date filters, category rules, authorisation, schemas.
- **Integration:** PostgreSQL, pgvector, repositories, MCP server/client.
- **Contract:** Provider adapter, API responses, MCP tool schemas.
- **Agent:** Maximum steps, timeouts, invalid tools, partial failures.
- **RAG:** Retrieval relevance, citations, no-answer behaviour, malicious document text.
- **Security:** Cross-user account access, prompt injection, sensitive logging, forged approval.
- **Evaluation:** Versioned synthetic prompts and expected outcomes; compare runs after model or prompt changes.
- **Load:** Use k6 against synthetic API endpoints and record latency/error baselines.

## 16. Risks and Mitigations

| Risk | Mitigation |
|---|---|
| Hallucinated financial numbers | Compute totals in Go; model only explains results. |
| Prompt injection via retrieved documents | Treat retrieval as untrusted; enforce permissions outside model. |
| Data leakage across sessions | Authenticate and scope all records by owner. |
| Unbounded tool loops | Step, time, token, and cost budgets. |
| Provider outages or cost spikes | Timeouts, quotas, bounded retries, mock provider for tests. |
| RAG returns irrelevant content | Retrieval evaluation, thresholds, citations, abstention. |
| SDK/API changes | Pin dependencies and isolate provider/MCP adapters. |
| Scope creep | Complete P0 and P1 milestones before optional A2A features. |

## 17. Dependencies and Decisions

### Initial choices
- **Go:** Current supported stable version at implementation time.
- **HTTP:** Standard library `net/http` or Gin.
- **Database:** PostgreSQL with pgvector.
- **Migrations:** Versioned SQL migrations.
- **LLM:** Provider-neutral interface with one configurable provider adapter.
- **MCP:** Maintained Go MCP SDK, version pinned when implementation begins.
- **Tracing:** OpenTelemetry.
- **Local environment:** Docker Compose and PowerShell-compatible scripts.
- **Testing:** Go `testing`, integration fixtures, and k6 for load tests.

### Open decisions
- Specific LLM and embedding providers/models.
- Whether to use Gin or standard `net/http`.
- Session persistence: PostgreSQL first or Redis if justified.
- UI: CLI first, optional web frontend later.
- Authentication: local demo identity versus OIDC-backed demo.
- A2A scope and protocol version for the optional milestone.

## 18. Definition of Done

A feature is complete when:
1. Acceptance criteria are implemented and demonstrated with synthetic data.
2. Unit and relevant integration tests pass.
3. Tool arguments and user permissions are validated server-side.
4. Errors, timeouts, and cancellation are handled.
5. Logs and traces exclude secrets and sensitive data.
6. API/tool contracts and local run steps are documented.
7. Evaluation cases are added for AI-facing changes.

## 19. MVP Release Checklist

- [ ] Go API starts locally with Docker Compose dependencies.
- [ ] Synthetic fixtures load deterministically.
- [ ] Balance and transaction queries work without an LLM.
- [ ] LLM function calling invokes only authorised read-only tools.
- [ ] Invalid tool calls are rejected safely.
- [ ] Spending totals are computed deterministically.
- [ ] MCP tools are discoverable and tested.
- [ ] RAG answers include policy references or abstain.
- [ ] Agent loops have step and timeout limits.
- [ ] Security, integration, and evaluation suites pass.
- [ ] README includes Windows PowerShell instructions.
- [ ] No real customer data or credentials are committed.

---

**Implementation recommendation:** Begin with Milestones 1 and 2. Establish a deterministic, testable Go banking domain before introducing MCP, RAG, and agents.
