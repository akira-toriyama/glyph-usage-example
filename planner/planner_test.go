package planner

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type dish struct{ name, main string }

func (d dish) MainIngredient() string { return d.main }

var week = []dish{
	{"Nikujaga", "beef"},
	{"Oyakodon", "chicken"},
	{"Saba misoni", "mackerel"},
	{"Teriyaki chicken", "chicken"},
}

func names(plan []dish) string {
	s := make([]string, len(plan))
	for i, d := range plan {
		s[i] = d.name
	}
	return strings.Join(s, ", ")
}

// TestPlanGolden pins the plans of a few options. A change to what Plan
// returns for some options changes the plan that a user reproduces with them.
func TestPlanGolden(t *testing.T) {
	for _, tc := range []struct {
		opts Options
		want string
	}{
		{Options{Days: 7, Seed: 1}, "Oyakodon, Saba misoni, Nikujaga, Teriyaki chicken, Saba misoni, Oyakodon, Nikujaga"},
		{Options{Days: 7, Seed: 2}, "Oyakodon, Nikujaga, Saba misoni, Teriyaki chicken, Nikujaga, Oyakodon, Saba misoni"},
		{Options{Days: 7, Seed: 1, After: "chicken"}, "Saba misoni, Oyakodon, Nikujaga, Teriyaki chicken, Saba misoni, Oyakodon, Nikujaga"},
	} {
		plan, err := Plan(week, tc.opts)
		if err != nil {
			t.Fatal(err)
		}
		if got := names(plan); got != tc.want {
			t.Errorf("%+v: plan = %s, want %s", tc.opts, got, tc.want)
		}
	}
}

func TestPlanKeepsMainIngredientsApart(t *testing.T) {
	sets := [][]dish{
		week,
		{{"A", "chicken"}, {"B", "chicken"}, {"C", "beef"}},
		{{"A", "chicken"}, {"B", "chicken"}, {"C", "chicken"}, {"D", "beef"}},
		{{"A", "pork"}, {"B", "beef"}},
	}
	for i, dishes := range sets {
		// No dinner before day 1, each main ingredient of the set, and one
		// that no dish of the set has.
		afters := []string{"", "tofu"}
		for _, d := range dishes {
			afters = append(afters, d.main)
		}
		for _, after := range afters {
			for seed := range uint64(50) {
				for days := 1; days <= 15; days++ {
					opts := Options{Days: days, Seed: seed, After: after}
					plan, err := Plan(dishes, opts)
					if err != nil {
						t.Fatalf("set %d, %+v: %v", i, opts, err)
					}
					if len(plan) != days {
						t.Fatalf("set %d, %+v: %d dishes", i, opts, len(plan))
					}
					if plan[0].main == after {
						t.Fatalf("set %d, %+v: day 1 shares %s with the dinner before: %s", i, opts, after, names(plan))
					}
					for d := 1; d < len(plan); d++ {
						if plan[d].main == plan[d-1].main {
							t.Fatalf("set %d, %+v: days %d and %d share %s: %s", i, opts, d, d+1, plan[d].main, names(plan))
						}
					}
				}
			}
		}
	}
}

func TestPlanUsesEveryDishBeforeRepeating(t *testing.T) {
	dishes := []dish{{"A", "beef"}, {"B", "chicken"}, {"C", "mackerel"}, {"D", "pork"}, {"E", "tofu"}}
	for seed := range uint64(50) {
		plan, err := Plan(dishes, Options{Days: 10, Seed: seed})
		if err != nil {
			t.Fatal(err)
		}
		count := map[string]int{}
		for _, d := range plan {
			count[d.name]++
		}
		for _, d := range dishes {
			if count[d.name] != 2 {
				t.Fatalf("seed %d: %s comes up %d times in 10 days: %s", seed, d.name, count[d.name], names(plan))
			}
		}
	}
}

func TestPlanIsReproducible(t *testing.T) {
	for seed := range uint64(20) {
		opts := Options{Days: 7, Seed: seed, After: "beef"}
		first, err := Plan(week, opts)
		if err != nil {
			t.Fatal(err)
		}
		second, err := Plan(week, opts)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(first, second) {
			t.Errorf("seed %d: %s, then %s", seed, names(first), names(second))
		}
	}
}

// colorings returns every way to give k dishes their main ingredients, up
// to renaming the ingredients.
func colorings(k int) [][]int {
	var out [][]int
	var grow func(c []int, top int)
	grow = func(c []int, top int) {
		if len(c) == k {
			out = append(out, slices.Clone(c))
			return
		}
		for v := 0; v <= top+1; v++ {
			grow(append(c, v), max(top, v))
		}
	}
	grow([]int{0}, 0)
	return out
}

// spread is the most uses of one dish minus the fewest.
func spread(used []int) int { return slices.Max(used) - slices.Min(used) }

// bestSpread tries every plan of days days for dishes with the main
// ingredients col, and returns the smallest spread among the plans in which
// no two days in a row share a main ingredient and day 1 does not have the
// main ingredient after. An after below 0 leaves day 1 free.
func bestSpread(col []int, days, after int) int {
	used := make([]int, len(col))
	best := days + 1
	var try func(day, prev int)
	try = func(day, prev int) {
		if day == days {
			best = min(best, spread(used))
			return
		}
		for i := range col {
			if col[i] != prev {
				used[i]++
				try(day+1, col[i])
				used[i]--
			}
		}
	}
	try(0, after)
	return best
}

// TestPlanSpreadsAsEvenlyAsAnyPlan compares Plan with every possible plan,
// for up to 5 dishes and 9 days, with no dinner before day 1 and after each
// main ingredient that the dishes have or lack.
func TestPlanSpreadsAsEvenlyAsAnyPlan(t *testing.T) {
	for k := 1; k <= 5; k++ {
		for _, col := range colorings(k) {
			dishes := make([]dish, k)
			for i, c := range col {
				dishes[i] = dish{fmt.Sprint(i), fmt.Sprint(c)}
			}
			for after := -1; after <= slices.Max(col)+1; after++ {
				opts := Options{}
				if after >= 0 {
					opts.After = fmt.Sprint(after)
				}
				for days := 1; days <= 9; days++ {
					best := bestSpread(col, days, after)
					if best > days {
						continue // no plan keeps the main ingredients apart
					}
					for seed := range uint64(6) {
						opts.Days, opts.Seed = days, seed
						plan, err := Plan(dishes, opts)
						if err != nil {
							t.Fatal(err)
						}
						used := make([]int, k)
						for _, d := range plan {
							i := slices.Index(dishes, d)
							used[i]++
						}
						if got := spread(used); got != best {
							t.Errorf("main ingredients %v, %+v: spread %d, best %d: %s", col, opts, got, best, names(plan))
						}
					}
				}
			}
		}
	}
}

func TestPlanRejects(t *testing.T) {
	chicken := []dish{{"Oyakodon", "chicken"}, {"Teriyaki chicken", "chicken"}}
	for _, tc := range []struct {
		dishes  []dish
		opts    Options
		wantErr string
	}{
		{nil, Options{Days: 7}, "no dishes to plan"},
		{week, Options{Days: 0}, "days must be above 0, got 0"},
		{chicken, Options{Days: 2}, `every dish has the main ingredient "chicken", so two days in a row would share it`},
		{chicken, Options{Days: 1, After: "chicken"}, `every dish has the main ingredient "chicken", so day 1 would share it with the dinner before`},
		{chicken, Options{Days: 2, After: "beef"}, `every dish has the main ingredient "chicken", so two days in a row would share it`},
		{chicken, Options{Days: 2, After: "chicken"}, `every dish has the main ingredient "chicken", so day 1 would share it with the dinner before`},
	} {
		t.Run(fmt.Sprintf("%d dishes, %+v", len(tc.dishes), tc.opts), func(t *testing.T) {
			_, err := Plan(tc.dishes, tc.opts)
			if err == nil || err.Error() != tc.wantErr {
				t.Errorf("Plan error = %v, want %q", err, tc.wantErr)
			}
		})
	}
	for _, opts := range []Options{{Days: 1}, {Days: 1, After: "beef"}} {
		if plan, err := Plan(chicken, opts); err != nil || len(plan) != 1 {
			t.Errorf("one day from one main ingredient, %+v: plan %v, error %v", opts, plan, err)
		}
	}
	if plan, err := Plan([]dish{{"Rice", ""}}, Options{Days: 1}); err != nil || len(plan) != 1 {
		t.Errorf("one day from a dish with an empty main ingredient: plan %v, error %v", plan, err)
	}
	if plan, err := Plan([]dish{{"Rice", ""}, {"Curry", "pork"}}, Options{Days: 1, After: "pork"}); err != nil || names(plan) != "Rice" {
		t.Errorf("one day after pork from rice and curry: plan %v, error %v", plan, err)
	}
}
