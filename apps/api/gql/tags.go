package gql

import (
	"context"
	"fmt"
	"sort"

	"corgimoney.com/ent"
	"corgimoney.com/gql/model"
	"corgimoney.com/internal/contextkeys"
	"corgimoney.com/internal/ledger"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/shopspring/decimal"
)

// Tag name normalization and get-or-create live in internal/ledger;
// these wrappers keep the resolver call sites unchanged.
func tagNameKey(name string) (string, string, error) {
	return ledger.TagNameKey(name)
}

func (r *mutationResolver) createTag(ctx context.Context, name string) (*ent.Tag, error) {
	return r.ledgerService().CreateTag(ctx, r.principalFromCtx(ctx), name)
}

func (r *mutationResolver) updateTag(ctx context.Context, id int, name *string) (*ent.Tag, error) {
	return r.ledgerService().UpdateTag(ctx, r.principalFromCtx(ctx), id, name)
}

func (r *mutationResolver) resolveTagNames(ctx context.Context, names []string) ([]int, error) {
	return r.ledgerService().ResolveTagNames(ctx, r.principalFromCtx(ctx), names)
}

// Group in SQL, mirroring merchantGroups. Unlike merchants (expense-only),
// tags span every transaction type, so entries are left-joined (a share
// transfer has lots but no cash entries and must still count) and money is
// split by category type: expense outflows are totalOut (the headline total
// spent), income inflows are totalIn, and transfer/investment/setup
// transactions count without contributing to either. Each transaction has
// one category/month, making grouped distinct counts additive within a tag;
// a multi-tag transaction appears once per tag in by-tag grouping, which is
// exactly the per-tag double-count the overview documents.
type tagSpendGroup struct {
	TagID      *int            `sql:"tag_id"`
	CategoryID int             `sql:"category_id"`
	Month      string          `sql:"month"`
	TotalIn    decimal.Decimal `sql:"total_in"`
	TotalOut   decimal.Decimal `sql:"total_out"`
	Count      int             `sql:"count"`
	Missing    int             `sql:"missing"`
}

type tagGroupMode int

const (
	tagGroupByTag    tagGroupMode = iota // one row set per tag (multi-tag txns repeat)
	tagGroupSingle                       // only tagID
	tagGroupOverall                      // every transaction once, tagged or not
	tagGroupUntagged                     // only transactions with no tags
)

func (r *Resolver) tagGroups(ctx context.Context, hhID int, period model.TimePeriodInput, users []int, mode tagGroupMode, tagID int) ([]tagSpendGroup, error) {
	dc, start, end, err := r.insightsScope(ctx, hhID, period, users)
	if err != nil {
		return nil, err
	}
	var groups []tagSpendGroup
	err = r.entClient.Transaction.Query().Modify(func(s *sql.Selector) {
		te := sql.Table("transaction_entries")
		ac := sql.Table("accounts")
		tc := sql.Table("transaction_categories")
		rates := sql.Table("household_rates")
		tt := sql.Table("tag_transactions")
		s.LeftJoin(te).On(s.C("id"), te.C("transaction_id"))
		s.LeftJoin(ac).On(te.C("account_id"), ac.C("id"))
		s.Join(tc).On(s.C("category_id"), tc.C("id"))
		s.LeftJoin(rates).OnP(sql.And(sql.ColumnsEQ(ac.C("household_currency_id"), rates.C("from_household_currency_id")), sql.EQ(rates.C("to_household_currency_id"), dc.HouseholdCurrencyID), sql.EQ(rates.C("household_id"), hhID)))
		switch mode {
		case tagGroupByTag, tagGroupSingle:
			s.Join(tt).On(s.C("id"), tt.C("transaction_id"))
		case tagGroupUntagged:
			s.LeftJoin(tt).On(s.C("id"), tt.C("transaction_id"))
		case tagGroupOverall:
		}
		s.Where(sql.And(sql.EQ(s.C("household_id"), hhID), sql.EQ(s.C("exclude_from_reports"), false)))
		if mode == tagGroupSingle {
			s.Where(sql.EQ(tt.C("tag_id"), tagID))
		}
		if mode == tagGroupUntagged {
			s.Where(sql.IsNull(tt.C("tag_id")))
		}
		if len(users) > 0 {
			values := make([]any, len(users))
			for i, u := range users {
				values[i] = u
			}
			s.Where(sql.In(ac.C("user_id"), values...))
		}
		if !start.IsZero() {
			s.Where(sql.GTE(s.C("datetime"), start))
		}
		if !end.IsZero() {
			s.Where(sql.LT(s.C("datetime"), end))
		}
		month := fmt.Sprintf("strftime('%%Y-%%m', %s)", s.C("datetime"))
		if s.Dialect() == dialect.Postgres {
			month = fmt.Sprintf("to_char(%s AT TIME ZONE 'UTC', 'YYYY-MM')", s.C("datetime"))
		}
		converted := fmt.Sprintf("%s * CASE WHEN %s = %d THEN 1 ELSE %s END", te.C("amount"), ac.C("household_currency_id"), dc.HouseholdCurrencyID, rates.C("rate"))
		if mode == tagGroupByTag || mode == tagGroupSingle {
			s.Select(tt.C("tag_id"), s.C("category_id"))
		} else {
			s.Select(s.C("category_id"))
		}
		s.AppendSelectExpr(
			sql.Expr(month+" AS month"),
			sql.Expr(fmt.Sprintf("COALESCE(SUM(CASE WHEN %s = 'income' THEN %s ELSE 0 END),0) AS total_in", tc.C("type"), converted)),
			sql.Expr(fmt.Sprintf("-COALESCE(SUM(CASE WHEN %s = 'expense' THEN %s ELSE 0 END),0) AS total_out", tc.C("type"), converted)),
			sql.Expr(fmt.Sprintf("COUNT(DISTINCT %s) AS count", s.C("id"))),
			sql.Expr(fmt.Sprintf("SUM(CASE WHEN %s IN ('expense','income') AND %s IS NOT NULL AND %s <> %d AND (%s IS NULL OR %s <= 0) THEN 1 ELSE 0 END) AS missing", tc.C("type"), te.C("id"), ac.C("household_currency_id"), dc.HouseholdCurrencyID, rates.C("rate"), rates.C("rate"))),
		)
		if mode == tagGroupByTag || mode == tagGroupSingle {
			s.GroupBy(tt.C("tag_id"), s.C("category_id"), month)
		} else {
			s.GroupBy(s.C("category_id"), month)
		}
	}).Scan(ctx, &groups)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		if g.Missing > 0 {
			return nil, fmt.Errorf("exchange rate unavailable; refresh rates before viewing tag insights")
		}
	}
	return groups, nil
}

func tagSummary(groups []tagSpendGroup) *model.TagSummary {
	totalIn, totalOut := decimal.Zero, decimal.Zero
	count := 0
	for _, g := range groups {
		totalIn = totalIn.Add(g.TotalIn)
		totalOut = totalOut.Add(g.TotalOut)
		count += g.Count
	}
	avg := decimal.Zero
	if count > 0 {
		avg = totalOut.Div(decimal.NewFromInt(int64(count)))
	}
	return &model.TagSummary{
		Total:            totalOut.String(),
		TotalIn:          totalIn.String(),
		TotalOut:         totalOut.String(),
		Net:              totalIn.Sub(totalOut).String(),
		TransactionCount: count,
		Average:          avg.String(),
	}
}

func (r *Resolver) tagOverview(ctx context.Context, hhID int, period model.TimePeriodInput, users []int) (*model.TagOverview, error) {
	byTag, err := r.tagGroups(ctx, hhID, period, users, tagGroupByTag, 0)
	if err != nil {
		return nil, err
	}
	overall, err := r.tagGroups(ctx, hhID, period, users, tagGroupOverall, 0)
	if err != nil {
		return nil, err
	}
	untagged, err := r.tagGroups(ctx, hhID, period, users, tagGroupUntagged, 0)
	if err != nil {
		return nil, err
	}
	tags, err := r.entClient.Tag.Query().All(ctx)
	if err != nil {
		return nil, err
	}
	grouped := map[int][]tagSpendGroup{}
	for _, g := range byTag {
		if g.TagID != nil {
			grouped[*g.TagID] = append(grouped[*g.TagID], g)
		}
	}
	out := &model.TagOverview{CurrencyCode: contextkeys.GetDisplayCurrency(ctx).Code, Total: tagSummary(overall), Untagged: tagSummary(untagged), Tags: []*model.TagPeriodSummary{}}
	for _, t := range tags {
		out.Tags = append(out.Tags, &model.TagPeriodSummary{Tag: t, Summary: tagSummary(grouped[t.ID])})
	}
	sort.Slice(out.Tags, func(i, j int) bool {
		a, b := out.Tags[i], out.Tags[j]
		cmp := decimal.RequireFromString(a.Summary.TotalOut).Cmp(decimal.RequireFromString(b.Summary.TotalOut))
		if cmp == 0 {
			cmp = decimal.RequireFromString(a.Summary.TotalIn).Cmp(decimal.RequireFromString(b.Summary.TotalIn))
		}
		if cmp == 0 {
			return a.Tag.NameKey < b.Tag.NameKey
		}
		return cmp > 0
	})
	return out, nil
}

func (r *Resolver) tagDetail(ctx context.Context, t *ent.Tag, period model.TimePeriodInput, users []int) (*model.TagInsights, error) {
	groups, err := r.tagGroups(ctx, t.HouseholdID, period, users, tagGroupSingle, t.ID)
	if err != nil {
		return nil, err
	}
	lifetime, err := r.tagGroups(ctx, t.HouseholdID, model.TimePeriodInput{}, users, tagGroupSingle, t.ID)
	if err != nil {
		return nil, err
	}
	out := &model.TagInsights{CurrencyCode: contextkeys.GetDisplayCurrency(ctx).Code, Period: tagSummary(groups), Lifetime: tagSummary(lifetime), Categories: []*model.TagCategorySummary{}, Monthly: []*model.TagMonthlySummary{}}
	cats := map[int][]tagSpendGroup{}
	months := map[string][]tagSpendGroup{}
	for _, g := range groups {
		cats[g.CategoryID] = append(cats[g.CategoryID], g)
		months[g.Month] = append(months[g.Month], g)
	}
	for id, gs := range cats {
		cat, err := r.entClient.TransactionCategory.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		summary := tagSummary(gs)
		out.Categories = append(out.Categories, &model.TagCategorySummary{Category: cat, Total: summary.Total, TotalIn: summary.TotalIn, TotalOut: summary.TotalOut, Net: summary.Net, TransactionCount: summary.TransactionCount})
	}
	sort.Slice(out.Categories, func(i, j int) bool {
		a, b := out.Categories[i], out.Categories[j]
		cmp := decimal.RequireFromString(a.TotalOut).Cmp(decimal.RequireFromString(b.TotalOut))
		if cmp == 0 {
			cmp = decimal.RequireFromString(a.TotalIn).Cmp(decimal.RequireFromString(b.TotalIn))
		}
		if cmp == 0 {
			return a.Category.Name < b.Category.Name
		}
		return cmp > 0
	})
	for month, gs := range months {
		summary := tagSummary(gs)
		out.Monthly = append(out.Monthly, &model.TagMonthlySummary{Month: month, Total: summary.Total, TotalIn: summary.TotalIn, TotalOut: summary.TotalOut, Net: summary.Net, TransactionCount: summary.TransactionCount})
	}
	sort.Slice(out.Monthly, func(i, j int) bool { return out.Monthly[i].Month < out.Monthly[j].Month })
	return out, nil
}
