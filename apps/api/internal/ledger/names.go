package ledger

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"corgimoney.com/ent"
	"corgimoney.com/ent/merchant"
	"corgimoney.com/ent/tag"
	"corgimoney.com/ent/transaction"
	"corgimoney.com/ent/transactioncategory"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// FoldedNameKey is the shared household-uniqueness key for merchant and
// tag names: NFKC-normalized display name, case-folded. Callers apply
// their own display cleanup and length rules before folding.
func FoldedNameKey(display string) string {
	return cases.Fold().String(display)
}

// NormalizeName is the display cleanup shared by name resolution:
// NFKC, collapse whitespace runs to single spaces, trim.
func NormalizeName(name string) string {
	return strings.Join(strings.Fields(norm.NFKC.String(name)), " ")
}

// MerchantNameKey validates and normalizes a merchant name, returning
// the display form and its uniqueness key.
func MerchantNameKey(name string) (string, string, error) {
	name = NormalizeName(name)
	key := FoldedNameKey(name)
	if name == "" || utf8.RuneCountInString(name) > 120 || len(key) > 512 {
		return "", "", fmt.Errorf("merchant name must contain 1–120 characters")
	}
	return name, key, nil
}

// TagNameKey normalizes a client-supplied tag name the way
// MerchantNameKey normalizes merchant names (NFKC + case folding for
// the uniqueness key), with tag-specific rules: one leading '#' is
// stripped, surrounding space is trimmed, and the result must be 1-50
// runes with no internal whitespace and no '#'. Unicode names (e.g.
// Chinese) are fine. The display name keeps the case it was first
// created with.
func TagNameKey(name string) (string, string, error) {
	name = strings.TrimSpace(norm.NFKC.String(name))
	name = strings.TrimSpace(strings.TrimPrefix(name, "#"))
	if name == "" || utf8.RuneCountInString(name) > 50 {
		return "", "", fmt.Errorf("tag name must contain 1–50 characters")
	}
	for _, r := range name {
		if r == '#' || unicode.IsSpace(r) {
			return "", "", fmt.Errorf("tag name %q must not contain spaces or '#'", name)
		}
	}
	key := FoldedNameKey(name)
	if utf8.RuneCountInString(key) > 256 {
		return "", "", fmt.Errorf("tag name must contain 1–50 characters")
	}
	return name, key, nil
}

// MerchantIconDomain validates a merchant icon: a Logo.dev domain,
// never an uploaded file reference or arbitrary URL. Keep the stored
// identity independent of CDN URLs.
func MerchantIconDomain(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	invalid := func() (string, error) { return "", fmt.Errorf("enter a website domain such as example.com") }
	if len(value) > 253 || !strings.Contains(value, ".") {
		return invalid()
	}
	labels := strings.Split(value, ".")
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return invalid()
		}
		for _, r := range label {
			switch {
			case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			default:
				return invalid()
			}
		}
	}
	// A DNS suffix starts with a letter; numeric IP addresses are not logo domains.
	if labels[len(labels)-1][0] < 'a' || labels[len(labels)-1][0] > 'z' {
		return invalid()
	}
	return value, nil
}

// CreateMerchant get-or-creates a merchant by normalized name in the
// principal's household. An existing merchant is returned as-is, unless
// a different icon is requested, which is an error (edit it instead).
func (s *Service) CreateMerchant(ctx context.Context, p Principal, name string, icon *string) (*ent.Merchant, error) {
	if err := p.requireWrite(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	c := s.clientFor(ctx)
	if err := lockHousehold(ctx, c, p.HouseholdID); err != nil {
		return nil, err
	}
	display, key, err := MerchantNameKey(name)
	if err != nil {
		return nil, err
	}
	if icon != nil {
		normalized, err := MerchantIconDomain(*icon)
		if err != nil {
			return nil, err
		}
		icon = &normalized
	}
	existing, err := c.Merchant.Query().Where(merchant.NameKeyEQ(key)).Only(ctx)
	if err == nil {
		if icon != nil && (existing.Icon == nil || *existing.Icon != *icon) {
			return nil, fmt.Errorf("a merchant with this name already exists; edit its logo instead")
		}
		return existing, nil
	}
	if !ent.IsNotFound(err) {
		return nil, err
	}
	return c.Merchant.Create().
		SetHouseholdID(p.HouseholdID).
		SetName(display).
		SetNameKey(key).
		SetNillableIcon(icon).
		Save(ctx)
}

// UpdateMerchant renames a merchant and/or changes its icon. A
// conflicting normalized name is rejected (merge instead).
func (s *Service) UpdateMerchant(ctx context.Context, p Principal, id int, name, icon *string, clearIcon *bool) (*ent.Merchant, error) {
	if err := p.requireWrite(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	c := s.clientFor(ctx)
	if err := lockHousehold(ctx, c, p.HouseholdID); err != nil {
		return nil, err
	}
	if _, err := c.Merchant.Get(ctx, id); err != nil {
		return nil, err
	}
	b := c.Merchant.UpdateOneID(id)
	if name != nil {
		display, key, err := MerchantNameKey(*name)
		if err != nil {
			return nil, err
		}
		exists, err := c.Merchant.Query().Where(merchant.NameKeyEQ(key), merchant.IDNEQ(id)).Exist(ctx)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("a merchant with this name already exists; merge them instead")
		}
		b.SetName(display).SetNameKey(key)
	}
	if icon != nil {
		if clearIcon != nil && *clearIcon {
			return nil, fmt.Errorf("choose a logo or remove it, not both")
		}
		normalized, err := MerchantIconDomain(*icon)
		if err != nil {
			return nil, err
		}
		icon = &normalized
		b.SetIcon(*icon)
	}
	if clearIcon != nil && *clearIcon {
		b.ClearIcon()
	}
	return b.Save(ctx)
}

// MergeMerchant reassigns every transaction from source to target and
// deletes source. No merchant aliases remain. Returns the target and
// the number of reassigned transactions.
func (s *Service) MergeMerchant(ctx context.Context, p Principal, sourceID, targetID int) (*ent.Merchant, int, error) {
	if err := p.requireWrite(); err != nil {
		return nil, 0, err
	}
	if sourceID == targetID {
		return nil, 0, fmt.Errorf("choose a different destination merchant")
	}
	ctx = p.context(ctx)
	c := s.clientFor(ctx)
	if err := lockHousehold(ctx, c, p.HouseholdID); err != nil {
		return nil, 0, err
	}
	if _, err := c.Merchant.Get(ctx, sourceID); err != nil {
		return nil, 0, err
	}
	target, err := c.Merchant.Get(ctx, targetID)
	if err != nil {
		return nil, 0, err
	}
	count, err := c.Transaction.Update().
		Where(transaction.MerchantIDEQ(sourceID)).
		SetMerchantID(targetID).
		Save(ctx)
	if err != nil {
		return nil, 0, err
	}
	if err := c.Merchant.DeleteOneID(sourceID).Exec(ctx); err != nil {
		return nil, 0, err
	}
	return target, count, nil
}

// expenseMerchant resolves the merchant for an expense create: an
// existing merchant ID, a name to get-or-create, or neither. Merchants
// only attach to expense categories.
func (s *Service) expenseMerchant(ctx context.Context, p Principal, categoryID int, id *int, name *string) (*int, error) {
	if id != nil && name != nil {
		return nil, fmt.Errorf("choose an existing merchant or enter a name, not both")
	}
	c := s.clientFor(ctx)
	category, err := c.TransactionCategory.Get(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if category.Type != transactioncategory.TypeExpense {
		return nil, fmt.Errorf("merchant assignment requires an expense category")
	}
	if id == nil && name == nil {
		return nil, nil
	}
	if err := lockHousehold(ctx, c, p.HouseholdID); err != nil {
		return nil, err
	}
	if id != nil {
		m, err := c.Merchant.Get(ctx, *id)
		if err != nil {
			return nil, err
		}
		return &m.ID, nil
	}
	m, err := s.CreateMerchant(ctx, p, *name, nil)
	if err != nil {
		return nil, err
	}
	return &m.ID, nil
}

// CreateTag get-or-creates a tag by normalized name in the principal's
// household.
func (s *Service) CreateTag(ctx context.Context, p Principal, name string) (*ent.Tag, error) {
	if err := p.requireWrite(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	c := s.clientFor(ctx)
	if err := lockHousehold(ctx, c, p.HouseholdID); err != nil {
		return nil, err
	}
	display, key, err := TagNameKey(name)
	if err != nil {
		return nil, err
	}
	existing, err := c.Tag.Query().Where(tag.NameKeyEQ(key)).Only(ctx)
	if err == nil {
		return existing, nil
	}
	if !ent.IsNotFound(err) {
		return nil, err
	}
	return c.Tag.Create().
		SetHouseholdID(p.HouseholdID).
		SetName(display).
		SetNameKey(key).
		Save(ctx)
}

// UpdateTag renames a tag. A conflicting normalized name is rejected.
func (s *Service) UpdateTag(ctx context.Context, p Principal, id int, name *string) (*ent.Tag, error) {
	if err := p.requireWrite(); err != nil {
		return nil, err
	}
	ctx = p.context(ctx)
	c := s.clientFor(ctx)
	if err := lockHousehold(ctx, c, p.HouseholdID); err != nil {
		return nil, err
	}
	if _, err := c.Tag.Get(ctx, id); err != nil {
		return nil, err
	}
	b := c.Tag.UpdateOneID(id)
	if name != nil {
		display, key, err := TagNameKey(*name)
		if err != nil {
			return nil, err
		}
		exists, err := c.Tag.Query().Where(tag.NameKeyEQ(key), tag.IDNEQ(id)).Exist(ctx)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("a tag with this name already exists")
		}
		b.SetName(display).SetNameKey(key)
	}
	return b.Save(ctx)
}

// ResolveTagNames validates every name first, then get-or-creates each
// tag in the principal's household (privacy-scoped, so a same-named tag
// in another household is never reused or attached) and returns the
// deduplicated tag IDs in first-seen order. Tag IDs are never accepted
// from the client.
func (s *Service) ResolveTagNames(ctx context.Context, p Principal, names []string) ([]int, error) {
	if len(names) == 0 {
		return nil, nil
	}
	type parsed struct{ display, key string }
	seen := map[string]bool{}
	var tags []parsed
	for _, name := range names {
		display, key, err := TagNameKey(name)
		if err != nil {
			return nil, err
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		tags = append(tags, parsed{display, key})
	}
	ids := make([]int, 0, len(tags))
	for _, t := range tags {
		created, err := s.CreateTag(ctx, p, t.display)
		if err != nil {
			return nil, err
		}
		ids = append(ids, created.ID)
	}
	return ids, nil
}
