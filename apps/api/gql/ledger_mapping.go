package gql

import (
	"corgimoney.com/ent"
	"corgimoney.com/internal/gqlutil"
	"corgimoney.com/internal/ledger"
)

// Mapping helpers between GraphQL input types and ledger inputs. Kept
// out of mutation.resolvers.go because gqlgen moves unknown code in
// resolver files to a commented block on regeneration.

func ledgerTransactionInput(in *ent.CreateTransactionInput) ledger.TransactionInput {
	return ledger.TransactionInput{
		Description:        in.Description,
		Datetime:           in.Datetime,
		ExcludeFromReports: in.ExcludeFromReports,
		Pending:            in.Pending,
		OwnerUserID:        in.UserID,
		CategoryID:         in.CategoryID,
	}
}

func ledgerEntryInput(in *ent.CreateTransactionEntryInput) ledger.EntryInput {
	return ledger.EntryInput{Amount: in.Amount, AccountID: in.AccountID}
}

func ledgerEntryInputs(in []*ent.CreateTransactionEntryInput) []ledger.EntryInput {
	out := make([]ledger.EntryInput, 0, len(in))
	for _, e := range in {
		out = append(out, ledgerEntryInput(e))
	}
	return out
}

func ledgerLotInput(in *ent.CreateInvestmentLotInput) ledger.LotInput {
	return ledger.LotInput{Amount: in.Amount, Price: in.Price, InvestmentID: in.InvestmentID}
}

func transactionEdge(result *ledger.CreateResult, err error) (*ent.TransactionEdge, error) {
	if err != nil {
		return nil, err
	}
	return &ent.TransactionEdge{
		Node:   result.Transaction,
		Cursor: gqlutil.EncodeCursor(result.Transaction.ID),
	}, nil
}
