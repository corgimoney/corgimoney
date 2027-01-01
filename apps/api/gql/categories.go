package gql

import (
	"context"
	"fmt"

	"corgimoney.com/ent"
	"corgimoney.com/ent/transaction"
	"corgimoney.com/gql/model"
)

// mergeTransactionCategory moves every transaction from the source category
// to the target category and deletes the source, mirroring mergeMerchant.
// Only transactions reference a category, so reassignment is a single bulk
// update; amounts, entries, and balances are untouched.
func (r *mutationResolver) mergeTransactionCategory(ctx context.Context, sourceID, targetID int) (*model.MergeTransactionCategoryPayload, error) {
	if sourceID == targetID {
		return nil, fmt.Errorf("choose a different destination category")
	}
	c := ent.FromContext(ctx)
	if err := lockReviewState(ctx, c); err != nil {
		return nil, err
	}
	source, err := c.TransactionCategory.Get(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	target, err := c.TransactionCategory.Get(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if source.IsImmutable {
		return nil, fmt.Errorf("%s is a system category and cannot be merged away", source.Name)
	}
	if source.Type != target.Type {
		return nil, fmt.Errorf("categories can only merge with another %s category", source.Type)
	}
	count, err := c.Transaction.Update().Where(transaction.CategoryIDEQ(sourceID)).SetCategoryID(targetID).Save(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.TransactionCategory.DeleteOneID(sourceID).Exec(ctx); err != nil {
		return nil, err
	}
	return &model.MergeTransactionCategoryPayload{DeletedTransactionCategoryID: sourceID, TargetCategory: target, ReassignedCount: count}, nil
}
