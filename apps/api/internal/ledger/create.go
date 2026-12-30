package ledger

import (
	"context"
	"fmt"
	"strings"
	"time"

	"corgimoney.com/ent"
	"corgimoney.com/ent/transaction"
	"github.com/shopspring/decimal"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// TransactionInput is the shared header of every transaction create.
// Amounts live on entries/lots; sign conventions are per create type
// and enforced exactly as the GraphQL API always has.
type TransactionInput struct {
	Description        *string
	Datetime           time.Time
	ExcludeFromReports *bool
	Pending            *bool
	// OwnerUserID is whose transaction this is: a household member or
	// the synthetic joint user. Validated against the household.
	OwnerUserID int
	CategoryID  int
}

// EntryInput is one cash movement against an account, signed, in the
// account's currency.
type EntryInput struct {
	Amount    decimal.Decimal
	AccountID int
}

// LotInput is one investment share movement, signed.
type LotInput struct {
	Amount       decimal.Decimal
	Price        decimal.Decimal
	InvestmentID int
}

// CreateInput is embedded in every create input: the transaction
// header, tags to get-or-create by name, and the optional idempotency
// key.
type CreateInput struct {
	Transaction TransactionInput
	TagNames    []string
	// ClientMutationID makes creation idempotent within the household:
	// a retry with the same key returns the originally created
	// transaction (Replayed=true) instead of creating a duplicate,
	// even if the payload differs. Nil/empty means no idempotency.
	ClientMutationID *string
}

type CreateExpenseInput struct {
	CreateInput
	MerchantID   *int
	MerchantName *string
	Entry        EntryInput
	Fees         []EntryInput
}

type CreateIncomeInput struct {
	CreateInput
	Entry EntryInput
	Fees  []EntryInput
}

type CreateTransferInput struct {
	CreateInput
	// Entries should contain two entries: from (negative) and to
	// (positive). More are accepted, as before.
	Entries []EntryInput
	Fees    []EntryInput
}

type BuyInvestmentInput struct {
	CreateInput
	Entry EntryInput
	Lot   LotInput
	Fees  []EntryInput
}

type SellInvestmentInput struct {
	CreateInput
	Entry EntryInput
	Lot   LotInput
	Fees  []EntryInput
}

type MoveInvestmentInput struct {
	CreateInput
	// Lots must be exactly two: one negative (from), one positive (to).
	Lots []LotInput
	Fees []EntryInput
}

// CreateResult is the outcome of a transaction create. Replayed is
// true when ClientMutationID matched an earlier create and that
// original transaction is returned unchanged.
type CreateResult struct {
	Transaction *ent.Transaction
	Replayed    bool
}

// normalizeClientMutationID trims the key; empty means absent.
func normalizeClientMutationID(id *string) (*string, error) {
	if id == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*id)
	if trimmed == "" {
		return nil, nil
	}
	if len(trimmed) > 128 {
		return nil, fmt.Errorf("clientMutationID must be at most 128 characters")
	}
	return &trimmed, nil
}

// create runs one transaction creation with scope checks, transaction
// management, and idempotency.
//
// Idempotency semantics: when a client mutation ID is present, the
// household row is locked (Postgres FOR UPDATE) before checking for an
// existing transaction, which serializes concurrent retries in the same
// household so the check-then-insert cannot race and a unique
// violation never poisons the caller's transaction. As a backstop
// (SQLite, or a writer that bypassed the lock), a constraint error
// triggers a re-lookup and returns the original if one now exists; on
// Postgres a poisoned transaction makes that lookup fail and the
// original error surfaces, so a retry by the client is the recovery
// path there. Same ID with a different payload returns the original:
// the key, not the payload, defines the operation.
func (s *Service) create(
	ctx context.Context,
	p Principal,
	spanName string,
	in CreateInput,
	fn func(ctx context.Context, c *ent.Client, cmid *string) (*ent.Transaction, error),
) (*CreateResult, error) {
	if err := p.requireWrite(); err != nil {
		return nil, err
	}
	cmid, err := normalizeClientMutationID(in.ClientMutationID)
	if err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	ctx, span := s.tracer.Start(ctx, spanName, trace.WithAttributes(
		attribute.Int("householdID", p.HouseholdID),
		attribute.Int("userID", p.UserID),
	))
	defer span.End()

	var result *CreateResult
	err = s.inTx(ctx, func(ctx context.Context, c *ent.Client) error {
		if cmid != nil {
			if err := lockHousehold(ctx, c, p.HouseholdID); err != nil {
				return err
			}
			existing, err := findByClientMutationID(ctx, c, p.HouseholdID, *cmid)
			if err != nil {
				return err
			}
			if existing != nil {
				result = &CreateResult{Transaction: existing, Replayed: true}
				return nil
			}
		}
		txn, err := fn(ctx, c, cmid)
		if err != nil {
			if cmid != nil && ent.IsConstraintError(err) {
				if existing, lookupErr := findByClientMutationID(ctx, c, p.HouseholdID, *cmid); lookupErr == nil && existing != nil {
					result = &CreateResult{Transaction: existing, Replayed: true}
					return nil
				}
			}
			return err
		}
		result = &CreateResult{Transaction: txn}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func findByClientMutationID(ctx context.Context, c *ent.Client, householdID int, cmid string) (*ent.Transaction, error) {
	txn, err := c.Transaction.Query().
		Where(
			transaction.HouseholdIDEQ(householdID),
			transaction.ClientMutationIDEQ(cmid),
		).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return txn, err
}

// newTransaction inserts the transaction row with household, tags,
// idempotency key, and source stamp applied.
func newTransaction(ctx context.Context, c *ent.Client, p Principal, in CreateInput, cmid *string, merchantID *int, tagIDs []int) (*ent.Transaction, error) {
	b := c.Transaction.Create().
		AddTagIDs(tagIDs...).
		SetHouseholdID(p.HouseholdID).
		SetDatetime(in.Transaction.Datetime).
		SetUserID(in.Transaction.OwnerUserID).
		SetCategoryID(in.Transaction.CategoryID).
		SetNillableMerchantID(merchantID).
		SetNillableClientMutationID(cmid)
	if in.Transaction.Description != nil {
		b.SetDescription(*in.Transaction.Description)
	}
	if in.Transaction.ExcludeFromReports != nil {
		b.SetExcludeFromReports(*in.Transaction.ExcludeFromReports)
	}
	if in.Transaction.Pending != nil {
		b.SetPending(*in.Transaction.Pending)
	}
	if p.Source != "" {
		b.SetSource(p.Source)
	}
	txn, err := b.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}
	return txn, nil
}

func createEntry(ctx context.Context, c *ent.Client, householdID, txnID int, e EntryInput) error {
	return c.TransactionEntry.Create().
		SetHouseholdID(householdID).
		SetTransactionID(txnID).
		SetAccountID(e.AccountID).
		SetAmount(e.Amount).
		Exec(ctx)
}

// createFees inserts fee entries. checkHousehold preserves a historical
// asymmetry: income/transfer/investment paths re-checked the fee
// account's household explicitly, expense relied on privacy scoping
// alone. Both reject cross-household accounts; the error differs.
func createFees(ctx context.Context, c *ent.Client, householdID, txnID int, fees []EntryInput, checkHousehold bool) error {
	for _, fee := range fees {
		feeAccount, err := c.Account.Get(ctx, fee.AccountID)
		if err != nil {
			return fmt.Errorf("fee account not found: %w", err)
		}
		if checkHousehold && feeAccount.HouseholdID != householdID {
			return fmt.Errorf("fee account does not belong to household")
		}
		if feeAccount.Archived {
			return fmt.Errorf("cannot add transaction to archived account")
		}
		if err := createEntry(ctx, c, householdID, txnID, fee); err != nil {
			return fmt.Errorf("failed to create fee entry: %w", err)
		}
	}
	return nil
}

func reload(ctx context.Context, c *ent.Client, id int) (*ent.Transaction, error) {
	txn, err := c.Transaction.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to reload transaction: %w", err)
	}
	return txn, nil
}

func activeAccount(ctx context.Context, c *ent.Client, accountID int) (*ent.Account, error) {
	account, err := c.Account.Get(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	if account.Archived {
		return nil, fmt.Errorf("cannot add transaction to archived account")
	}
	return account, nil
}

// CreateExpense records money out of an account. Entry amount must not
// be positive.
func (s *Service) CreateExpense(ctx context.Context, p Principal, in CreateExpenseInput) (*CreateResult, error) {
	return s.create(ctx, p, "ledger.CreateExpense", in.CreateInput,
		func(ctx context.Context, c *ent.Client, cmid *string) (*ent.Transaction, error) {
			if err := ValidateMutationOwner(ctx, c, p, in.Transaction.OwnerUserID); err != nil {
				return nil, err
			}
			account, err := activeAccount(ctx, c, in.Entry.AccountID)
			if err != nil {
				return nil, err
			}
			tagIDs, err := s.ResolveTagNames(ctx, p, in.TagNames)
			if err != nil {
				return nil, err
			}
			merchantID, err := s.expenseMerchant(ctx, p, in.Transaction.CategoryID, in.MerchantID, in.MerchantName)
			if err != nil {
				return nil, err
			}
			txn, err := newTransaction(ctx, c, p, in.CreateInput, cmid, merchantID, tagIDs)
			if err != nil {
				return nil, err
			}
			if in.Entry.Amount.IsPositive() {
				return nil, fmt.Errorf("expense amount must be negative")
			}
			if err := createEntry(ctx, c, p.HouseholdID, txn.ID, EntryInput{Amount: in.Entry.Amount, AccountID: account.ID}); err != nil {
				return nil, fmt.Errorf("failed to create transaction entry: %w", err)
			}
			if err := createFees(ctx, c, p.HouseholdID, txn.ID, in.Fees, false); err != nil {
				return nil, err
			}
			return reload(ctx, c, txn.ID)
		})
}

// CreateIncome records money into an account. Entry amount must not be
// negative.
func (s *Service) CreateIncome(ctx context.Context, p Principal, in CreateIncomeInput) (*CreateResult, error) {
	return s.create(ctx, p, "ledger.CreateIncome", in.CreateInput,
		func(ctx context.Context, c *ent.Client, cmid *string) (*ent.Transaction, error) {
			if err := ValidateMutationOwner(ctx, c, p, in.Transaction.OwnerUserID); err != nil {
				return nil, err
			}
			account, err := activeAccount(ctx, c, in.Entry.AccountID)
			if err != nil {
				return nil, err
			}
			tagIDs, err := s.ResolveTagNames(ctx, p, in.TagNames)
			if err != nil {
				return nil, err
			}
			txn, err := newTransaction(ctx, c, p, in.CreateInput, cmid, nil, tagIDs)
			if err != nil {
				return nil, err
			}
			if in.Entry.Amount.IsNegative() {
				return nil, fmt.Errorf("income amount must be positive")
			}
			if err := createEntry(ctx, c, p.HouseholdID, txn.ID, EntryInput{Amount: in.Entry.Amount, AccountID: account.ID}); err != nil {
				return nil, fmt.Errorf("failed to create transaction entry: %w", err)
			}
			if err := createFees(ctx, c, p.HouseholdID, txn.ID, in.Fees, true); err != nil {
				return nil, err
			}
			return reload(ctx, c, txn.ID)
		})
}

// CreateTransfer records money moving between accounts (at least two
// entries, no account repeated).
func (s *Service) CreateTransfer(ctx context.Context, p Principal, in CreateTransferInput) (*CreateResult, error) {
	return s.create(ctx, p, "ledger.CreateTransfer", in.CreateInput,
		func(ctx context.Context, c *ent.Client, cmid *string) (*ent.Transaction, error) {
			if err := ValidateMutationOwner(ctx, c, p, in.Transaction.OwnerUserID); err != nil {
				return nil, err
			}
			if len(in.Entries) < 2 {
				return nil, fmt.Errorf("transfer requires at least 2 transaction entries")
			}
			accountIDs := make(map[int]bool)
			for _, entry := range in.Entries {
				if accountIDs[entry.AccountID] {
					return nil, fmt.Errorf("cannot transfer to the same account")
				}
				accountIDs[entry.AccountID] = true
				if _, err := c.Account.Get(ctx, entry.AccountID); err != nil {
					return nil, fmt.Errorf("account not found: %w", err)
				}
			}
			for _, entry := range in.Entries {
				if _, err := activeAccount(ctx, c, entry.AccountID); err != nil {
					return nil, err
				}
			}
			tagIDs, err := s.ResolveTagNames(ctx, p, in.TagNames)
			if err != nil {
				return nil, err
			}
			txn, err := newTransaction(ctx, c, p, in.CreateInput, cmid, nil, tagIDs)
			if err != nil {
				return nil, err
			}
			for _, entry := range in.Entries {
				account, err := c.Account.Get(ctx, entry.AccountID)
				if err != nil {
					return nil, fmt.Errorf("account not found: %w", err)
				}
				if err := createEntry(ctx, c, p.HouseholdID, txn.ID, EntryInput{Amount: entry.Amount, AccountID: account.ID}); err != nil {
					return nil, fmt.Errorf("failed to create transaction entry: %w", err)
				}
			}
			if err := createFees(ctx, c, p.HouseholdID, txn.ID, in.Fees, true); err != nil {
				return nil, err
			}
			return reload(ctx, c, txn.ID)
		})
}

// activeInvestment loads an investment and checks it belongs to the
// account and is not archived.
func activeInvestment(ctx context.Context, c *ent.Client, investmentID, accountID int) (*ent.Investment, error) {
	investment, err := c.Investment.Get(ctx, investmentID)
	if err != nil {
		return nil, fmt.Errorf("investment not found: %w", err)
	}
	if investment.Archived {
		return nil, fmt.Errorf("restore the investment before adding a trade")
	}
	if investment.AccountID != accountID {
		return nil, fmt.Errorf("investment does not belong to account")
	}
	return investment, nil
}

func createLot(ctx context.Context, c *ent.Client, householdID, txnID int, lot LotInput) error {
	return c.InvestmentLot.Create().
		SetHouseholdID(householdID).
		SetTransactionID(txnID).
		SetInvestmentID(lot.InvestmentID).
		SetAmount(lot.Amount).
		SetPrice(lot.Price).
		Exec(ctx)
}

// BuyInvestment records cash out of an account into shares. Entry
// amount must not be positive; lot amount must be positive.
func (s *Service) BuyInvestment(ctx context.Context, p Principal, in BuyInvestmentInput) (*CreateResult, error) {
	return s.create(ctx, p, "ledger.BuyInvestment", in.CreateInput,
		func(ctx context.Context, c *ent.Client, cmid *string) (*ent.Transaction, error) {
			if err := ValidateMutationOwner(ctx, c, p, in.Transaction.OwnerUserID); err != nil {
				return nil, err
			}
			account, err := activeAccount(ctx, c, in.Entry.AccountID)
			if err != nil {
				return nil, err
			}
			investment, err := activeInvestment(ctx, c, in.Lot.InvestmentID, account.ID)
			if err != nil {
				return nil, err
			}
			tagIDs, err := s.ResolveTagNames(ctx, p, in.TagNames)
			if err != nil {
				return nil, err
			}
			txn, err := newTransaction(ctx, c, p, in.CreateInput, cmid, nil, tagIDs)
			if err != nil {
				return nil, err
			}
			if in.Entry.Amount.IsPositive() {
				return nil, fmt.Errorf("buy amount must be negative (cash going out)")
			}
			if err := createEntry(ctx, c, p.HouseholdID, txn.ID, EntryInput{Amount: in.Entry.Amount, AccountID: account.ID}); err != nil {
				return nil, fmt.Errorf("failed to create transaction entry: %w", err)
			}
			if in.Lot.Amount.IsNegative() || in.Lot.Amount.IsZero() {
				return nil, fmt.Errorf("investment lot amount must be positive")
			}
			if err := createLot(ctx, c, p.HouseholdID, txn.ID, LotInput{Amount: in.Lot.Amount, Price: in.Lot.Price, InvestmentID: investment.ID}); err != nil {
				return nil, fmt.Errorf("failed to create investment lot: %w", err)
			}
			if err := createFees(ctx, c, p.HouseholdID, txn.ID, in.Fees, true); err != nil {
				return nil, err
			}
			return reload(ctx, c, txn.ID)
		})
}

// SellInvestment records shares out of an investment into cash. Entry
// amount must not be negative; lot amount must be negative.
func (s *Service) SellInvestment(ctx context.Context, p Principal, in SellInvestmentInput) (*CreateResult, error) {
	return s.create(ctx, p, "ledger.SellInvestment", in.CreateInput,
		func(ctx context.Context, c *ent.Client, cmid *string) (*ent.Transaction, error) {
			if err := ValidateMutationOwner(ctx, c, p, in.Transaction.OwnerUserID); err != nil {
				return nil, err
			}
			account, err := activeAccount(ctx, c, in.Entry.AccountID)
			if err != nil {
				return nil, err
			}
			investment, err := activeInvestment(ctx, c, in.Lot.InvestmentID, account.ID)
			if err != nil {
				return nil, err
			}
			tagIDs, err := s.ResolveTagNames(ctx, p, in.TagNames)
			if err != nil {
				return nil, err
			}
			txn, err := newTransaction(ctx, c, p, in.CreateInput, cmid, nil, tagIDs)
			if err != nil {
				return nil, err
			}
			if in.Entry.Amount.IsNegative() {
				return nil, fmt.Errorf("sell amount must be positive (cash coming in)")
			}
			if err := createEntry(ctx, c, p.HouseholdID, txn.ID, EntryInput{Amount: in.Entry.Amount, AccountID: account.ID}); err != nil {
				return nil, fmt.Errorf("failed to create transaction entry: %w", err)
			}
			if in.Lot.Amount.IsPositive() || in.Lot.Amount.IsZero() {
				return nil, fmt.Errorf("investment lot amount must be negative (shares going out)")
			}
			if err := createLot(ctx, c, p.HouseholdID, txn.ID, LotInput{Amount: in.Lot.Amount, Price: in.Lot.Price, InvestmentID: investment.ID}); err != nil {
				return nil, fmt.Errorf("failed to create investment lot: %w", err)
			}
			if err := createFees(ctx, c, p.HouseholdID, txn.ID, in.Fees, true); err != nil {
				return nil, err
			}
			return reload(ctx, c, txn.ID)
		})
}

// MoveInvestment records shares moving between two investment accounts
// (same symbol, matching quantities, no price).
func (s *Service) MoveInvestment(ctx context.Context, p Principal, in MoveInvestmentInput) (*CreateResult, error) {
	return s.create(ctx, p, "ledger.MoveInvestment", in.CreateInput,
		func(ctx context.Context, c *ent.Client, cmid *string) (*ent.Transaction, error) {
			if err := ValidateMutationOwner(ctx, c, p, in.Transaction.OwnerUserID); err != nil {
				return nil, err
			}
			if len(in.Lots) != 2 {
				return nil, fmt.Errorf("move investment requires exactly 2 investment lots")
			}
			var fromLot, toLot *LotInput
			for i := range in.Lots {
				lot := &in.Lots[i]
				if lot.Amount.IsZero() {
					return nil, fmt.Errorf("investment lot amount cannot be zero")
				}
				if lot.Amount.IsNegative() {
					fromLot = lot
				} else {
					toLot = lot
				}
			}
			if fromLot == nil || toLot == nil || fromLot.InvestmentID == 0 || toLot.InvestmentID == 0 {
				return nil, fmt.Errorf("invalid investment lots: must have one negative (from) and one positive (to)")
			}
			if !fromLot.Amount.Abs().Equal(toLot.Amount) {
				return nil, fmt.Errorf("from and to amounts must match")
			}
			fromInvestment, err := c.Investment.Get(ctx, fromLot.InvestmentID)
			if err != nil {
				return nil, fmt.Errorf("from investment not found: %w", err)
			}
			toInvestment, err := c.Investment.Get(ctx, toLot.InvestmentID)
			if err != nil {
				return nil, fmt.Errorf("to investment not found: %w", err)
			}
			if fromInvestment.Archived || toInvestment.Archived {
				return nil, fmt.Errorf("restore the investments before transferring shares")
			}
			fromAccount, err := fromInvestment.QueryAccount().Only(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to get from account: %w", err)
			}
			if fromAccount.HouseholdID != p.HouseholdID {
				return nil, fmt.Errorf("from investment does not belong to household")
			}
			if fromAccount.Archived {
				return nil, fmt.Errorf("cannot add transaction to archived account")
			}
			toAccount, err := toInvestment.QueryAccount().Only(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to get to account: %w", err)
			}
			if toAccount.HouseholdID != p.HouseholdID {
				return nil, fmt.Errorf("to investment does not belong to household")
			}
			if toAccount.Archived {
				return nil, fmt.Errorf("cannot add transaction to archived account")
			}
			if fromInvestment.AccountID == toInvestment.AccountID {
				return nil, fmt.Errorf("choose two different accounts for a share transfer")
			}
			if fromInvestment.Symbol != toInvestment.Symbol {
				return nil, fmt.Errorf("investments must have the same symbol")
			}
			// Share transfers carry quantities, not a purchase or sale price.
			fromLot.Price = decimal.Zero
			toLot.Price = decimal.Zero
			if fromInvestment.Amount.IsZero() || fromInvestment.Amount.IsNegative() {
				return nil, fmt.Errorf("insufficient shares in from investment")
			}
			if fromInvestment.Amount.LessThan(toLot.Amount) {
				return nil, fmt.Errorf("insufficient shares: have %s, trying to move %s", fromInvestment.Amount.String(), toLot.Amount.String())
			}
			tagIDs, err := s.ResolveTagNames(ctx, p, in.TagNames)
			if err != nil {
				return nil, err
			}
			txn, err := newTransaction(ctx, c, p, in.CreateInput, cmid, nil, tagIDs)
			if err != nil {
				return nil, err
			}
			if err := createLot(ctx, c, p.HouseholdID, txn.ID, *fromLot); err != nil {
				return nil, fmt.Errorf("failed to create from investment lot: %w", err)
			}
			if err := createLot(ctx, c, p.HouseholdID, txn.ID, *toLot); err != nil {
				return nil, fmt.Errorf("failed to create to investment lot: %w", err)
			}
			if err := createFees(ctx, c, p.HouseholdID, txn.ID, in.Fees, true); err != nil {
				return nil, err
			}
			return reload(ctx, c, txn.ID)
		})
}
