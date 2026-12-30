// Package mcpserver exposes the ledger as MCP tools over stateless
// Streamable HTTP (JSON responses, no sessions). It is a thin mapping
// layer: intent-level arguments (names, not IDs; positive amount
// strings in the account's currency) in, compact JSON text out. All
// validation, authorization, and idempotency live in internal/ledger.
//
// Authentication is the caller's job: mount Handler behind the PAT
// middleware, which stamps a ledger.Principal into the request
// context. Read-only tokens can call the read tools; write tools fail
// with a clear error.
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"corgimoney.com/internal/ledger"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/shopspring/decimal"
)

type server struct {
	ledger *ledger.Service
}

// Handler returns the MCP HTTP handler. The same server instance
// serves every request; per-request identity comes from ctx.
func Handler(svc *ledger.Service) http.Handler {
	s := &server{ledger: svc}
	mcpServer := mcp.NewServer(&mcp.Implementation{
		Name:    "corgimoney",
		Title:   "Corgi Money",
		Version: "1.0.0",
	}, &mcp.ServerOptions{
		Instructions: "Corgi Money household ledger. Amounts are positive decimal strings in the account's own currency (check list_accounts for currencies). " +
			"Resolve names with list_accounts/list_categories first when unsure; name matching is case-insensitive, exact match first, then unique substring. " +
			"For every write, pass a unique idempotency_key per logical operation and reuse the same key when retrying, so a retry never double-logs.",
	})
	s.register(mcpServer)
	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return mcpServer },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
}

func (s *server) register(m *mcp.Server) {
	mcp.AddTool(m, &mcp.Tool{
		Name: "log_expense",
		Description: "Log money spent from an account. Amount is a positive decimal string in the account's currency, e.g. amount=\"12.50\" for a $12.50 coffee. " +
			"Category must be an expense category (see list_categories). Merchant is get-or-created by name. " +
			"Example: {\"amount\":\"12.50\",\"account\":\"Chequing\",\"category\":\"Food\",\"merchant\":\"Tim Hortons\",\"tags\":[\"work\"],\"idempotency_key\":\"<uuid>\"}.",
	}, s.logExpense)
	mcp.AddTool(m, &mcp.Tool{
		Name: "log_income",
		Description: "Log money received into an account. Amount is a positive decimal string in the account's currency. Category must be an income category (see list_categories). " +
			"Example: {\"amount\":\"3000\",\"account\":\"Chequing\",\"category\":\"Salary\",\"idempotency_key\":\"<uuid>\"}.",
	}, s.logIncome)
	mcp.AddTool(m, &mcp.Tool{
		Name: "log_transfer",
		Description: "Move money between two accounts in the household. Amount is a positive decimal string in the from-account's currency; " +
			"set to_amount when the destination currency differs (FX), otherwise it defaults to amount. Category defaults to the household's transfer category. " +
			"Example: {\"amount\":\"500\",\"from_account\":\"Chequing\",\"to_account\":\"Savings\",\"idempotency_key\":\"<uuid>\"}.",
	}, s.logTransfer)
	mcp.AddTool(m, &mcp.Tool{
		Name: "search_transactions",
		Description: "Search transactions, newest first. All filters optional and combinable; name filters are case-insensitive substrings. " +
			"Example: {\"merchant\":\"amazon\",\"from_date\":\"2026-12-01\",\"limit\":10}.",
	}, s.searchTransactions)
	mcp.AddTool(m, &mcp.Tool{
		Name:        "list_accounts",
		Description: "List household accounts with owner, currency, cash balance, and total value (including investments). Use before logging to pick the right account name and currency.",
	}, s.listAccounts)
	mcp.AddTool(m, &mcp.Tool{
		Name:        "list_categories",
		Description: "List transaction categories, optionally filtered by type: expense, income, transfer, investment, or setup.",
	}, s.listCategories)
	mcp.AddTool(m, &mcp.Tool{
		Name:        "list_merchants",
		Description: "List merchants already known in the household. log_expense get-or-creates merchants, so this is for checking existing names.",
	}, s.listMerchants)
	mcp.AddTool(m, &mcp.Tool{
		Name:        "list_tags",
		Description: "List tags in the household. Tags group transactions across categories (a trip, a project); log tools get-or-create them by name.",
	}, s.listTags)
	mcp.AddTool(m, &mcp.Tool{
		Name:        "get_balances",
		Description: "Account balances grouped by currency: cash balance and total value including investments, with per-account detail. No FX conversion.",
	}, s.getBalances)
	mcp.AddTool(m, &mcp.Tool{
		Name:        "tag_summary",
		Description: "Totals per tag and currency over an optional date range: expense money out, income money in, transaction count. A multi-tag transaction counts once per tag.",
	}, s.tagSummary)
}

// --- argument shapes ---

type logExpenseArgs struct {
	Amount         string   `json:"amount" jsonschema:"positive decimal amount in the account's currency, e.g. \"12.50\""`
	Account        string   `json:"account" jsonschema:"account name, e.g. \"Chequing\" (see list_accounts)"`
	Category       string   `json:"category" jsonschema:"expense category name, e.g. \"Food\" (see list_categories)"`
	Merchant       string   `json:"merchant,omitempty" jsonschema:"merchant name, get-or-created, e.g. \"Tim Hortons\""`
	Date           string   `json:"date,omitempty" jsonschema:"YYYY-MM-DD; defaults to today (UTC)"`
	Note           string   `json:"note,omitempty" jsonschema:"free-text description"`
	Tags           []string `json:"tags,omitempty" jsonschema:"tag names to attach, get-or-created, no spaces or '#'"`
	Owner          string   `json:"owner,omitempty" jsonschema:"household member the expense belongs to; defaults to the token owner"`
	IdempotencyKey string   `json:"idempotency_key,omitempty" jsonschema:"unique key per logical operation; reuse the same key on retry to avoid duplicates"`
}

type logIncomeArgs struct {
	Amount         string   `json:"amount" jsonschema:"positive decimal amount in the account's currency, e.g. \"3000\""`
	Account        string   `json:"account" jsonschema:"account name (see list_accounts)"`
	Category       string   `json:"category" jsonschema:"income category name, e.g. \"Salary\" (see list_categories)"`
	Date           string   `json:"date,omitempty" jsonschema:"YYYY-MM-DD; defaults to today (UTC)"`
	Note           string   `json:"note,omitempty" jsonschema:"free-text description"`
	Tags           []string `json:"tags,omitempty" jsonschema:"tag names to attach, get-or-created, no spaces or '#'"`
	Owner          string   `json:"owner,omitempty" jsonschema:"household member the income belongs to; defaults to the token owner"`
	IdempotencyKey string   `json:"idempotency_key,omitempty" jsonschema:"unique key per logical operation; reuse the same key on retry to avoid duplicates"`
}

type logTransferArgs struct {
	Amount         string   `json:"amount" jsonschema:"positive decimal amount leaving from_account, in its currency"`
	ToAmount       string   `json:"to_amount,omitempty" jsonschema:"amount arriving in to_account when currencies differ; defaults to amount"`
	FromAccount    string   `json:"from_account" jsonschema:"source account name (see list_accounts)"`
	ToAccount      string   `json:"to_account" jsonschema:"destination account name (see list_accounts)"`
	Category       string   `json:"category,omitempty" jsonschema:"transfer category name; defaults to the household's transfer category"`
	Date           string   `json:"date,omitempty" jsonschema:"YYYY-MM-DD; defaults to today (UTC)"`
	Note           string   `json:"note,omitempty" jsonschema:"free-text description"`
	Tags           []string `json:"tags,omitempty" jsonschema:"tag names to attach, get-or-created, no spaces or '#'"`
	Owner          string   `json:"owner,omitempty" jsonschema:"household member the transfer belongs to; defaults to the token owner"`
	IdempotencyKey string   `json:"idempotency_key,omitempty" jsonschema:"unique key per logical operation; reuse the same key on retry to avoid duplicates"`
}

type searchArgs struct {
	Query    string `json:"query,omitempty" jsonschema:"text matched against description, merchant, and category"`
	Category string `json:"category,omitempty" jsonschema:"category name substring"`
	Merchant string `json:"merchant,omitempty" jsonschema:"merchant name substring"`
	Tag      string `json:"tag,omitempty" jsonschema:"tag name substring"`
	Account  string `json:"account,omitempty" jsonschema:"account name substring"`
	FromDate string `json:"from_date,omitempty" jsonschema:"YYYY-MM-DD, inclusive"`
	ToDate   string `json:"to_date,omitempty" jsonschema:"YYYY-MM-DD, inclusive"`
	Limit    int    `json:"limit,omitempty" jsonschema:"max results, default 20, max 100"`
}

type listCategoriesArgs struct {
	Type string `json:"type,omitempty" jsonschema:"expense, income, transfer, investment, or setup; empty for all"`
}

type tagSummaryArgs struct {
	Tag      string `json:"tag,omitempty" jsonschema:"tag name substring; empty for all tags"`
	FromDate string `json:"from_date,omitempty" jsonschema:"YYYY-MM-DD, inclusive"`
	ToDate   string `json:"to_date,omitempty" jsonschema:"YYYY-MM-DD, inclusive"`
}

type noArgs struct{}

// --- helpers ---

func principal(ctx context.Context) (ledger.Principal, error) {
	p, ok := ledger.PrincipalFromContext(ctx)
	if !ok {
		return p, fmt.Errorf("unauthorized: personal access token required")
	}
	return p, nil
}

// result marshals v as one compact JSON text block. Structured content
// is deliberately not duplicated alongside it.
func result(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
	}, nil, nil
}

// errorResult reports a domain error as tool content (IsError) so the
// agent sees the message — including candidate names — and can retry
// with corrected arguments, instead of a protocol-level failure.
func errorResult(err error) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
	}, nil, nil
}

func parsePositiveAmount(raw, field string) (decimal.Decimal, error) {
	amount, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return decimal.Zero, fmt.Errorf("%s must be a decimal string like \"12.50\", got %q", field, raw)
	}
	if !amount.IsPositive() {
		return decimal.Zero, fmt.Errorf("%s must be positive, got %q (direction comes from the tool, not the sign)", field, raw)
	}
	return amount, nil
}

// parseDate accepts YYYY-MM-DD (stored at noon UTC so the calendar day
// survives timezone display) or a full RFC3339 timestamp. Empty means
// today (UTC) at noon: households have no stored timezone, so UTC is
// the documented convention.
func parseDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		now := time.Now().UTC()
		return time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC), nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t.Add(12 * time.Hour), nil
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("date must be YYYY-MM-DD, got %q", raw)
}

// parseDateRange converts inclusive calendar dates to a [from, to]
// instant range in UTC.
func parseDateRange(fromRaw, toRaw string) (*time.Time, *time.Time, error) {
	var from, to *time.Time
	if strings.TrimSpace(fromRaw) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(fromRaw))
		if err != nil {
			return nil, nil, fmt.Errorf("from_date must be YYYY-MM-DD, got %q", fromRaw)
		}
		from = &t
	}
	if strings.TrimSpace(toRaw) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(toRaw))
		if err != nil {
			return nil, nil, fmt.Errorf("to_date must be YYYY-MM-DD, got %q", toRaw)
		}
		end := t.Add(24*time.Hour - time.Second)
		to = &end
	}
	return from, to, nil
}

func (s *server) ownerID(ctx context.Context, p ledger.Principal, owner string) (int, error) {
	if strings.TrimSpace(owner) == "" {
		return p.UserID, nil
	}
	user, err := s.ledger.ResolveOwner(ctx, p, owner)
	if err != nil {
		return 0, err
	}
	return user.ID, nil
}

func idempotencyKey(raw string) *string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return &raw
}

func notePtr(note string) *string {
	if note == "" {
		return nil
	}
	return &note
}

// --- JSON shapes (amounts as exact decimal strings) ---

type entryJSON struct {
	Account  string `json:"account"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
}

type transactionJSON struct {
	ID           int         `json:"id"`
	Date         string      `json:"date"`
	Description  string      `json:"description,omitempty"`
	Category     string      `json:"category"`
	CategoryType string      `json:"category_type"`
	Merchant     string      `json:"merchant,omitempty"`
	Owner        string      `json:"owner"`
	Tags         []string    `json:"tags,omitempty"`
	Entries      []entryJSON `json:"entries"`
	Source       string      `json:"source,omitempty"`
	Replayed     bool        `json:"replayed,omitempty"`
}

func toTransactionJSON(v ledger.TransactionView, replayed bool) transactionJSON {
	out := transactionJSON{
		ID:           v.ID,
		Date:         v.Datetime.UTC().Format("2006-01-02"),
		Description:  v.Description,
		Category:     v.Category,
		CategoryType: v.CategoryType,
		Merchant:     v.Merchant,
		Owner:        v.Owner,
		Tags:         v.Tags,
		Source:       v.Source,
		Replayed:     replayed,
		Entries:      []entryJSON{},
	}
	for _, e := range v.Entries {
		out.Entries = append(out.Entries, entryJSON{
			Account:  e.Account,
			Currency: e.Currency,
			Amount:   e.Amount.String(),
		})
	}
	return out
}

type accountJSON struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Category string `json:"category,omitempty"`
	Currency string `json:"currency"`
	Owner    string `json:"owner"`
	Balance  string `json:"balance"`
	Value    string `json:"value"`
	Archived bool   `json:"archived,omitempty"`
}

func toAccountJSON(v ledger.AccountView) accountJSON {
	return accountJSON{
		Name:     v.Name,
		Type:     v.Type,
		Category: v.Category,
		Currency: v.Currency,
		Owner:    v.Owner,
		Balance:  v.Balance.String(),
		Value:    v.Value.String(),
		Archived: v.Archived,
	}
}

// --- write tools ---

func (s *server) created(ctx context.Context, p ledger.Principal, res *ledger.CreateResult, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return errorResult(err)
	}
	view, err := s.ledger.TransactionViewByID(ctx, p, res.Transaction.ID)
	if err != nil {
		return errorResult(err)
	}
	return result(toTransactionJSON(*view, res.Replayed))
}

func (s *server) logExpense(ctx context.Context, _ *mcp.CallToolRequest, args logExpenseArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	amount, err := parsePositiveAmount(args.Amount, "amount")
	if err != nil {
		return errorResult(err)
	}
	account, err := s.ledger.ResolveAccount(ctx, p, args.Account)
	if err != nil {
		return errorResult(err)
	}
	category, err := s.ledger.ResolveCategory(ctx, p, args.Category, "expense")
	if err != nil {
		return errorResult(err)
	}
	ownerID, err := s.ownerID(ctx, p, args.Owner)
	if err != nil {
		return errorResult(err)
	}
	date, err := parseDate(args.Date)
	if err != nil {
		return errorResult(err)
	}
	var merchantName *string
	if strings.TrimSpace(args.Merchant) != "" {
		merchantName = &args.Merchant
	}
	res, err := s.ledger.CreateExpense(ctx, p, ledger.CreateExpenseInput{
		CreateInput: ledger.CreateInput{
			Transaction: ledger.TransactionInput{
				Description: notePtr(args.Note),
				Datetime:    date,
				OwnerUserID: ownerID,
				CategoryID:  category.ID,
			},
			TagNames:         args.Tags,
			ClientMutationID: idempotencyKey(args.IdempotencyKey),
		},
		MerchantName: merchantName,
		Entry:        ledger.EntryInput{Amount: amount.Neg(), AccountID: account.ID},
	})
	return s.created(ctx, p, res, err)
}

func (s *server) logIncome(ctx context.Context, _ *mcp.CallToolRequest, args logIncomeArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	amount, err := parsePositiveAmount(args.Amount, "amount")
	if err != nil {
		return errorResult(err)
	}
	account, err := s.ledger.ResolveAccount(ctx, p, args.Account)
	if err != nil {
		return errorResult(err)
	}
	category, err := s.ledger.ResolveCategory(ctx, p, args.Category, "income")
	if err != nil {
		return errorResult(err)
	}
	ownerID, err := s.ownerID(ctx, p, args.Owner)
	if err != nil {
		return errorResult(err)
	}
	date, err := parseDate(args.Date)
	if err != nil {
		return errorResult(err)
	}
	res, err := s.ledger.CreateIncome(ctx, p, ledger.CreateIncomeInput{
		CreateInput: ledger.CreateInput{
			Transaction: ledger.TransactionInput{
				Description: notePtr(args.Note),
				Datetime:    date,
				OwnerUserID: ownerID,
				CategoryID:  category.ID,
			},
			TagNames:         args.Tags,
			ClientMutationID: idempotencyKey(args.IdempotencyKey),
		},
		Entry: ledger.EntryInput{Amount: amount, AccountID: account.ID},
	})
	return s.created(ctx, p, res, err)
}

func (s *server) logTransfer(ctx context.Context, _ *mcp.CallToolRequest, args logTransferArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	amount, err := parsePositiveAmount(args.Amount, "amount")
	if err != nil {
		return errorResult(err)
	}
	toAmount := amount
	if strings.TrimSpace(args.ToAmount) != "" {
		toAmount, err = parsePositiveAmount(args.ToAmount, "to_amount")
		if err != nil {
			return errorResult(err)
		}
	}
	from, err := s.ledger.ResolveAccount(ctx, p, args.FromAccount)
	if err != nil {
		return errorResult(err)
	}
	to, err := s.ledger.ResolveAccount(ctx, p, args.ToAccount)
	if err != nil {
		return errorResult(err)
	}
	categoryID, err := s.transferCategoryID(ctx, p, args.Category)
	if err != nil {
		return errorResult(err)
	}
	ownerID, err := s.ownerID(ctx, p, args.Owner)
	if err != nil {
		return errorResult(err)
	}
	date, err := parseDate(args.Date)
	if err != nil {
		return errorResult(err)
	}
	res, err := s.ledger.CreateTransfer(ctx, p, ledger.CreateTransferInput{
		CreateInput: ledger.CreateInput{
			Transaction: ledger.TransactionInput{
				Description: notePtr(args.Note),
				Datetime:    date,
				OwnerUserID: ownerID,
				CategoryID:  categoryID,
			},
			TagNames:         args.Tags,
			ClientMutationID: idempotencyKey(args.IdempotencyKey),
		},
		Entries: []ledger.EntryInput{
			{Amount: amount.Neg(), AccountID: from.ID},
			{Amount: toAmount, AccountID: to.ID},
		},
	})
	return s.created(ctx, p, res, err)
}

// transferCategoryID resolves the category for a transfer: the named
// one, else a category literally named "Transfer", else the household's
// only transfer category, else an error listing the choices.
func (s *server) transferCategoryID(ctx context.Context, p ledger.Principal, name string) (int, error) {
	if strings.TrimSpace(name) != "" {
		category, err := s.ledger.ResolveCategory(ctx, p, name, "transfer")
		if err != nil {
			return 0, err
		}
		return category.ID, nil
	}
	if category, err := s.ledger.ResolveCategory(ctx, p, "Transfer", "transfer"); err == nil {
		return category.ID, nil
	}
	categories, err := s.ledger.ListCategories(ctx, p, "transfer")
	if err != nil {
		return 0, err
	}
	if len(categories) == 1 {
		return categories[0].ID, nil
	}
	names := make([]string, 0, len(categories))
	for _, c := range categories {
		names = append(names, c.Name)
	}
	return 0, fmt.Errorf("specify a transfer category; available: %s", strings.Join(names, ", "))
}

// --- read tools ---

func (s *server) searchTransactions(ctx context.Context, _ *mcp.CallToolRequest, args searchArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	from, to, err := parseDateRange(args.FromDate, args.ToDate)
	if err != nil {
		return errorResult(err)
	}
	views, err := s.ledger.SearchTransactions(ctx, p, ledger.SearchInput{
		Query:        args.Query,
		CategoryName: args.Category,
		MerchantName: args.Merchant,
		TagName:      args.Tag,
		AccountName:  args.Account,
		From:         from,
		To:           to,
		Limit:        args.Limit,
	})
	if err != nil {
		return errorResult(err)
	}
	out := make([]transactionJSON, 0, len(views))
	for _, v := range views {
		out = append(out, toTransactionJSON(v, false))
	}
	return result(out)
}

func (s *server) listAccounts(ctx context.Context, _ *mcp.CallToolRequest, _ noArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	accounts, err := s.ledger.ListAccounts(ctx, p)
	if err != nil {
		return errorResult(err)
	}
	out := make([]accountJSON, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, toAccountJSON(a))
	}
	return result(out)
}

func (s *server) listCategories(ctx context.Context, _ *mcp.CallToolRequest, args listCategoriesArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	switch args.Type {
	case "", "expense", "income", "transfer", "investment", "setup":
	default:
		return errorResult(fmt.Errorf("type must be expense, income, transfer, investment, or setup, got %q", args.Type))
	}
	categories, err := s.ledger.ListCategories(ctx, p, args.Type)
	if err != nil {
		return errorResult(err)
	}
	type categoryJSON struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	out := make([]categoryJSON, 0, len(categories))
	for _, c := range categories {
		out = append(out, categoryJSON{Name: c.Name, Type: c.Type})
	}
	return result(out)
}

func (s *server) listMerchants(ctx context.Context, _ *mcp.CallToolRequest, _ noArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	merchants, err := s.ledger.ListMerchants(ctx, p)
	if err != nil {
		return errorResult(err)
	}
	names := make([]string, 0, len(merchants))
	for _, m := range merchants {
		names = append(names, m.Name)
	}
	return result(names)
}

func (s *server) listTags(ctx context.Context, _ *mcp.CallToolRequest, _ noArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	tags, err := s.ledger.ListTags(ctx, p)
	if err != nil {
		return errorResult(err)
	}
	names := make([]string, 0, len(tags))
	for _, t := range tags {
		names = append(names, t.Name)
	}
	return result(names)
}

func (s *server) getBalances(ctx context.Context, _ *mcp.CallToolRequest, _ noArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	balances, err := s.ledger.Balances(ctx, p)
	if err != nil {
		return errorResult(err)
	}
	type currencyJSON struct {
		Currency string        `json:"currency"`
		Balance  string        `json:"balance"`
		Value    string        `json:"value"`
		Accounts []accountJSON `json:"accounts"`
	}
	out := make([]currencyJSON, 0, len(balances))
	for _, b := range balances {
		group := currencyJSON{
			Currency: b.Currency,
			Balance:  b.Balance.String(),
			Value:    b.Value.String(),
			Accounts: []accountJSON{},
		}
		for _, a := range b.Accounts {
			group.Accounts = append(group.Accounts, toAccountJSON(a))
		}
		out = append(out, group)
	}
	return result(out)
}

func (s *server) tagSummary(ctx context.Context, _ *mcp.CallToolRequest, args tagSummaryArgs) (*mcp.CallToolResult, any, error) {
	p, err := principal(ctx)
	if err != nil {
		return errorResult(err)
	}
	from, to, err := parseDateRange(args.FromDate, args.ToDate)
	if err != nil {
		return errorResult(err)
	}
	rows, err := s.ledger.TagSummary(ctx, p, args.Tag, from, to)
	if err != nil {
		return errorResult(err)
	}
	type rowJSON struct {
		Tag              string `json:"tag"`
		Currency         string `json:"currency"`
		TotalOut         string `json:"total_out"`
		TotalIn          string `json:"total_in"`
		TransactionCount int    `json:"transaction_count"`
	}
	out := make([]rowJSON, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowJSON{
			Tag:              r.Tag,
			Currency:         r.Currency,
			TotalOut:         r.TotalOut.String(),
			TotalIn:          r.TotalIn.String(),
			TransactionCount: r.TransactionCount,
		})
	}
	return result(out)
}
