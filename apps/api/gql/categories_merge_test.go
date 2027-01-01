package gql

import (
	"testing"
	"time"

	"corgimoney.com/ent"
	"corgimoney.com/ent/transaction"
	"corgimoney.com/ent/transactioncategory"
)

func TestMergeTransactionCategory(t *testing.T) {
	f := setupMemberFixture(t)
	ctx := memberCallCtx(f.client, f.adminUser.ID, f.household.ID)
	c := f.client
	mr := &mutationResolver{newMemberTestResolver(c)}

	makeCategory := func(name string, typ transactioncategory.Type, immutable bool) *ent.TransactionCategory {
		return c.TransactionCategory.Create().
			SetHouseholdID(f.household.ID).
			SetType(typ).
			SetName(name).
			SetIcon("").
			SetIsImmutable(immutable).
			SaveX(ctx)
	}
	addTransaction := func(categoryID int) *ent.Transaction {
		return c.Transaction.Create().
			SetHouseholdID(f.household.ID).
			SetUserID(f.adminUser.ID).
			SetCategoryID(categoryID).
			SetDatetime(time.Now()).
			SaveX(ctx)
	}

	source := makeCategory("Coffee", transactioncategory.TypeExpense, false)
	target := makeCategory("Restaurant", transactioncategory.TypeExpense, false)
	income := makeCategory("Salary", transactioncategory.TypeIncome, false)
	system := makeCategory("Buy", transactioncategory.TypeInvestment, true)
	otherExpense := makeCategory("Groceries", transactioncategory.TypeExpense, false)

	first := addTransaction(source.ID)
	second := addTransaction(source.ID)
	untouched := addTransaction(otherExpense.ID)

	// Same category on both sides is rejected.
	if _, err := mr.MergeTransactionCategory(ctx, source.ID, source.ID); err == nil {
		t.Fatal("merging a category into itself should fail")
	}
	// Cross-type merge is rejected and moves nothing.
	if _, err := mr.MergeTransactionCategory(ctx, source.ID, income.ID); err == nil {
		t.Fatal("cross-type merge should fail")
	}
	// An immutable system category cannot be merged away.
	if _, err := mr.MergeTransactionCategory(ctx, system.ID, target.ID); err == nil {
		t.Fatal("merging away an immutable category should fail")
	}
	// Categories from another household are not reachable.
	otherCtx := memberCallCtx(c, f.adminUser.ID, f.otherHousehold.ID)
	if _, err := mr.MergeTransactionCategory(otherCtx, source.ID, target.ID); err == nil {
		t.Fatal("cross-household merge should fail")
	}
	if got := c.Transaction.Query().Where(transaction.CategoryIDEQ(source.ID)).CountX(ctx); got != 2 {
		t.Fatalf("rejected merges moved transactions: source has %d, want 2", got)
	}

	result, err := mr.MergeTransactionCategory(ctx, source.ID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.DeletedTransactionCategoryID != source.ID {
		t.Fatalf("deleted id = %d, want %d", result.DeletedTransactionCategoryID, source.ID)
	}
	if result.TargetCategory.ID != target.ID {
		t.Fatalf("target id = %d, want %d", result.TargetCategory.ID, target.ID)
	}
	if result.ReassignedCount != 2 {
		t.Fatalf("reassigned = %d, want 2", result.ReassignedCount)
	}
	for _, txn := range []*ent.Transaction{first, second} {
		if got := c.Transaction.GetX(ctx, txn.ID).CategoryID; got != target.ID {
			t.Fatalf("transaction %d category = %d, want %d", txn.ID, got, target.ID)
		}
	}
	if got := c.Transaction.GetX(ctx, untouched.ID).CategoryID; got != otherExpense.ID {
		t.Fatalf("unrelated transaction moved to category %d", got)
	}
	if _, err := c.TransactionCategory.Get(ctx, source.ID); !ent.IsNotFound(err) {
		t.Fatalf("source category should be deleted, got %v", err)
	}

	// Merging into an immutable target is allowed.
	customInvestment := makeCategory("Crypto buys", transactioncategory.TypeInvestment, false)
	moved := addTransaction(customInvestment.ID)
	result, err = mr.MergeTransactionCategory(ctx, customInvestment.ID, system.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.ReassignedCount != 1 || c.Transaction.GetX(ctx, moved.ID).CategoryID != system.ID {
		t.Fatal("merge into immutable target did not reassign")
	}

	// Lifetime count follows the transactions.
	count, err := (&transactionCategoryResolver{newMemberTestResolver(c)}).TransactionCount(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("target transactionCount = %d, want 2", count)
	}
}
