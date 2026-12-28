package gql

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"corgimoney.com/ent"
	"corgimoney.com/ent/account"
	"corgimoney.com/ent/tag"
	"corgimoney.com/ent/transaction"
	"corgimoney.com/ent/transactioncategory"
	"corgimoney.com/ent/userhousehold"
	"corgimoney.com/gql/model"
	"corgimoney.com/internal/contextkeys"
	"github.com/shopspring/decimal"
)

func tagNamesOf(t *testing.T, ctx context.Context, c *ent.Client, txnID int) []string {
	t.Helper()
	tags := c.Transaction.QueryTags(c.Transaction.GetX(ctx, txnID)).AllX(ctx)
	names := make([]string, len(tags))
	for i, tg := range tags {
		names[i] = tg.Name
	}
	sort.Strings(names)
	return names
}

func TestTagNameNormalization(t *testing.T) {
	valid := map[string][2]string{
		"#Tokyo-Trip":   {"Tokyo-Trip", "tokyo-trip"},
		" tokyo-trip ":  {"tokyo-trip", "tokyo-trip"},
		"#东京之旅":         {"东京之旅", "东京之旅"},
		"CAFÉ":          {"CAFÉ", "café"},
		"cafe\u0301":    {"café", "café"},
		"#furnishing_2": {"furnishing_2", "furnishing_2"},
	}
	for raw, want := range valid {
		display, key, err := tagNameKey(raw)
		if err != nil || display != want[0] || key != want[1] {
			t.Errorf("tagNameKey(%q) = %q, %q, %v; want %q, %q", raw, display, key, err, want[0], want[1])
		}
	}
	if _, _, err := tagNameKey(strings.Repeat("店", 50)); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"", "#", "  ", "two words", "a#b", "##x", "#a b", "a\tb", strings.Repeat("店", 51)} {
		if _, _, err := tagNameKey(raw); err == nil {
			t.Errorf("tagNameKey(%q) accepted", raw)
		}
	}
}

func TestTagAttachLifecycleAndPrivacy(t *testing.T) {
	f := setupMemberFixture(t)
	ctx := memberCallCtx(f.client, f.adminUser.ID, f.household.ID)
	c := f.client
	mr := &mutationResolver{newMemberTestResolver(c)}
	acc := c.Account.Create().SetHouseholdID(f.household.ID).SetUserID(f.adminUser.ID).SetHouseholdCurrencyID(f.primaryCurrency.ID).SetType(account.TypeLiquidity).SetName("Cash").SaveX(ctx)
	acc2 := c.Account.Create().SetHouseholdID(f.household.ID).SetUserID(f.adminUser.ID).SetHouseholdCurrencyID(f.primaryCurrency.ID).SetType(account.TypeLiquidity).SetName("Savings").SaveX(ctx)
	expense := c.TransactionCategory.Create().SetHouseholdID(f.household.ID).SetType(transactioncategory.TypeExpense).SetName("Food").SetIcon("food").SaveX(ctx)
	income := c.TransactionCategory.Create().SetHouseholdID(f.household.ID).SetType(transactioncategory.TypeIncome).SetName("Salary").SetIcon("salary").SaveX(ctx)
	transfer := c.TransactionCategory.Create().SetHouseholdID(f.household.ID).SetType(transactioncategory.TypeTransfer).SetName("Transfer").SetIcon("transfer").SaveX(ctx)

	// Create expense with duplicate spellings: deduped case-insensitively,
	// leading '#' stripped, first display case kept.
	result, err := mr.CreateExpense(ctx, model.CreateExpenseInputCustom{
		TagNames:         []string{"#Furnishing", "tokyo-trip", "FURNISHING"},
		Transaction:      &ent.CreateTransactionInput{Datetime: time.Now(), UserID: f.adminUser.ID, CategoryID: expense.ID},
		TransactionEntry: &ent.CreateTransactionEntryInput{AccountID: acc.ID, Amount: decimal.NewFromInt(-12)},
	})
	if err != nil {
		t.Fatal(err)
	}
	txnID := result.Node.ID
	if got := tagNamesOf(t, ctx, c, txnID); fmt.Sprint(got) != "[Furnishing tokyo-trip]" {
		t.Fatal(got)
	}
	furnishing := c.Tag.Query().Where(tag.NameKeyEQ("furnishing")).OnlyX(ctx)

	// Income and transfer reuse the same household tags by name.
	incomeResult, err := mr.CreateIncome(ctx, model.CreateIncomeInputCustom{
		TagNames:         []string{"furnishing", "#Refund"},
		Transaction:      &ent.CreateTransactionInput{Datetime: time.Now(), UserID: f.adminUser.ID, CategoryID: income.ID},
		TransactionEntry: &ent.CreateTransactionEntryInput{AccountID: acc.ID, Amount: decimal.NewFromInt(5)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := tagNamesOf(t, ctx, c, incomeResult.Node.ID); fmt.Sprint(got) != "[Furnishing Refund]" {
		t.Fatal(got)
	}
	transferResult, err := mr.CreateTransfer(ctx, model.CreateTransferInputCustom{
		TagNames:    []string{"#TOKYO-TRIP"},
		Transaction: &ent.CreateTransactionInput{Datetime: time.Now(), UserID: f.adminUser.ID, CategoryID: transfer.ID},
		TransactionEntries: []*ent.CreateTransactionEntryInput{
			{AccountID: acc.ID, Amount: decimal.NewFromInt(-50)},
			{AccountID: acc2.ID, Amount: decimal.NewFromInt(50)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := tagNamesOf(t, ctx, c, transferResult.Node.ID); fmt.Sprint(got) != "[tokyo-trip]" {
		t.Fatal(got)
	}
	if n := c.Tag.Query().CountX(ctx); n != 3 {
		t.Fatalf("expected 3 tags after get-or-create reuse, got %d", n)
	}

	// createTag get-or-creates; updateTag renames and rejects conflicts.
	same, err := mr.CreateTag(ctx, "#furnishing")
	if err != nil || same.ID != furnishing.ID {
		t.Fatalf("createTag not idempotent: %v %v", same, err)
	}
	renamed := "home-furnishing"
	if _, err := mr.UpdateTag(ctx, furnishing.ID, &renamed); err != nil {
		t.Fatal(err)
	}
	conflict := "TOKYO-TRIP"
	if _, err := mr.UpdateTag(ctx, furnishing.ID, &conflict); err == nil {
		t.Fatal("rename onto existing tag allowed")
	}
	renamedBack := "Furnishing"
	if _, err := mr.UpdateTag(ctx, furnishing.ID, &renamedBack); err != nil {
		t.Fatal(err)
	}

	// Update semantics: nil unchanged, provided list replaces, empty clears.
	if _, err := mr.UpdateTransaction(ctx, txnID, ent.UpdateTransactionInput{}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := tagNamesOf(t, ctx, c, txnID); len(got) != 2 {
		t.Fatalf("nil tagNames changed tags: %v", got)
	}
	if _, err := mr.UpdateTransaction(ctx, txnID, ent.UpdateTransactionInput{}, nil, []string{"#New-Project"}); err != nil {
		t.Fatal(err)
	}
	if got := tagNamesOf(t, ctx, c, txnID); fmt.Sprint(got) != "[New-Project]" {
		t.Fatalf("replace failed: %v", got)
	}
	if _, err := mr.UpdateTransaction(ctx, txnID, ent.UpdateTransactionInput{}, nil, []string{}); err != nil {
		t.Fatal(err)
	}
	if got := tagNamesOf(t, ctx, c, txnID); len(got) != 0 {
		t.Fatalf("empty tagNames did not clear: %v", got)
	}
	if _, err := mr.UpdateTransaction(ctx, txnID, ent.UpdateTransactionInput{}, nil, []string{"furnishing"}); err != nil {
		t.Fatal(err)
	}
	if n := c.Tag.Query().CountX(ctx); n != 4 {
		t.Fatalf("re-attach created a duplicate tag, count %d", n)
	}

	// Invalid names reject the whole write and create nothing.
	txnsBefore := c.Transaction.Query().CountX(ctx)
	if _, err := mr.CreateExpense(ctx, model.CreateExpenseInputCustom{
		TagNames:         []string{"good-new-tag", "bad name"},
		Transaction:      &ent.CreateTransactionInput{Datetime: time.Now(), UserID: f.adminUser.ID, CategoryID: expense.ID},
		TransactionEntry: &ent.CreateTransactionEntryInput{AccountID: acc.ID, Amount: decimal.NewFromInt(-1)},
	}); err == nil {
		t.Fatal("invalid tag name accepted")
	}
	if c.Transaction.Query().CountX(ctx) != txnsBefore || c.Tag.Query().Where(tag.NameKeyEQ("good-new-tag")).CountX(ctx) != 0 {
		t.Fatal("invalid tag write left partial state")
	}

	// Cross-household isolation: no read, rename, or attach; the same name
	// in another household is a distinct tag.
	other := memberCallCtx(c, f.adminUser.ID, f.otherHousehold.ID)
	if _, err := c.Tag.Get(other, furnishing.ID); err == nil {
		t.Fatal("cross-household tag read")
	}
	if _, err := mr.UpdateTag(other, furnishing.ID, &renamed); err == nil {
		t.Fatal("cross-household tag rename")
	}
	if _, err := mr.UpdateTransaction(other, txnID, ent.UpdateTransactionInput{}, nil, []string{"sneaky"}); err == nil {
		t.Fatal("cross-household tag attach")
	}
	if n := c.Tag.Query().Where(tag.NameKeyEQ("sneaky")).CountX(other); n != 0 {
		t.Fatal("cross-household attach created a tag")
	}
	bypass := contextkeys.NewPrivacyBypassContext(context.Background())
	c.UserHousehold.Create().SetUserID(f.adminUser.ID).SetHouseholdID(f.otherHousehold.ID).SetRole(userhousehold.RoleAdmin).SetHouseholdCurrencyID(f.otherCurrency.ID).SaveX(bypass)
	foreign, err := mr.CreateTag(other, "furnishing")
	if err != nil {
		t.Fatal(err)
	}
	if foreign.ID == furnishing.ID || foreign.HouseholdID != f.otherHousehold.ID {
		t.Fatalf("same-named foreign tag not isolated: %+v", foreign)
	}
	if got := tagNamesOf(t, ctx, c, txnID); fmt.Sprint(got) != "[Furnishing]" {
		t.Fatalf("foreign tag leaked into household: %v", got)
	}
}

func TestTagGraphQLSemantics(t *testing.T) {
	f := setupMemberFixture(t)
	ctx := memberCallCtx(f.client, f.adminUser.ID, f.household.ID)
	c := f.client
	acc := c.Account.Create().SetHouseholdID(f.household.ID).SetUserID(f.adminUser.ID).SetHouseholdCurrencyID(f.primaryCurrency.ID).SetType(account.TypeLiquidity).SetName("Cash").SaveX(ctx)
	cat := c.TransactionCategory.Create().SetHouseholdID(f.household.ID).SetType(transactioncategory.TypeExpense).SetName("Food").SetIcon("food").SaveX(ctx)

	body := merchantGraphQL(t, c, ctx, `mutation($input:CreateExpenseInputCustom!){createExpense(input:$input){node{id tags(first:10){edges{node{name}}}}}}`,
		map[string]any{"input": map[string]any{
			"tagNames":         []string{"#tokyo-trip", "Furnishing"},
			"transaction":      map[string]any{"datetime": time.Now().Format(time.RFC3339), "categoryID": fmt.Sprint(cat.ID), "userID": fmt.Sprint(f.adminUser.ID)},
			"transactionEntry": map[string]any{"accountID": fmt.Sprint(acc.ID), "amount": "-12"},
		}})
	if !strings.Contains(body, `"tokyo-trip"`) || !strings.Contains(body, `"Furnishing"`) {
		t.Fatal(body)
	}
	txn := c.Transaction.Query().OnlyX(ctx)

	// Omitted and explicit-null tagNames leave tags unchanged; [] clears.
	for _, vars := range []map[string]any{
		{"id": fmt.Sprint(txn.ID), "input": map[string]any{}},
		{"id": fmt.Sprint(txn.ID), "input": map[string]any{}, "tagNames": nil},
	} {
		body = merchantGraphQL(t, c, ctx, `mutation($id:ID!,$input:UpdateTransactionInput!,$tagNames:[String!]){updateTransaction(id:$id,input:$input,tagNames:$tagNames){node{id}}}`, vars)
		if strings.Contains(body, "errors") {
			t.Fatal(body)
		}
		if got := tagNamesOf(t, ctx, c, txn.ID); len(got) != 2 {
			t.Fatalf("omitted/null tagNames changed tags: %v (%s)", got, body)
		}
	}
	body = merchantGraphQL(t, c, ctx, `mutation($id:ID!,$input:UpdateTransactionInput!,$tagNames:[String!]){updateTransaction(id:$id,input:$input,tagNames:$tagNames){node{id}}}`, map[string]any{"id": fmt.Sprint(txn.ID), "input": map[string]any{}, "tagNames": []string{}})
	if strings.Contains(body, "errors") {
		t.Fatal(body)
	}
	if got := tagNamesOf(t, ctx, c, txn.ID); len(got) != 0 {
		t.Fatalf("empty tagNames did not clear via GraphQL: %v", got)
	}

	// Household tags connection, createTag, and Tag.insights over GraphQL.
	ctx = context.WithValue(ctx, contextkeys.DisplayCurrencyKey(), &contextkeys.DisplayCurrency{HouseholdCurrencyID: f.primaryCurrency.ID, Code: f.primaryCurrency.Code})
	body = merchantGraphQL(t, c, ctx, `mutation{createTag(name:"#tokyo-trip"){id name}}`, nil)
	if !strings.Contains(body, `"tokyo-trip"`) || strings.Contains(body, "errors") {
		t.Fatal(body)
	}
	body = merchantGraphQL(t, c, ctx, `query{household{tags(first:10){totalCount edges{node{name}}} tagInsights(period:{startDate:"2020-01-01T00:00:00Z",endDate:"2030-01-01T00:00:00Z"}){currencyCode total{total totalIn totalOut net transactionCount} tags{tag{name} summary{total}} untagged{total transactionCount}}}}`, nil)
	if strings.Contains(body, "errors") || !strings.Contains(body, `"totalCount":2`) || !strings.Contains(body, `"untagged"`) {
		t.Fatal(body)
	}
	tagID := c.Tag.Query().Where(tag.NameKeyEQ("tokyo-trip")).OnlyX(ctx).ID
	body = merchantGraphQL(t, c, ctx, `query($id:ID!){node(id:$id){... on Tag{name insights(period:{startDate:"2020-01-01T00:00:00Z",endDate:"2030-01-01T00:00:00Z"}){period{total transactionCount} lifetime{total} categories{total} monthly{month total}} transactions(first:10,orderBy:{field:DATETIME,direction:ASC}){totalCount}}}}`, map[string]any{"id": fmt.Sprint(tagID)})
	if strings.Contains(body, "errors") || !strings.Contains(body, `"insights"`) {
		t.Fatal(body)
	}
}

func TestTagInsightsMultiTagAndTypes(t *testing.T) {
	f := setupMemberFixture(t)
	pairHouseholdWithMember(t, f)
	ctx := memberCallCtx(f.client, f.adminUser.ID, f.household.ID)
	c := f.client
	r := newMemberTestResolver(c)
	mr := &mutationResolver{r}
	ctx = context.WithValue(ctx, contextkeys.DisplayCurrencyKey(), &contextkeys.DisplayCurrency{HouseholdCurrencyID: f.primaryCurrency.ID, Code: f.primaryCurrency.Code})
	tokyo, err := mr.CreateTag(ctx, "#tokyo-trip")
	if err != nil {
		t.Fatal(err)
	}
	furnishing, err := mr.CreateTag(ctx, "furnishing")
	if err != nil {
		t.Fatal(err)
	}
	unused, err := mr.CreateTag(ctx, "unused")
	if err != nil {
		t.Fatal(err)
	}
	cad := c.HouseholdCurrency.Create().SetHouseholdID(f.household.ID).SetCode("CAD").SaveX(ctx)
	c.HouseholdRate.Create().SetHouseholdID(f.household.ID).SetFromCurrencyID(cad.ID).SetToCurrencyID(f.primaryCurrency.ID).SetRate(decimal.RequireFromString("0.73")).SaveX(ctx)
	a := c.Account.Create().SetHouseholdID(f.household.ID).SetUserID(f.adminUser.ID).SetHouseholdCurrencyID(f.primaryCurrency.ID).SetName("A").SetType(account.TypeLiquidity).SaveX(ctx)
	b := c.Account.Create().SetHouseholdID(f.household.ID).SetUserID(f.memberUser.ID).SetHouseholdCurrencyID(cad.ID).SetName("B").SetType(account.TypeLiquidity).SaveX(ctx)
	food := c.TransactionCategory.Create().SetHouseholdID(f.household.ID).SetType(transactioncategory.TypeExpense).SetName("Food").SetIcon("food").SaveX(ctx)
	salary := c.TransactionCategory.Create().SetHouseholdID(f.household.ID).SetType(transactioncategory.TypeIncome).SetName("Salary").SetIcon("salary").SaveX(ctx)
	transfer := c.TransactionCategory.Create().SetHouseholdID(f.household.ID).SetType(transactioncategory.TypeTransfer).SetName("Transfer").SetIcon("transfer").SaveX(ctx)
	investment := c.TransactionCategory.Create().SetHouseholdID(f.household.ID).SetType(transactioncategory.TypeInvestment).SetName("Buy").SetIcon("buy").SaveX(ctx)

	type entry struct {
		acc    *ent.Account
		amount string
	}
	add := func(date string, cat *ent.TransactionCategory, tags []*ent.Tag, excluded bool, entries ...entry) *ent.Transaction {
		when, err := time.Parse(time.RFC3339, date)
		if err != nil {
			t.Fatal(err)
		}
		create := c.Transaction.Create().SetHouseholdID(f.household.ID).SetUserID(f.adminUser.ID).SetCategoryID(cat.ID).SetDatetime(when).SetExcludeFromReports(excluded)
		for _, tg := range tags {
			create.AddTagIDs(tg.ID)
		}
		txn := create.SaveX(ctx)
		for _, e := range entries {
			c.TransactionEntry.Create().SetHouseholdID(f.household.ID).SetTransactionID(txn.ID).SetAccountID(e.acc.ID).SetAmount(decimal.RequireFromString(e.amount)).SaveX(ctx)
		}
		return txn
	}
	shared := add("2026-01-15T12:00:00Z", food, []*ent.Tag{tokyo, furnishing}, false, entry{a, "-10.01"}, entry{b, "-5.23"})
	add("2026-01-20T12:00:00Z", food, []*ent.Tag{tokyo}, false, entry{a, "-2"})
	add("2026-01-22T12:00:00Z", food, nil, false, entry{a, "-3"})
	add("2025-12-20T12:00:00Z", food, []*ent.Tag{tokyo}, false, entry{a, "-7"})
	add("2026-01-23T12:00:00Z", food, []*ent.Tag{tokyo}, true, entry{a, "-999"})
	add("2026-01-25T12:00:00Z", salary, []*ent.Tag{tokyo}, false, entry{a, "100"})
	add("2026-01-26T12:00:00Z", transfer, []*ent.Tag{tokyo}, false, entry{a, "-50"}, entry{a, "50"})
	move := add("2026-01-27T12:00:00Z", investment, []*ent.Tag{tokyo}, false)

	period := model.TimePeriodInput{StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)}
	detail, err := r.tagDetail(ctx, tokyo, period, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Period: out 10.01 + 5.23*0.73 + 2 = 15.8279; in 100; transfer and
	// entry-less investment transactions count but move no money.
	if detail.Period.Total != "15.8279" || detail.Period.TotalOut != "15.8279" || detail.Period.TotalIn != "100" || detail.Period.Net != "84.1721" || detail.Period.TransactionCount != 5 || detail.Period.Average != "3.16558" {
		t.Fatalf("period %+v", detail.Period)
	}
	if detail.Lifetime.Total != "22.8279" || detail.Lifetime.TransactionCount != 6 {
		t.Fatalf("lifetime %+v", detail.Lifetime)
	}
	if len(detail.Categories) != 4 || detail.Categories[0].Category.ID != food.ID || detail.Categories[0].Total != "15.8279" || detail.Categories[0].TransactionCount != 2 || detail.Categories[1].Category.ID != salary.ID || detail.Categories[1].TotalIn != "100" {
		t.Fatalf("categories %+v", detail.Categories)
	}
	if len(detail.Monthly) != 1 || detail.Monthly[0].Month != "2026-01" || detail.Monthly[0].Total != "15.8279" || detail.Monthly[0].Net != "84.1721" {
		t.Fatalf("monthly %+v", detail.Monthly)
	}

	// Chronological project ledger ordering (Tag.transactions orderBy).
	ledger := c.Tag.QueryTransactions(tokyo).Where(transaction.ExcludeFromReportsEQ(false)).Order(ent.Asc(transaction.FieldDatetime), ent.Asc(transaction.FieldID)).AllX(ctx)
	if len(ledger) != 6 || ledger[0].Datetime.Year() != 2025 || ledger[len(ledger)-1].ID != move.ID {
		t.Fatalf("ledger order %v", ledger)
	}
	_ = shared

	// Overview: total counts the shared transaction once, each tag counts
	// it, untagged is its own subset, unused tags appear with zeroes.
	overview, err := r.tagOverview(ctx, f.household.ID, period, nil)
	if err != nil {
		t.Fatal(err)
	}
	if overview.Total.Total != "18.8279" || overview.Total.TotalIn != "100" || overview.Total.TransactionCount != 6 || overview.Untagged.Total != "3" || overview.Untagged.TransactionCount != 1 {
		t.Fatalf("overview total %+v untagged %+v", overview.Total, overview.Untagged)
	}
	if len(overview.Tags) != 3 || overview.Tags[0].Tag.ID != tokyo.ID || overview.Tags[1].Tag.ID != furnishing.ID || overview.Tags[1].Summary.Total != "13.8279" || overview.Tags[1].Summary.TransactionCount != 1 || overview.Tags[2].Tag.ID != unused.ID || overview.Tags[2].Summary.Total != "0" {
		t.Fatalf("overview tags %+v", overview.Tags)
	}

	// Member scope is entry-level, like merchants.
	scoped, err := r.tagDetail(ctx, tokyo, period, []int{f.memberUser.ID})
	if err != nil {
		t.Fatal(err)
	}
	if decimal.RequireFromString(scoped.Period.Total).Round(12).String() != "3.8179" || scoped.Period.TransactionCount != 1 || scoped.Period.TotalIn != "0" {
		t.Fatalf("member scope %+v", scoped.Period)
	}
	if _, err := r.tagDetail(ctx, tokyo, period, []int{f.nonMemberUser.ID}); err == nil {
		t.Fatal("foreign member scope")
	}

	// Household isolation for insights.
	otherCtx := memberCallCtx(c, f.adminUser.ID, f.otherHousehold.ID)
	foreign := c.Tag.Create().SetHouseholdID(f.otherHousehold.ID).SetName("tokyo-trip").SetNameKey("tokyo-trip").SaveX(otherCtx)
	if _, err := r.tagDetail(ctx, foreign, period, nil); err == nil {
		t.Fatal("cross-household tag insights")
	}
	otherCtx = context.WithValue(otherCtx, contextkeys.DisplayCurrencyKey(), &contextkeys.DisplayCurrency{HouseholdCurrencyID: f.otherCurrency.ID, Code: f.otherCurrency.Code})
	otherOverview, err := r.tagOverview(otherCtx, f.otherHousehold.ID, period, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(otherOverview.Tags) != 1 || otherOverview.Tags[0].Tag.ID != foreign.ID || otherOverview.Total.Total != "0" {
		t.Fatalf("foreign overview %+v", otherOverview)
	}

	if _, err := c.HouseholdRate.Delete().Exec(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.tagDetail(ctx, tokyo, period, nil); err == nil || !strings.Contains(err.Error(), "exchange rate unavailable") {
		t.Fatalf("missing FX: %v", err)
	}
}
