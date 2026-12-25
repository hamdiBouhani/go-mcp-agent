package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetAccountEnforcesOwnership(t *testing.T) {
	bank := newBankService()

	_, err := bank.getAccount("other-user", "acct-001")
	if err != errForbidden {
		t.Fatalf("getAccount() error = %v, want %v", err, errForbidden)
	}

	value, err := bank.getAccount("demo-user-001", "acct-001")
	if err != nil {
		t.Fatalf("getAccount() error = %v", err)
	}
	if value.Balance != 245678 {
		t.Errorf("balance = %d, want 245678", value.Balance)
	}
}

func TestSpendingSummaryUsesMinorUnits(t *testing.T) {
	bank := newBankService()

	summary, err := bank.spendingSummary("demo-user-001", "acct-001", "2026-12")
	if err != nil {
		t.Fatalf("spendingSummary() error = %v", err)
	}
	if summary.TotalSpent != 25935 {
		t.Errorf("total = %d, want 25935", summary.TotalSpent)
	}
	if len(summary.Categories) != 4 {
		t.Fatalf("categories = %d, want 4", len(summary.Categories))
	}
	if summary.Categories[0].Category != "Groceries" ||
		summary.Categories[0].Amount != 4235 {
		t.Errorf("first category = %#v, want Groceries at 4235", summary.Categories[0])
	}
}

func TestListTransactionsIsNewestFirst(t *testing.T) {
	bank := newBankService()

	items, err := bank.listTransactions("demo-user-001", "acct-001", 5)
	if err != nil {
		t.Fatalf("listTransactions() error = %v", err)
	}
	if len(items) != 5 {
		t.Fatalf("transactions = %d, want 5", len(items))
	}
	if items[0].ID != "txn-001" {
		t.Errorf("newest transaction = %q, want txn-001", items[0].ID)
	}
}

func TestChatBalance(t *testing.T) {
	bank := newBankService()
	body := bytes.NewBufferString(`{"session_id":"demo-session-001","message":"What is my balance?"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/chat", body)
	recorder := httptest.NewRecorder()

	chatHandler(bank).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	var response chatResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !strings.Contains(response.Answer, "EUR 2456.78") {
		t.Errorf("answer = %q, want formatted EUR 2456.78", response.Answer)
	}
	if len(response.ToolCalls) != 1 || response.ToolCalls[0] != "get_balance" {
		t.Errorf("tool_calls = %#v, want get_balance", response.ToolCalls)
	}
}

func TestChatRejectsInvalidPayload(t *testing.T) {
	bank := newBankService()
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/chat",
		bytes.NewBufferString(`{"message":""}`),
	)
	recorder := httptest.NewRecorder()

	chatHandler(bank).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "INVALID_REQUEST") {
		t.Errorf("body = %q, want INVALID_REQUEST", recorder.Body.String())
	}
}
