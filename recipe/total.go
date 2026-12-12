package recipe

import (
	"slices"
	"strings"
)

// Total adds up the ingredients of recipes. It returns one ingredient for
// each name, sorted by name, and its amount adds up every amount that
// recipes give for that name. A recipe that appears twice in recipes counts
// twice.
//
// Two amounts are added when they are the same apart from their first
// number, which is found by the rules that Scale's documentation gives:
// "200 g" and "300 g" make "500 g". A sum is a decimal in ASCII digits
// rounded to two places, and the text around it is kept. An amount that
// nothing is added to is kept as written. Amounts that cannot be added,
// such as "a pinch" and "1 tsp" next to "1 tbsp", are joined by " + " in the
// order they first appear. An ingredient that no recipe gives an amount for
// has none.
//
// Total adds the amounts as they are written. To add them for a number of
// servings, Scale each recipe first.
func Total(recipes []Recipe) []Ingredient {
	parts := map[string][]amountPart{}
	for _, r := range recipes {
		for _, in := range r.Ingredients {
			parts[in.Name] = addAmount(parts[in.Name], in.Amount)
		}
	}
	total := make([]Ingredient, 0, len(parts))
	for name, ps := range parts {
		amounts := make([]string, len(ps))
		for i, p := range ps {
			amounts[i] = p.String()
		}
		total = append(total, Ingredient{Name: name, Amount: strings.Join(amounts, " + ")})
	}
	slices.SortFunc(total, func(a, b Ingredient) int { return strings.Compare(a.Name, b.Name) })
	return total
}

// amountPart is one of the amounts that Total joins for an ingredient: an
// amount as written, and the sum of the amounts added to it.
type amountPart struct {
	text          string
	number        bool
	before, after string
	sum           float64
	added         bool
}

// addAmount adds amount to the part of parts that it can be added to, or
// appends a part for it. Only amounts with a number are added.
func addAmount(parts []amountPart, amount string) []amountPart {
	if amount == "" {
		return parts
	}
	before, v, after, ok := splitAmount(amount)
	if ok {
		for i, p := range parts {
			if p.number && p.before == before && p.after == after {
				parts[i].sum += v
				parts[i].added = true
				return parts
			}
		}
	}
	return append(parts, amountPart{text: amount, number: ok, before: before, after: after, sum: v})
}

func (p amountPart) String() string {
	if !p.added {
		return p.text
	}
	return p.before + formatNumber(p.sum) + p.after
}
