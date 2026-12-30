package ledger

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"corgimoney.com/ent"
	"corgimoney.com/ent/account"
	"corgimoney.com/ent/merchant"
	"corgimoney.com/ent/tag"
	"corgimoney.com/ent/transaction"
	"corgimoney.com/ent/transactioncategory"
	"corgimoney.com/ent/transactionentry"
	"corgimoney.com/ent/userhousehold"
	"corgimoney.com/internal/contextkeys"
	"github.com/shopspring/decimal"
)

// Views are transport-friendly snapshots: names resolved, amounts as
// exact decimals, no Ent edges to chase. MCP serializes them directly.

type AccountView struct {
	ID       int             `json:"id"`
	Name     string          `json:"name"`
	Type     string          `json:"type"`
	Category string          `json:"category,omitempty"`
	Currency string          `json:"currency"`
	Owner    string          `json:"owner"`
	Balance  decimal.Decimal `json:"-"`
	Value    decimal.Decimal `json:"-"`
	Archived bool            `json:"archived"`
}

type CategoryView struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Icon string `json:"icon,omitempty"`
}

type MerchantView struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type TagView struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type EntryView struct {
	AccountID int             `json:"account_id"`
	Account   string          `json:"account"`
	Currency  string          `json:"currency"`
	Amount    decimal.Decimal `json:"-"`
}

type TransactionView struct {
	ID               int         `json:"id"`
	Datetime         time.Time   `json:"datetime"`
	Description      string      `json:"description,omitempty"`
	Category         string      `json:"category"`
	CategoryType     string      `json:"category_type"`
	Merchant         string      `json:"merchant,omitempty"`
	Owner            string      `json:"owner"`
	Tags             []string    `json:"tags,omitempty"`
	Entries          []EntryView `json:"entries"`
	Source           string      `json:"source,omitempty"`
	ClientMutationID string      `json:"client_mutation_id,omitempty"`
	Pending          bool        `json:"pending,omitempty"`
}

// SearchInput filters SearchTransactions. Name filters are
// case-insensitive substring matches (search is forgiving; writes
// resolve names strictly). Query matches description, merchant, or
// category text.
type SearchInput struct {
	Query        string
	CategoryID   *int
	CategoryName string
	MerchantID   *int
	MerchantName string
	TagName      string
	AccountID    *int
	AccountName  string
	From         *time.Time
	To           *time.Time
	Limit        int
}

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 100
)

// SearchTransactions returns matching transactions, newest first.
func (s *Service) SearchTransactions(ctx context.Context, p Principal, in SearchInput) ([]TransactionView, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	c := s.clientFor(ctx)

	q := c.Transaction.Query()
	if in.Query != "" {
		q = q.Where(transaction.Or(
			transaction.DescriptionContainsFold(in.Query),
			transaction.HasMerchantWith(merchant.NameContainsFold(in.Query)),
			transaction.HasCategoryWith(transactioncategory.NameContainsFold(in.Query)),
		))
	}
	if in.CategoryID != nil {
		q = q.Where(transaction.CategoryIDEQ(*in.CategoryID))
	}
	if in.CategoryName != "" {
		q = q.Where(transaction.HasCategoryWith(transactioncategory.NameContainsFold(in.CategoryName)))
	}
	if in.MerchantID != nil {
		q = q.Where(transaction.MerchantIDEQ(*in.MerchantID))
	}
	if in.MerchantName != "" {
		q = q.Where(transaction.HasMerchantWith(merchant.NameContainsFold(in.MerchantName)))
	}
	if in.TagName != "" {
		q = q.Where(transaction.HasTagsWith(tag.NameContainsFold(strings.TrimPrefix(in.TagName, "#"))))
	}
	if in.AccountID != nil {
		q = q.Where(transaction.HasTransactionEntriesWith(transactionentry.AccountIDEQ(*in.AccountID)))
	}
	if in.AccountName != "" {
		q = q.Where(transaction.HasTransactionEntriesWith(
			transactionentry.HasAccountWith(account.NameContainsFold(in.AccountName)),
		))
	}
	if in.From != nil {
		q = q.Where(transaction.DatetimeGTE(*in.From))
	}
	if in.To != nil {
		q = q.Where(transaction.DatetimeLTE(*in.To))
	}
	limit := in.Limit
	if limit <= 0 {
		limit = defaultSearchLimit
	}
	if limit > maxSearchLimit {
		limit = maxSearchLimit
	}
	txns, err := q.
		WithCategory().
		WithMerchant().
		WithTags().
		WithUser().
		WithTransactionEntries(func(eq *ent.TransactionEntryQuery) {
			eq.WithAccount(func(aq *ent.AccountQuery) {
				aq.WithHouseholdCurrency()
			})
		}).
		Order(ent.Desc(transaction.FieldDatetime), ent.Desc(transaction.FieldID)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]TransactionView, 0, len(txns))
	for _, txn := range txns {
		views = append(views, transactionView(txn))
	}
	return views, nil
}

func transactionView(txn *ent.Transaction) TransactionView {
	v := TransactionView{
		ID:          txn.ID,
		Datetime:    txn.Datetime,
		Description: txn.Description,
		Pending:     txn.Pending,
		Entries:     []EntryView{},
	}
	if txn.Edges.Category != nil {
		v.Category = txn.Edges.Category.Name
		v.CategoryType = string(txn.Edges.Category.Type)
	}
	if txn.Edges.Merchant != nil {
		v.Merchant = txn.Edges.Merchant.Name
	}
	if txn.Edges.User != nil {
		v.Owner = txn.Edges.User.Name
	}
	for _, t := range txn.Edges.Tags {
		v.Tags = append(v.Tags, t.Name)
	}
	sort.Strings(v.Tags)
	for _, e := range txn.Edges.TransactionEntries {
		ev := EntryView{AccountID: e.AccountID, Amount: e.Amount}
		if e.Edges.Account != nil {
			ev.Account = e.Edges.Account.Name
			if e.Edges.Account.Edges.HouseholdCurrency != nil {
				ev.Currency = e.Edges.Account.Edges.HouseholdCurrency.Code
			}
		}
		v.Entries = append(v.Entries, ev)
	}
	if txn.Source != nil {
		v.Source = *txn.Source
	}
	if txn.ClientMutationID != nil {
		v.ClientMutationID = *txn.ClientMutationID
	}
	return v
}

// TransactionViewByID loads one transaction as a view (used to echo a
// just-created or replayed transaction back to the caller).
func (s *Service) TransactionViewByID(ctx context.Context, p Principal, id int) (*TransactionView, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	txn, err := s.clientFor(ctx).Transaction.Query().
		Where(transaction.IDEQ(id)).
		WithCategory().
		WithMerchant().
		WithTags().
		WithUser().
		WithTransactionEntries(func(eq *ent.TransactionEntryQuery) {
			eq.WithAccount(func(aq *ent.AccountQuery) {
				aq.WithHouseholdCurrency()
			})
		}).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	v := transactionView(txn)
	return &v, nil
}

func accountView(a *ent.Account) AccountView {
	v := AccountView{
		ID:       a.ID,
		Name:     a.Name,
		Type:     string(a.Type),
		Balance:  a.Balance,
		Value:    a.Value,
		Archived: a.Archived,
	}
	if a.Category != nil {
		v.Category = string(*a.Category)
	}
	if a.Edges.HouseholdCurrency != nil {
		v.Currency = a.Edges.HouseholdCurrency.Code
	}
	if a.Edges.User != nil {
		v.Owner = a.Edges.User.Name
	}
	return v
}

func (s *Service) accounts(ctx context.Context, p Principal) ([]*ent.Account, error) {
	return s.clientFor(ctx).Account.Query().
		WithHouseholdCurrency().
		WithUser().
		Order(ent.Asc(account.FieldName), ent.Asc(account.FieldID)).
		All(ctx)
}

// ListAccounts returns every account in the household, archived
// included (flagged), ordered by name.
func (s *Service) ListAccounts(ctx context.Context, p Principal) ([]AccountView, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	accounts, err := s.accounts(ctx, p)
	if err != nil {
		return nil, err
	}
	views := make([]AccountView, 0, len(accounts))
	for _, a := range accounts {
		views = append(views, accountView(a))
	}
	return views, nil
}

// ListCategories returns household categories, optionally filtered by
// type ("expense", "income", "transfer", "investment", "setup").
func (s *Service) ListCategories(ctx context.Context, p Principal, categoryType string) ([]CategoryView, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	q := s.clientFor(ctx).TransactionCategory.Query()
	if categoryType != "" {
		q = q.Where(transactioncategory.TypeEQ(transactioncategory.Type(categoryType)))
	}
	categories, err := q.
		Order(ent.Asc(transactioncategory.FieldType), ent.Asc(transactioncategory.FieldName)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]CategoryView, 0, len(categories))
	for _, cat := range categories {
		views = append(views, CategoryView{
			ID:   cat.ID,
			Name: cat.Name,
			Type: string(cat.Type),
			Icon: cat.Icon,
		})
	}
	return views, nil
}

// ListMerchants returns household merchants ordered by name.
func (s *Service) ListMerchants(ctx context.Context, p Principal) ([]MerchantView, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	merchants, err := s.clientFor(ctx).Merchant.Query().
		Order(ent.Asc(merchant.FieldNameKey)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]MerchantView, 0, len(merchants))
	for _, m := range merchants {
		views = append(views, MerchantView{ID: m.ID, Name: m.Name})
	}
	return views, nil
}

// ListTags returns household tags ordered by name.
func (s *Service) ListTags(ctx context.Context, p Principal) ([]TagView, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	tags, err := s.clientFor(ctx).Tag.Query().
		Order(ent.Asc(tag.FieldNameKey)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]TagView, 0, len(tags))
	for _, t := range tags {
		views = append(views, TagView{ID: t.ID, Name: t.Name})
	}
	return views, nil
}

// CurrencyBalances groups account balances by currency. Balance is the
// cash portion; Value includes investments. Archived accounts are
// excluded (their balances are zero by invariant).
type CurrencyBalances struct {
	Currency string          `json:"currency"`
	Balance  decimal.Decimal `json:"-"`
	Value    decimal.Decimal `json:"-"`
	Accounts []AccountView   `json:"accounts"`
}

// Balances returns per-currency totals with the accounts behind them.
func (s *Service) Balances(ctx context.Context, p Principal) ([]CurrencyBalances, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	accounts, err := s.accounts(ctx, p)
	if err != nil {
		return nil, err
	}
	byCurrency := map[string]*CurrencyBalances{}
	var order []string
	for _, a := range accounts {
		if a.Archived {
			continue
		}
		v := accountView(a)
		group, ok := byCurrency[v.Currency]
		if !ok {
			group = &CurrencyBalances{Currency: v.Currency}
			byCurrency[v.Currency] = group
			order = append(order, v.Currency)
		}
		group.Balance = group.Balance.Add(v.Balance)
		group.Value = group.Value.Add(v.Value)
		group.Accounts = append(group.Accounts, v)
	}
	sort.Strings(order)
	out := make([]CurrencyBalances, 0, len(order))
	for _, code := range order {
		out = append(out, *byCurrency[code])
	}
	return out, nil
}

// TagSummaryRow aggregates one tag in one currency over a period:
// expense money out, income money in, and distinct transaction count.
// A multi-tag transaction counts once per tag (same convention as the
// insights UI), and transfer/investment/setup transactions count
// without contributing to either total.
type TagSummaryRow struct {
	Tag              string          `json:"tag"`
	Currency         string          `json:"currency"`
	TotalOut         decimal.Decimal `json:"-"`
	TotalIn          decimal.Decimal `json:"-"`
	TransactionCount int             `json:"transaction_count"`
}

// TagSummary aggregates tagged transactions, optionally restricted to
// one tag name (substring, case-insensitive) and a date range. Rows
// are ordered by tag, then currency. Amounts are entry sums in the
// account's own currency — never FX-converted — so each currency gets
// its own row.
func (s *Service) TagSummary(ctx context.Context, p Principal, tagName string, from, to *time.Time) ([]TagSummaryRow, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	q := s.clientFor(ctx).Transaction.Query().
		Where(transaction.HasTags())
	if tagName != "" {
		q = q.Where(transaction.HasTagsWith(tag.NameContainsFold(strings.TrimPrefix(tagName, "#"))))
	}
	if from != nil {
		q = q.Where(transaction.DatetimeGTE(*from))
	}
	if to != nil {
		q = q.Where(transaction.DatetimeLTE(*to))
	}
	txns, err := q.
		WithCategory().
		WithTags().
		WithTransactionEntries(func(eq *ent.TransactionEntryQuery) {
			eq.WithAccount(func(aq *ent.AccountQuery) {
				aq.WithHouseholdCurrency()
			})
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}

	type key struct{ tag, currency string }
	rows := map[key]*TagSummaryRow{}
	counted := map[key]map[int]bool{}
	for _, txn := range txns {
		catType := ""
		if txn.Edges.Category != nil {
			catType = string(txn.Edges.Category.Type)
		}
		for _, t := range txn.Edges.Tags {
			if tagName != "" && !strings.Contains(FoldedNameKey(t.Name), FoldedNameKey(strings.TrimPrefix(tagName, "#"))) {
				continue
			}
			if len(txn.Edges.TransactionEntries) == 0 {
				// Share transfers have lots but no cash entries; they
				// still count, under an empty currency.
				k := key{t.Name, ""}
				row := rows[k]
				if row == nil {
					row = &TagSummaryRow{Tag: t.Name}
					rows[k] = row
					counted[k] = map[int]bool{}
				}
				if !counted[k][txn.ID] {
					counted[k][txn.ID] = true
					row.TransactionCount++
				}
				continue
			}
			for _, e := range txn.Edges.TransactionEntries {
				currency := ""
				if e.Edges.Account != nil && e.Edges.Account.Edges.HouseholdCurrency != nil {
					currency = e.Edges.Account.Edges.HouseholdCurrency.Code
				}
				k := key{t.Name, currency}
				row := rows[k]
				if row == nil {
					row = &TagSummaryRow{Tag: t.Name, Currency: currency}
					rows[k] = row
					counted[k] = map[int]bool{}
				}
				if !counted[k][txn.ID] {
					counted[k][txn.ID] = true
					row.TransactionCount++
				}
				switch catType {
				case string(transactioncategory.TypeExpense):
					row.TotalOut = row.TotalOut.Sub(e.Amount)
				case string(transactioncategory.TypeIncome):
					row.TotalIn = row.TotalIn.Add(e.Amount)
				}
			}
		}
	}
	out := make([]TagSummaryRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tag != out[j].Tag {
			return out[i].Tag < out[j].Tag
		}
		return out[i].Currency < out[j].Currency
	})
	return out, nil
}

// ResolveError is returned when a name cannot be resolved to exactly
// one entity. Candidates carries the names the caller should pick from
// (substring matches when ambiguous, everything available on a miss,
// capped) so an agent can self-correct without another round trip.
type ResolveError struct {
	Kind       string
	Name       string
	Candidates []string
	Ambiguous  bool
}

func (e *ResolveError) Error() string {
	if e.Ambiguous {
		return fmt.Sprintf("%q matches multiple %ss: %s — use a more specific name",
			e.Name, e.Kind, strings.Join(e.Candidates, ", "))
	}
	if len(e.Candidates) == 0 {
		return fmt.Sprintf("no %s named %q exists in this household", e.Kind, e.Name)
	}
	return fmt.Sprintf("no %s named %q; available %ss: %s",
		e.Kind, e.Name, e.Kind, strings.Join(e.Candidates, ", "))
}

const maxCandidates = 25

// resolveByName picks the unique entity whose folded name exactly
// matches, else the unique substring match, else a ResolveError.
// label disambiguates candidates (owner, currency, type).
func resolveByName[T any](kind, name string, items []T, nameOf, labelOf func(T) string) (T, error) {
	var zero T
	needle := FoldedNameKey(NormalizeName(name))
	if needle == "" {
		return zero, &ResolveError{Kind: kind, Name: name}
	}
	var exact, partial []T
	for _, item := range items {
		folded := FoldedNameKey(NormalizeName(nameOf(item)))
		switch {
		case folded == needle:
			exact = append(exact, item)
		case strings.Contains(folded, needle):
			partial = append(partial, item)
		}
	}
	if len(exact) == 1 {
		return exact[0], nil
	}
	if len(exact) > 1 {
		return zero, &ResolveError{Kind: kind, Name: name, Ambiguous: true, Candidates: labels(exact, labelOf)}
	}
	if len(partial) == 1 {
		return partial[0], nil
	}
	if len(partial) > 1 {
		return zero, &ResolveError{Kind: kind, Name: name, Ambiguous: true, Candidates: labels(partial, labelOf)}
	}
	return zero, &ResolveError{Kind: kind, Name: name, Candidates: labels(items, labelOf)}
}

func labels[T any](items []T, labelOf func(T) string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, labelOf(item))
		if len(out) >= maxCandidates {
			out = append(out, "…")
			break
		}
	}
	return out
}

// ResolveAccount finds an account by name: exact folded match first,
// then unique substring. Archived accounts are not candidates.
func (s *Service) ResolveAccount(ctx context.Context, p Principal, name string) (*ent.Account, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	accounts, err := s.accounts(ctx, p)
	if err != nil {
		return nil, err
	}
	active := accounts[:0]
	for _, a := range accounts {
		if !a.Archived {
			active = append(active, a)
		}
	}
	return resolveByName("account", name, active,
		func(a *ent.Account) string { return a.Name },
		func(a *ent.Account) string {
			v := accountView(a)
			return fmt.Sprintf("%s (%s, %s)", v.Name, v.Owner, v.Currency)
		})
}

// ResolveCategory finds a category by name within a type ("expense",
// "income", "transfer", ...). An empty type searches all types, where
// the same name may exist once per type and resolve as ambiguous.
func (s *Service) ResolveCategory(ctx context.Context, p Principal, name, categoryType string) (*ent.TransactionCategory, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	q := s.clientFor(ctx).TransactionCategory.Query()
	if categoryType != "" {
		q = q.Where(transactioncategory.TypeEQ(transactioncategory.Type(categoryType)))
	}
	categories, err := q.Order(ent.Asc(transactioncategory.FieldName)).All(ctx)
	if err != nil {
		return nil, err
	}
	kind := "category"
	if categoryType != "" {
		kind = categoryType + " category"
	}
	return resolveByName(kind, name, categories,
		func(c *ent.TransactionCategory) string { return c.Name },
		func(c *ent.TransactionCategory) string {
			return fmt.Sprintf("%s (%s)", c.Name, c.Type)
		})
}

// ResolveMerchant finds an existing merchant by name. (Expense creation
// get-or-creates merchants instead; this is for lookups.)
func (s *Service) ResolveMerchant(ctx context.Context, p Principal, name string) (*ent.Merchant, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	merchants, err := s.clientFor(ctx).Merchant.Query().
		Order(ent.Asc(merchant.FieldNameKey)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return resolveByName("merchant", name, merchants,
		func(m *ent.Merchant) string { return m.Name },
		func(m *ent.Merchant) string { return m.Name })
}

// ResolveOwner finds a household member (including the synthetic joint
// user) by name, for attributing a transaction to someone other than
// the caller.
func (s *Service) ResolveOwner(ctx context.Context, p Principal, name string) (*ent.User, error) {
	if err := p.requireRead(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	bypassCtx := contextkeys.NewPrivacyBypassContext(ctx)
	memberships, err := s.clientFor(ctx).UserHousehold.Query().
		Where(userhousehold.HouseholdIDEQ(p.HouseholdID)).
		WithUser().
		All(bypassCtx)
	if err != nil {
		return nil, err
	}
	users := make([]*ent.User, 0, len(memberships))
	for _, m := range memberships {
		if m.Edges.User != nil {
			users = append(users, m.Edges.User)
		}
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Name < users[j].Name })
	return resolveByName("owner", name, users,
		func(u *ent.User) string { return u.Name },
		func(u *ent.User) string {
			if u.IsSynthetic {
				return u.Name + " (joint)"
			}
			return u.Name
		})
}
