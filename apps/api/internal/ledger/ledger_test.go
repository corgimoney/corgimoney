package ledger_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"corgimoney.com/internal/ledger"
	"corgimoney.com/internal/testsupport"
	"github.com/shopspring/decimal"
)

func expenseInput(f *testsupport.Fixture, amount string, cmid *string) ledger.CreateExpenseInput {
	return ledger.CreateExpenseInput{
		CreateInput: ledger.CreateInput{
			Transaction: ledger.TransactionInput{
				Datetime:    time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
				OwnerUserID: f.User.ID,
				CategoryID:  f.FoodCategory.ID,
			},
			ClientMutationID: cmid,
		},
		Entry: ledger.EntryInput{
			Amount:    decimal.RequireFromString(amount).Neg(),
			AccountID: f.Chequing.ID,
		},
	}
}

func TestCreateExpenseIdempotency(t *testing.T) {
	f := testsupport.New(t)
	svc := ledger.New(f.Client, nil)
	p := f.Principal(ledger.ScopeWrite)
	ctx := context.Background()
	key := "coffee-1"

	first, err := svc.CreateExpense(ctx, p, expenseInput(f, "12.50", &key))
	if err != nil {
		t.Fatal(err)
	}
	if first.Replayed {
		t.Fatal("first create reported as replay")
	}
	if first.Transaction.Source == nil || *first.Transaction.Source != "test" {
		t.Fatalf("source not stamped from principal: %v", first.Transaction.Source)
	}
	if first.Transaction.ClientMutationID == nil || *first.Transaction.ClientMutationID != key {
		t.Fatalf("client mutation ID not stored: %v", first.Transaction.ClientMutationID)
	}

	// Same key, different payload: the original comes back unchanged.
	second, err := svc.CreateExpense(ctx, p, expenseInput(f, "99.99", &key))
	if err != nil {
		t.Fatal(err)
	}
	if !second.Replayed || second.Transaction.ID != first.Transaction.ID {
		t.Fatalf("retry = %+v, want replay of %d", second, first.Transaction.ID)
	}
	count, err := f.Client.Transaction.Query().Count(f.HouseholdCtx())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("transaction count = %d, want 1", count)
	}
	entries, err := f.Client.TransactionEntry.Query().Count(f.HouseholdCtx())
	if err != nil {
		t.Fatal(err)
	}
	if entries != 1 {
		t.Fatalf("entry count = %d, want 1 (replay must not add entries)", entries)
	}

	// No key: duplicates are the caller's problem, as before.
	for range 2 {
		if _, err := svc.CreateExpense(ctx, p, expenseInput(f, "12.50", nil)); err != nil {
			t.Fatal(err)
		}
	}
	count, _ = f.Client.Transaction.Query().Count(f.HouseholdCtx())
	if count != 3 {
		t.Fatalf("transaction count = %d, want 3", count)
	}
}

func TestReadOnlyPrincipalCannotWrite(t *testing.T) {
	f := testsupport.New(t)
	svc := ledger.New(f.Client, nil)
	p := f.Principal(ledger.ScopeRead)
	if _, err := svc.CreateExpense(context.Background(), p, expenseInput(f, "1", nil)); err != ledger.ErrReadOnly {
		t.Fatalf("err = %v, want ErrReadOnly", err)
	}
	if _, err := svc.CreateTag(context.Background(), p, "trip"); err != ledger.ErrReadOnly {
		t.Fatalf("err = %v, want ErrReadOnly", err)
	}
	// Write implies read.
	if _, err := svc.ListAccounts(context.Background(), f.Principal(ledger.ScopeWrite)); err != nil {
		t.Fatalf("write-only principal cannot read: %v", err)
	}
}

func TestResolveAccount(t *testing.T) {
	f := testsupport.New(t)
	svc := ledger.New(f.Client, nil)
	p := f.Principal(ledger.ScopeRead)
	ctx := context.Background()

	account, err := svc.ResolveAccount(ctx, p, "chequing")
	if err != nil || account.ID != f.Chequing.ID {
		t.Fatalf("exact folded match = %v, %v", account, err)
	}
	account, err = svc.ResolveAccount(ctx, p, "sav")
	if err != nil || account.ID != f.Savings.ID {
		t.Fatalf("substring match = %v, %v", account, err)
	}
	_, err = svc.ResolveAccount(ctx, p, "nope")
	if err == nil || !strings.Contains(err.Error(), "Chequing") {
		t.Fatalf("miss error should list candidates, got %v", err)
	}
	// "i" is a substring of both Chequing and Savings.
	_, err = svc.ResolveAccount(ctx, p, "i")
	var resolveErr *ledger.ResolveError
	if err == nil || !strings.Contains(err.Error(), "multiple") {
		t.Fatalf("ambiguous error = %v", err)
	}
	_ = resolveErr
}

func TestSearchBalancesAndTagSummary(t *testing.T) {
	f := testsupport.New(t)
	svc := ledger.New(f.Client, nil)
	p := f.Principal(ledger.ScopeRead, ledger.ScopeWrite)
	ctx := context.Background()

	merchant := "Tim Hortons"
	in := expenseInput(f, "12.50", nil)
	in.MerchantName = &merchant
	in.TagNames = []string{"work"}
	if _, err := svc.CreateExpense(ctx, p, in); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateIncome(ctx, p, ledger.CreateIncomeInput{
		CreateInput: ledger.CreateInput{Transaction: ledger.TransactionInput{
			Datetime:    time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
			OwnerUserID: f.User.ID,
			CategoryID:  f.SalaryCategory.ID,
		}},
		Entry: ledger.EntryInput{Amount: decimal.NewFromInt(3000), AccountID: f.Chequing.ID},
	}); err != nil {
		t.Fatal(err)
	}

	found, err := svc.SearchTransactions(ctx, p, ledger.SearchInput{Query: "tim"})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].Merchant != "Tim Hortons" || len(found[0].Entries) != 1 ||
		!found[0].Entries[0].Amount.Equal(decimal.RequireFromString("-12.5")) ||
		found[0].Entries[0].Currency != "CAD" {
		t.Fatalf("search by merchant = %+v", found)
	}
	found, err = svc.SearchTransactions(ctx, p, ledger.SearchInput{TagName: "work"})
	if err != nil || len(found) != 1 {
		t.Fatalf("search by tag = %+v, %v", found, err)
	}

	balances, err := svc.Balances(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(balances) != 1 || balances[0].Currency != "CAD" ||
		!balances[0].Balance.Equal(decimal.NewFromInt(1500)) || len(balances[0].Accounts) != 2 {
		t.Fatalf("balances = %+v", balances)
	}

	rows, err := svc.TagSummary(ctx, p, "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Tag != "work" || rows[0].Currency != "CAD" ||
		!rows[0].TotalOut.Equal(decimal.RequireFromString("12.5")) ||
		rows[0].TransactionCount != 1 {
		t.Fatalf("tag summary = %+v", rows)
	}
}
