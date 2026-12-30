// Package testsupport seeds a small household for ledger, GraphQL PAT,
// and MCP tests: two member users, CAD accounts, and one category per
// type. Test-only; nothing in production imports it.
package testsupport

import (
	"context"
	"testing"
	"time"

	"corgimoney.com/ent"
	"corgimoney.com/ent/account"
	"corgimoney.com/ent/enttest"
	"corgimoney.com/ent/transactioncategory"
	"corgimoney.com/ent/userhousehold"
	"corgimoney.com/internal/apitoken"
	"corgimoney.com/internal/contextkeys"
	"corgimoney.com/internal/ledger"
	"github.com/shopspring/decimal"

	_ "github.com/mattn/go-sqlite3"
)

type Fixture struct {
	Client *ent.Client

	User      *ent.User
	OtherUser *ent.User

	Household      *ent.Household
	OtherHousehold *ent.Household
	Currency       *ent.HouseholdCurrency

	Chequing *ent.Account
	Savings  *ent.Account

	FoodCategory     *ent.TransactionCategory
	SalaryCategory   *ent.TransactionCategory
	TransferCategory *ent.TransactionCategory
}

// New opens an in-memory SQLite Ent client and seeds the fixture.
func New(t *testing.T) *Fixture {
	t.Helper()
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	t.Cleanup(func() { _ = client.Close() })

	bypass := contextkeys.NewPrivacyBypassContext(context.Background())
	user := client.User.Create().SetEmail("joey@test.dev").SetName("Joey").SaveX(bypass)
	other := client.User.Create().SetEmail("tong@test.dev").SetName("Tong").SaveX(bypass)

	household := client.Household.Create().SetName("Home").SetLocale("en-CA").SaveX(bypass)
	otherHousehold := client.Household.Create().SetName("Elsewhere").SetLocale("en-CA").SaveX(bypass)
	hctx := context.WithValue(bypass, contextkeys.HouseholdIDKey(), household.ID)
	currency := client.HouseholdCurrency.Create().
		SetHouseholdID(household.ID).SetCode("CAD").SetImportant(true).SaveX(hctx)
	for _, u := range []*ent.User{user, other} {
		client.UserHousehold.Create().
			SetUserID(u.ID).SetHouseholdID(household.ID).
			SetRole(userhousehold.RoleAdmin).SetHouseholdCurrencyID(currency.ID).
			SaveX(bypass)
	}

	chequing := client.Account.Create().
		SetName("Chequing").SetType(account.TypeLiquidity).
		SetUserID(user.ID).SetHouseholdID(household.ID).
		SetHouseholdCurrencyID(currency.ID).
		SetBalance(decimal.NewFromInt(1000)).SetValue(decimal.NewFromInt(1000)).
		SaveX(hctx)
	savings := client.Account.Create().
		SetName("Savings").SetType(account.TypeLiquidity).
		SetUserID(other.ID).SetHouseholdID(household.ID).
		SetHouseholdCurrencyID(currency.ID).
		SetBalance(decimal.NewFromInt(500)).SetValue(decimal.NewFromInt(500)).
		SaveX(hctx)

	category := func(name string, typ transactioncategory.Type) *ent.TransactionCategory {
		return client.TransactionCategory.Create().
			SetName(name).SetType(typ).SetIcon("tag").
			SetHouseholdID(household.ID).SaveX(hctx)
	}

	return &Fixture{
		Client:           client,
		User:             user,
		OtherUser:        other,
		Household:        household,
		OtherHousehold:   otherHousehold,
		Currency:         currency,
		Chequing:         chequing,
		Savings:          savings,
		FoodCategory:     category("Food", transactioncategory.TypeExpense),
		SalaryCategory:   category("Salary", transactioncategory.TypeIncome),
		TransferCategory: category("Transfer", transactioncategory.TypeTransfer),
	}
}

// HouseholdCtx is a privacy-scoped context for direct Ent access in
// assertions.
func (f *Fixture) HouseholdCtx() context.Context {
	ctx := context.WithValue(context.Background(), contextkeys.UserIDKey(), f.User.ID)
	return context.WithValue(ctx, contextkeys.HouseholdIDKey(), f.Household.ID)
}

// Principal builds a principal for the fixture user/household with the
// given scopes. TokenID 1 marks it as a PAT principal named "test".
func (f *Fixture) Principal(scopes ...ledger.Scope) ledger.Principal {
	return ledger.Principal{
		UserID:      f.User.ID,
		HouseholdID: f.Household.ID,
		Scopes:      scopes,
		Source:      "test",
		TokenID:     1,
	}
}

// MintToken inserts an API token row directly and returns its
// plaintext, bypassing the GraphQL minting path.
func (f *Fixture) MintToken(t *testing.T, name string, canRead, canWrite bool, expiresAt *time.Time) (string, *ent.ApiToken) {
	t.Helper()
	plaintext, hash, err := apitoken.Generate()
	if err != nil {
		t.Fatal(err)
	}
	token := f.Client.ApiToken.Create().
		SetName(name).
		SetTokenHash(hash).
		SetCanRead(canRead).
		SetCanWrite(canWrite).
		SetNillableExpiresAt(expiresAt).
		SetUserID(f.User.ID).
		SetHouseholdID(f.Household.ID).
		SaveX(contextkeys.NewPrivacyBypassContext(context.Background()))
	return plaintext, token
}
