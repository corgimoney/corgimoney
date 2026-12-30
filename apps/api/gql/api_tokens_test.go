package gql_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"corgimoney.com/cmd/server/auth"
	"corgimoney.com/gql"
	"corgimoney.com/internal/testsupport"
	"entgo.io/contrib/entgql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/alexedwards/scs/v2"
	"go.opentelemetry.io/otel/trace/noop"
)

// patTestServer wires the real stack: session LoadAndSave, CSRF
// header, session/PAT auth middleware, read-only guard, transactioner.
type patTestServer struct {
	fixture *testsupport.Fixture
	handler http.Handler
	cookie  *http.Cookie
}

func newPATTestServer(t *testing.T) *patTestServer {
	t.Helper()
	f := testsupport.New(t)
	sm := scs.New()

	gqlHandler := handler.NewDefaultServer(gql.NewSchema(
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		f.Client, nil, nil, nil, nil,
		noop.NewTracerProvider().Tracer("test"),
	))
	gqlHandler.Use(entgql.Transactioner{TxOpener: f.Client})
	gqlHandler.AroundOperations(gql.ReadOnlyTokenGuard)

	chain := sm.LoadAndSave(auth.RequireCSRFHeader(auth.Middleware(sm, f.Client)(gqlHandler)))

	// Establish a browser session for the fixture user.
	login := sm.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := auth.Login(sm, r, f.User.ID); err != nil {
			t.Error(err)
		}
	}))
	recorder := httptest.NewRecorder()
	login.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/login", nil))
	cookies := recorder.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("login set no session cookie")
	}
	return &patTestServer{fixture: f, handler: chain, cookie: cookies[0]}
}

type gqlResponse struct {
	Status int
	Data   map[string]any
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
	Raw string
}

func (s *patTestServer) post(t *testing.T, query string, headers map[string]string, session bool) gqlResponse {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"query": query})
	req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(auth.CSRFHeader, "XMLHttpRequest")
	req.Header.Set("X-Household-ID", fmt.Sprint(s.fixture.Household.ID))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if session {
		req.AddCookie(s.cookie)
	}
	recorder := httptest.NewRecorder()
	s.handler.ServeHTTP(recorder, req)
	var resp gqlResponse
	resp.Status = recorder.Code
	resp.Raw = recorder.Body.String()
	var decoded struct {
		Data   map[string]any `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	_ = json.Unmarshal(recorder.Body.Bytes(), &decoded)
	resp.Data = decoded.Data
	resp.Errors = decoded.Errors
	return resp
}

func (s *patTestServer) mustCreateToken(t *testing.T, name string, scopes string) (string, int) {
	t.Helper()
	query := fmt.Sprintf(`mutation { createApiToken(name: %q, householdID: %q, scopes: [%s]) {
		token apiToken { id name householdID scopes expiresAt lastUsedAt createTime } } }`,
		name, fmt.Sprint(s.fixture.Household.ID), scopes)
	resp := s.post(t, query, nil, true)
	if resp.Status != http.StatusOK || len(resp.Errors) > 0 {
		t.Fatalf("createApiToken: status %d errors %+v raw %s", resp.Status, resp.Errors, resp.Raw)
	}
	payload := resp.Data["createApiToken"].(map[string]any)
	plaintext := payload["token"].(string)
	if !strings.HasPrefix(plaintext, "corgi_pat_") {
		t.Fatalf("token %q lacks corgi_pat_ prefix", plaintext)
	}
	apiToken := payload["apiToken"].(map[string]any)
	// id/householdID are GraphQL IDs (strings on the wire): Ent global
	// IDs exceed Int32 in production, so they must not be Int.
	if got := apiToken["householdID"]; got != fmt.Sprint(s.fixture.Household.ID) {
		t.Fatalf("householdID = %v (%T), want %q", got, got, fmt.Sprint(s.fixture.Household.ID))
	}
	id, err := strconv.Atoi(apiToken["id"].(string))
	if err != nil {
		t.Fatalf("apiToken id %v: %v", apiToken["id"], err)
	}
	return plaintext, id
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func TestPATLifecycle(t *testing.T) {
	s := newPATTestServer(t)
	f := s.fixture

	writeToken, writeID := s.mustCreateToken(t, "claude", "READ, WRITE")
	readToken, _ := s.mustCreateToken(t, "readonly", "READ")

	// Session lists both tokens; secrets are not in the list shape.
	resp := s.post(t, `query { apiTokens { id name scopes } }`, nil, true)
	if len(resp.Errors) > 0 {
		t.Fatalf("apiTokens: %+v", resp.Errors)
	}
	if tokens := resp.Data["apiTokens"].([]any); len(tokens) != 2 {
		t.Fatalf("apiTokens = %v, want 2", tokens)
	}

	// Bearer auth runs queries without session cookie or CSRF header.
	resp = s.post(t, `query { user { id } household { id } }`,
		map[string]string{"Authorization": "Bearer " + writeToken, auth.CSRFHeader: ""}, false)
	if resp.Status != http.StatusOK || len(resp.Errors) > 0 {
		t.Fatalf("bearer query: status %d %+v %s", resp.Status, resp.Errors, resp.Raw)
	}

	// Bearer use stamps lastUsedAt (throttled to once an hour).
	resp = s.post(t, `query { apiTokens { name lastUsedAt } }`, nil, true)
	for _, raw := range resp.Data["apiTokens"].([]any) {
		token := raw.(map[string]any)
		if token["name"] == "claude" && token["lastUsedAt"] == nil {
			t.Fatal("lastUsedAt not stamped after bearer use")
		}
	}

	// Bearer write with clientMutationID is idempotent across retries.
	expense := fmt.Sprintf(`mutation { createExpense(input: {
		clientMutationID: "gql-coffee-1",
		merchantName: "Tim Hortons",
		tagNames: ["work"],
		transaction: { datetime: "2026-12-29T12:00:00Z", userID: %d, categoryID: %d },
		transactionEntry: { amount: "-12.50", accountID: %d },
		fees: []
	}) { node { id source clientMutationID } } }`, f.User.ID, f.FoodCategory.ID, f.Chequing.ID)
	first := s.post(t, expense, bearer(writeToken), false)
	second := s.post(t, expense, bearer(writeToken), false)
	for _, r := range []gqlResponse{first, second} {
		if len(r.Errors) > 0 {
			t.Fatalf("createExpense via PAT: %+v", r.Errors)
		}
	}
	firstNode := first.Data["createExpense"].(map[string]any)["node"].(map[string]any)
	secondNode := second.Data["createExpense"].(map[string]any)["node"].(map[string]any)
	if firstNode["id"] != secondNode["id"] {
		t.Fatalf("idempotent retry created %v then %v", firstNode["id"], secondNode["id"])
	}
	if firstNode["source"] != "claude" || firstNode["clientMutationID"] != "gql-coffee-1" {
		t.Fatalf("source/clientMutationID = %v", firstNode)
	}
	count, err := f.Client.Transaction.Query().Count(f.HouseholdCtx())
	if err != nil || count != 1 {
		t.Fatalf("transactions = %d, %v; want 1", count, err)
	}

	// Read-only token: queries pass, every mutation is blocked,
	// including ones that do not go through the ledger (createTag).
	resp = s.post(t, `query { household { id } }`, bearer(readToken), false)
	if len(resp.Errors) > 0 {
		t.Fatalf("read-only query: %+v", resp.Errors)
	}
	for _, mutation := range []string{expense, `mutation { createTag(name: "nope") { id } }`} {
		resp = s.post(t, mutation, bearer(readToken), false)
		if len(resp.Errors) == 0 || !strings.Contains(resp.Errors[0].Message, "read-only") {
			t.Fatalf("read-only mutation not blocked: %s", resp.Raw)
		}
	}

	// A PAT cannot manage tokens, even with WRITE scope.
	resp = s.post(t, fmt.Sprintf(`mutation { createApiToken(name: "evil", householdID: %q, scopes: [WRITE]) { token } }`, fmt.Sprint(f.Household.ID)),
		bearer(writeToken), false)
	if len(resp.Errors) == 0 || !strings.Contains(resp.Errors[0].Message, "browser session") {
		t.Fatalf("PAT createApiToken not blocked: %s", resp.Raw)
	}
	resp = s.post(t, `query { apiTokens { id } }`, bearer(writeToken), false)
	if len(resp.Errors) == 0 {
		t.Fatalf("PAT apiTokens not blocked: %s", resp.Raw)
	}
	resp = s.post(t, fmt.Sprintf(`mutation { revokeApiToken(id: %q) }`, fmt.Sprint(writeID)), bearer(writeToken), false)
	if len(resp.Errors) == 0 {
		t.Fatalf("PAT revokeApiToken not blocked: %s", resp.Raw)
	}

	// Household pinning: a mismatched X-Household-ID is a 403.
	resp = s.post(t, `query { household { id } }`,
		map[string]string{
			"Authorization":  "Bearer " + writeToken,
			"X-Household-ID": fmt.Sprint(f.OtherHousehold.ID),
		}, false)
	if resp.Status != http.StatusForbidden {
		t.Fatalf("household mismatch status = %d, want 403 (%s)", resp.Status, resp.Raw)
	}

	// Expired and garbage tokens are 401.
	past := time.Now().Add(-time.Hour)
	expired, _ := f.MintToken(t, "expired", true, false, &past)
	resp = s.post(t, `query { household { id } }`, bearer(expired), false)
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("expired token status = %d, want 401", resp.Status)
	}
	resp = s.post(t, `query { household { id } }`, bearer("corgi_pat_garbagegarbagegarbagegarbage12"), false)
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("garbage token status = %d, want 401", resp.Status)
	}

	// Revoke via session; the bearer credential dies immediately.
	resp = s.post(t, fmt.Sprintf(`mutation { revokeApiToken(id: %q) }`, fmt.Sprint(writeID)), nil, true)
	if len(resp.Errors) > 0 || resp.Data["revokeApiToken"] != true {
		t.Fatalf("revokeApiToken: %s", resp.Raw)
	}
	resp = s.post(t, `query { household { id } }`, bearer(writeToken), false)
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("revoked token status = %d, want 401", resp.Status)
	}
	// Revoking again is a clean false, not an error.
	resp = s.post(t, fmt.Sprintf(`mutation { revokeApiToken(id: %q) }`, fmt.Sprint(writeID)), nil, true)
	if len(resp.Errors) > 0 || resp.Data["revokeApiToken"] != false {
		t.Fatalf("second revoke: %s", resp.Raw)
	}
}

func TestCreateAPITokenValidation(t *testing.T) {
	s := newPATTestServer(t)
	f := s.fixture
	cases := map[string]string{
		"empty scopes":    fmt.Sprintf(`mutation { createApiToken(name: "x", householdID: %q, scopes: []) { token } }`, fmt.Sprint(f.Household.ID)),
		"empty name":      fmt.Sprintf(`mutation { createApiToken(name: "  ", householdID: %q, scopes: [READ]) { token } }`, fmt.Sprint(f.Household.ID)),
		"non-member":      fmt.Sprintf(`mutation { createApiToken(name: "x", householdID: %q, scopes: [READ]) { token } }`, fmt.Sprint(f.OtherHousehold.ID)),
		"past expiry":     fmt.Sprintf(`mutation { createApiToken(name: "x", householdID: %q, scopes: [READ], expiresAt: "2020-01-01T00:00:00Z") { token } }`, fmt.Sprint(f.Household.ID)),
		"unauthenticated": fmt.Sprintf(`mutation { createApiToken(name: "x", householdID: %q, scopes: [READ]) { token } }`, fmt.Sprint(f.Household.ID)),
	}
	for name, query := range cases {
		session := name != "unauthenticated"
		resp := s.post(t, query, nil, session)
		if len(resp.Errors) == 0 && resp.Status == http.StatusOK {
			t.Errorf("%s: expected error, got %s", name, resp.Raw)
		}
	}
}

// Ent global IDs exceed Int32 in production (households start at
// 8589934592, api_tokens at 98784247808), and the SQLite fixture uses
// the same offsets, so this exercises the real large IDs end to end:
// create/revoke ID arguments and id/householdID fields must round-trip
// as GraphQL IDs instead of overflowing GraphQL Int.
func TestAPITokenLargeIDs(t *testing.T) {
	s := newPATTestServer(t)
	f := s.fixture
	if f.Household.ID <= 1<<31-1 {
		t.Fatalf("fixture household ID %d does not exceed Int32", f.Household.ID)
	}

	// Large non-member household reaches the membership check.
	resp := s.post(t, fmt.Sprintf(`mutation { createApiToken(name: "x", householdID: %q, scopes: [READ]) { token } }`,
		fmt.Sprint(f.OtherHousehold.ID)), nil, true)
	if len(resp.Errors) == 0 || !strings.Contains(resp.Errors[0].Message, "not a member") {
		t.Fatalf("large householdID: want not-a-member error, got %s", resp.Raw)
	}

	// Create for the large member household (mustCreateToken sends the
	// ID as a string and asserts householdID round-trips as a string),
	// then revoke by its large token ID.
	_, tokenID := s.mustCreateToken(t, "large", "READ")
	if tokenID <= 1<<31-1 {
		t.Fatalf("token ID %d does not exceed Int32", tokenID)
	}
	resp = s.post(t, fmt.Sprintf(`mutation { revokeApiToken(id: %q) }`, fmt.Sprint(tokenID)), nil, true)
	if len(resp.Errors) > 0 || resp.Data["revokeApiToken"] != true {
		t.Fatalf("large revoke id: want true, got %s", resp.Raw)
	}
}
