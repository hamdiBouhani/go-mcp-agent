package orchestrator

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type customerLookupInput struct {
	CustomerID string `json:"customer_id"`
}

type customerLookupOutput struct {
	Name string `json:"name"`
}

func TestRespondUsesResponsesAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/responses" {
			t.Errorf("request = %s %s, want POST /responses", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q, want bearer test-key", got)
		}

		var request ResponseInput
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if request.Model != "gpt-6.3-astra" {
			t.Errorf("model = %q, want gpt-6.3-astra", request.Model)
		}
		if request.Instructions == "" {
			t.Error("instructions are empty")
		}
		if len(request.Input) != 1 {
			t.Errorf("input length = %d, want 1", len(request.Input))
		}
		if len(request.Tools) != 1 || request.Tools[0].Type != "function" ||
			request.Tools[0].Name != "get_customer" {
			t.Errorf("tools = %#v, want one get_customer function", request.Tools)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status":"completed",
			"output":[
				{"type":"message","role":"assistant","content":[
					{"type":"output_text","text":"Hello"}
				]}
			]
		}`))
	}))
	defer server.Close()

	orchestrator := &Orchestrator{
		httpClient: server.Client(),
		apiKey:     "test-key",
		baseURL:    server.URL,
		model:      "gpt-6.3-astra",
		tools: []ToolDefinition{{
			Type:        "function",
			Name:        "get_customer",
			Description: "Get a customer",
			Parameters:  map[string]any{"type": "object"},
		}},
	}

	response, err := orchestrator.respond(
		context.Background(),
		[]json.RawMessage{json.RawMessage(`{"role":"user","content":"Hello"}`)},
	)
	if err != nil {
		t.Fatalf("respond() error = %v", err)
	}
	if response.Status != "completed" || len(response.Output) != 1 {
		t.Fatalf("response = %#v, want completed response with one output", response)
	}
}

func TestAskExecutesResponsesFunctionCalls(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mcpServer := mcp.NewServer(
		&mcp.Implementation{Name: "test-server", Version: "1.0.0"},
		nil,
	)
	mcp.AddTool(
		mcpServer,
		&mcp.Tool{Name: "get_customer", Description: "Look up a customer"},
		func(
			context.Context,
			*mcp.CallToolRequest,
			customerLookupInput,
		) (*mcp.CallToolResult, customerLookupOutput, error) {
			return nil, customerLookupOutput{Name: "Ada"}, nil
		},
	)

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := mcpServer.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("connect MCP server: %v", err)
	}
	defer serverSession.Close()

	client := mcp.NewClient(
		&mcp.Implementation{Name: "test-client", Version: "1.0.0"},
		nil,
	)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	defer session.Close()

	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("OPENAI_MODEL", "gpt-6.3-astra")

	requestCount := 0
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		var request ResponseInput
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if requestCount == 1 {
			_, _ = w.Write([]byte(`{
				"status":"completed",
				"output":[{
					"type":"function_call",
					"call_id":"call-1",
					"name":"get_customer",
					"arguments":"{\"customer_id\":\"C-1\"}"
				}]
			}`))
			return
		}

		foundCallOutput := false
		for _, raw := range request.Input {
			var item struct {
				Type   string `json:"type"`
				CallID string `json:"call_id"`
				Output string `json:"output"`
			}
			if err := json.Unmarshal(raw, &item); err != nil {
				t.Errorf("decode input item: %v", err)
				continue
			}
			if item.Type == "function_call_output" &&
				item.CallID == "call-1" &&
				strings.Contains(item.Output, `"name":"Ada"`) {
				foundCallOutput = true
			}
		}
		if !foundCallOutput {
			t.Error("second request did not include the MCP tool output")
		}
		_, _ = w.Write([]byte(`{
			"status":"completed",
			"output":[{
				"type":"message",
				"role":"assistant",
				"content":[{"type":"output_text","text":"Customer is Ada"}]
			}]
		}`))
	}))
	defer apiServer.Close()
	t.Setenv("OPENAI_BASE_URL", apiServer.URL)

	agent, err := New(ctx, session)
	if err != nil {
		t.Fatalf("create orchestrator: %v", err)
	}

	answer, err := agent.Ask(ctx, "Who is customer C-1?")
	if err != nil {
		t.Fatalf("Ask() error = %v", err)
	}
	if answer != "Customer is Ada" {
		t.Errorf("answer = %q, want Customer is Ada", answer)
	}
	if requestCount != 2 {
		t.Errorf("OpenAI request count = %d, want 2", requestCount)
	}
}
