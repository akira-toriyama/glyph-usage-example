package recipe

import (
	"math"
	"strconv"
	"strings"
)

// Scale returns a copy of r whose amounts are for serves servings. serves
// must be above 0. When serves equals r.Serves, every amount is kept as
// written.
func (r Recipe) Scale(serves int) Recipe {
	out := r
	out.Serves = serves
	out.Ingredients = make([]Ingredient, len(r.Ingredients))
	factor := float64(serves) / float64(r.Serves)
	for i, in := range r.Ingredients {
		if serves != r.Serves {
			in.Amount = ScaleAmount(in.Amount, factor)
		}
		out.Ingredients[i] = in
	}
	return out
}

// ScaleAmount multiplies the first number in amount by factor and keeps the
// text around it: "200 g" times 2 is "400 g". A number is a whole number, a
// decimal or a fraction such as 1/2; the result is a decimal rounded to two
// places. An amount with no number, such as "a pinch", comes back unchanged.
func ScaleAmount(amount string, factor float64) string {
	start := strings.IndexFunc(amount, isDigit)
	if start < 0 {
		return amount
	}
	end := len(amount)
	if i := strings.IndexFunc(amount[start:], notInNumber); i >= 0 {
		end = start + i
	}
	v, ok := parseNumber(amount[start:end])
	if !ok {
		return amount
	}
	return amount[:start] + formatNumber(v*factor) + amount[end:]
}

func isDigit(r rune) bool { return '0' <= r && r <= '9' }

func notInNumber(r rune) bool { return !isDigit(r) && r != '.' && r != '/' }

func parseNumber(s string) (float64, bool) {
	if num, den, ok := strings.Cut(s, "/"); ok {
		n, errN := strconv.Atoi(num)
		d, errD := strconv.Atoi(den)
		if errN != nil || errD != nil || d == 0 {
			return 0, false
		}
		return float64(n) / float64(d), true
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}
