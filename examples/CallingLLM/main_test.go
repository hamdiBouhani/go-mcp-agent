package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

func TestAsk(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path = %q, want /chat/completions", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q, want Bearer test-key", got)
		}

		var request struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.Model != string(openai.ChatModelGPT4oMini) {
			t.Errorf("model = %q, want %q", request.Model, openai.ChatModelGPT4oMini)
		}
		if len(request.Messages) != 1 ||
			request.Messages[0].Role != "user" ||
			request.Messages[0].Content != "Explain goroutines" {
			t.Errorf("messages = %#v, want one Explain goroutines user message", request.Messages)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"chatcmpl-test",
			"object":"chat.completion",
			"created":1,
			"model":"gpt-4o-mini",
			"choices":[{
				"index":0,
				"finish_reason":"stop",
				"message":{"role":"assistant","content":"Goroutines are lightweight threads."}
			}]
		}`))
	}))
	defer server.Close()

	client := openai.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIKey("test-key"),
	)
	answer, err := ask(context.Background(), client, "Explain goroutines")
	if err != nil {
		t.Fatalf("ask() error = %v", err)
	}
	if answer != "Goroutines are lightweight threads." {
		t.Errorf("answer = %q, want goroutine explanation", answer)
	}
}

func TestAskReturnsErrorWhenThereAreNoChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"chatcmpl-test",
			"object":"chat.completion",
			"created":1,
			"model":"gpt-4o-mini",
			"choices":[]
		}`))
	}))
	defer server.Close()

	client := openai.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIKey("test-key"),
	)
	_, err := ask(context.Background(), client, "Hello")
	if err == nil {
		t.Fatal("ask() error = nil, want no-choices error")
	}
	if !strings.Contains(err.Error(), "no choices") {
		t.Errorf("ask() error = %q, want no-choices error", err)
	}
}
