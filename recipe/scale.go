package recipe

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

// Scale returns a copy of r whose amounts are for serves servings. serves
// must be above 0. When serves equals r.Serves, every amount is kept as
// written.
//
// Otherwise the first number in each amount is multiplied by serves and
// divided by r.Serves, and the text around it is kept: "200 g" for 2
// servings is "400 g" for 4. A number is a whole number, a decimal or a
// fraction such as 1/2, in ASCII or full-width characters ("２００"). A
// decimal may begin with its point (".5") when the point is the first
// character of the amount or follows white space. The result is a decimal
// in ASCII digits rounded to two places. An amount with no number, such as
// "a pinch", is kept as written.
func (r Recipe) Scale(serves int) Recipe {
	out := r
	out.Serves = serves
	out.Ingredients = make([]Ingredient, len(r.Ingredients))
	factor := float64(serves) / float64(r.Serves)
	for i, in := range r.Ingredients {
		if serves != r.Serves {
			in.Amount = scaleAmount(in.Amount, factor)
		}
		out.Ingredients[i] = in
	}
	return out
}

// scaleAmount multiplies the first number in amount by factor, by the rules
// that Scale's documentation gives.
func scaleAmount(amount string, factor float64) string {
	before, v, after, ok := splitAmount(amount)
	if !ok {
		return amount
	}
	return before + formatNumber(v*factor) + after
}

// splitAmount finds the first number in amount, by the rules that Scale's
// documentation gives, and returns the text before it as written, its
// value and the text after it as written. ok is false when amount has no
// number.
func splitAmount(amount string) (before string, v float64, after string, ok bool) {
	runes := []rune(amount)
	folded := make([]rune, len(runes))
	for i, r := range runes {
		folded[i] = fold(r)
	}
	start := slices.IndexFunc(folded, isDigit)
	if start < 0 {
		return "", 0, "", false
	}
	// A point after anything but white space ends a word, as in "approx.5 g".
	if start > 0 && folded[start-1] == '.' && (start == 1 || unicode.IsSpace(folded[start-2])) {
		start--
	}
	end := len(folded)
	if i := slices.IndexFunc(folded[start:], notInNumber); i >= 0 {
		end = start + i
	}
	if v, ok = parseNumber(string(folded[start:end])); !ok {
		return "", 0, "", false
	}
	return string(runes[:start]), v, string(runes[end:]), true
}

// fold returns the ASCII character a full-width one stands for ('２' is '2')
// and any other rune unchanged. splitAmount folds rune by rune, so that the
// text around a number keeps the width it was written in.
func fold(r rune) rune {
	if p := width.LookupRune(r); p.Kind() == width.EastAsianFullwidth {
		if n := p.Narrow(); n != 0 {
			return n
		}
	}
	return r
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
