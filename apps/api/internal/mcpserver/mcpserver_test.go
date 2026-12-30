package mcpserver_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"corgimoney.com/cmd/server/auth"
	"corgimoney.com/internal/ledger"
	"corgimoney.com/internal/mcpserver"
	"corgimoney.com/internal/testsupport"
)

type rpcResponse struct {
	Result *struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
		Tools   []struct {
			Name string `json:"name"`
		} `json:"tools"`
	} `json:"result"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type mcpTestServer struct {
	fixture *testsupport.Fixture
	handler http.Handler
}

func newMCPTestServer(t *testing.T) *mcpTestServer {
	t.Helper()
	f := testsupport.New(t)
	handler := auth.PATMiddleware(f.Client)(
		mcpserver.Handler(ledger.New(f.Client, nil)),
	)
	return &mcpTestServer{fixture: f, handler: handler}
}

func (s *mcpTestServer) rpc(t *testing.T, token, method string, params any) (int, rpcResponse) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	s.handler.ServeHTTP(recorder, req)
	var resp rpcResponse
	_ = json.Unmarshal(recorder.Body.Bytes(), &resp)
	if recorder.Code == http.StatusOK && resp.Error != nil {
		t.Logf("rpc %s error: %s (body %s)", method, resp.Error.Message, recorder.Body.String())
	}
	return recorder.Code, resp
}

func (s *mcpTestServer) callTool(t *testing.T, token, name string, args map[string]any) (int, rpcResponse) {
	t.Helper()
	return s.rpc(t, token, "tools/call", map[string]any{"name": name, "arguments": args})
}

func toolText(t *testing.T, resp rpcResponse) string {
	t.Helper()
	if resp.Result == nil || len(resp.Result.Content) != 1 {
		t.Fatalf("result = %+v, want one content block", resp.Result)
	}
	return resp.Result.Content[0].Text
}

func TestMCPTools(t *testing.T) {
	s := newMCPTestServer(t)
	f := s.fixture
	writeToken, _ := f.MintToken(t, "claude", true, true, nil)
	readToken, _ := f.MintToken(t, "readonly", true, false, nil)

	// No token, no service: MCP is PAT-only.
	if status, _ := s.rpc(t, "", "tools/list", map[string]any{}); status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", status)
	}

	status, resp := s.rpc(t, writeToken, "initialize", map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "test", "version": "0"},
	})
	if status != http.StatusOK || resp.Error != nil {
		t.Fatalf("initialize: status %d err %+v", status, resp.Error)
	}

	_, resp = s.rpc(t, writeToken, "tools/list", map[string]any{})
	if resp.Result == nil || len(resp.Result.Tools) != 10 {
		t.Fatalf("tools/list = %+v, want 10 tools", resp.Result)
	}

	// Log an expense by name; retry with the same idempotency key.
	args := map[string]any{
		"amount": "12.50", "account": "Chequing", "category": "Food",
		"merchant": "Tim Hortons", "tags": []string{"work"},
		"date": "2026-12-29", "idempotency_key": "mcp-coffee-1",
	}
	_, resp = s.callTool(t, writeToken, "log_expense", args)
	if resp.Result == nil || resp.Result.IsError {
		t.Fatalf("log_expense: %s", toolText(t, resp))
	}
	var created map[string]any
	if err := json.Unmarshal([]byte(toolText(t, resp)), &created); err != nil {
		t.Fatal(err)
	}
	if created["merchant"] != "Tim Hortons" || created["source"] != "claude" {
		t.Fatalf("created = %v", created)
	}
	entries := created["entries"].([]any)
	if entries[0].(map[string]any)["amount"] != "-12.5" {
		t.Fatalf("entries = %v", entries)
	}

	_, resp = s.callTool(t, writeToken, "log_expense", args)
	var replayed map[string]any
	if err := json.Unmarshal([]byte(toolText(t, resp)), &replayed); err != nil {
		t.Fatal(err)
	}
	if replayed["id"] != created["id"] || replayed["replayed"] != true {
		t.Fatalf("retry = %v, want replay of %v", replayed, created["id"])
	}
	count, err := f.Client.Transaction.Query().Count(f.HouseholdCtx())
	if err != nil || count != 1 {
		t.Fatalf("transactions = %d, %v; want 1", count, err)
	}

	// Read-only token can read but not write.
	_, resp = s.callTool(t, readToken, "search_transactions", map[string]any{"merchant": "tim"})
	if resp.Result == nil || resp.Result.IsError || !strings.Contains(toolText(t, resp), "Tim Hortons") {
		t.Fatalf("read-only search: %+v", resp.Result)
	}
	_, resp = s.callTool(t, readToken, "log_expense", args)
	if resp.Result == nil || !resp.Result.IsError || !strings.Contains(toolText(t, resp), "read-only") {
		t.Fatalf("read-only log_expense not rejected: %+v", resp.Result)
	}

	// Unknown account: error names the candidates.
	_, resp = s.callTool(t, writeToken, "log_expense", map[string]any{
		"amount": "1", "account": "Nope", "category": "Food",
	})
	if resp.Result == nil || !resp.Result.IsError || !strings.Contains(toolText(t, resp), "Chequing") {
		t.Fatalf("unknown account error lacks candidates: %+v", resp.Result)
	}

	// Transfer + balances + tag summary round out the surface.
	_, resp = s.callTool(t, writeToken, "log_transfer", map[string]any{
		"amount": "100", "from_account": "Chequing", "to_account": "Savings",
		"idempotency_key": "mcp-transfer-1",
	})
	if resp.Result == nil || resp.Result.IsError {
		t.Fatalf("log_transfer: %s", toolText(t, resp))
	}
	_, resp = s.callTool(t, writeToken, "get_balances", map[string]any{})
	if resp.Result == nil || resp.Result.IsError || !strings.Contains(toolText(t, resp), `"CAD"`) {
		t.Fatalf("get_balances: %+v", resp.Result)
	}
	_, resp = s.callTool(t, writeToken, "tag_summary", map[string]any{})
	if resp.Result == nil || resp.Result.IsError || !strings.Contains(toolText(t, resp), `"work"`) {
		t.Fatalf("tag_summary: %+v", resp.Result)
	}
	_, resp = s.callTool(t, writeToken, "list_accounts", map[string]any{})
	if resp.Result == nil || resp.Result.IsError || !strings.Contains(toolText(t, resp), "Chequing") {
		t.Fatalf("list_accounts: %+v", resp.Result)
	}
}
