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

// TestPlanGolden pins the plans of two seeds. A change to what Plan returns
// for a seed changes the plan that a user reproduces with that seed.
func TestPlanGolden(t *testing.T) {
	for seed, want := range map[uint64]string{
		1: "Oyakodon, Saba misoni, Nikujaga, Teriyaki chicken, Saba misoni, Oyakodon, Nikujaga",
		2: "Oyakodon, Nikujaga, Saba misoni, Teriyaki chicken, Nikujaga, Oyakodon, Saba misoni",
	} {
		plan, err := Plan(week, 7, seed)
		if err != nil {
			t.Fatal(err)
		}
		if got := names(plan); got != want {
			t.Errorf("seed %d: plan = %s, want %s", seed, got, want)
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
		for seed := range uint64(50) {
			for days := 1; days <= 15; days++ {
				plan, err := Plan(dishes, days, seed)
				if err != nil {
					t.Fatalf("set %d, seed %d, %d days: %v", i, seed, days, err)
				}
				if len(plan) != days {
					t.Fatalf("set %d, seed %d: %d dishes for %d days", i, seed, len(plan), days)
				}
				for d := 1; d < len(plan); d++ {
					if plan[d].main == plan[d-1].main {
						t.Fatalf("set %d, seed %d: days %d and %d share %s: %s", i, seed, d, d+1, plan[d].main, names(plan))
					}
				}
			}
		}
	}
}

func TestPlanUsesEveryDishBeforeRepeating(t *testing.T) {
	dishes := []dish{{"A", "beef"}, {"B", "chicken"}, {"C", "mackerel"}, {"D", "pork"}, {"E", "tofu"}}
	for seed := range uint64(50) {
		plan, err := Plan(dishes, 10, seed)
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
		first, err := Plan(week, 7, seed)
		if err != nil {
			t.Fatal(err)
		}
		second, err := Plan(week, 7, seed)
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
// no two days in a row share a main ingredient.
func bestSpread(col []int, days int) int {
	used := make([]int, len(col))
	best := days + 1
	var try func(day, prev int)
	try = func(day, prev int) {
		if day == days {
			best = min(best, spread(used))
			return
		}
		for i := range col {
			if prev < 0 || col[i] != col[prev] {
				used[i]++
				try(day+1, i)
				used[i]--
			}
		}
	}
	try(0, -1)
	return best
}

// TestPlanSpreadsAsEvenlyAsAnyPlan compares Plan with every possible plan,
// for up to 5 dishes and 9 days.
func TestPlanSpreadsAsEvenlyAsAnyPlan(t *testing.T) {
	for k := 1; k <= 5; k++ {
		for _, col := range colorings(k) {
			dishes := make([]dish, k)
			for i, c := range col {
				dishes[i] = dish{fmt.Sprint(i), fmt.Sprint(c)}
			}
			for days := 1; days <= 9; days++ {
				best := bestSpread(col, days)
				if best > days {
					continue // every dish has the same main ingredient
				}
				for seed := range uint64(6) {
					plan, err := Plan(dishes, days, seed)
					if err != nil {
						t.Fatal(err)
					}
					used := make([]int, k)
					for _, d := range plan {
						i := slices.Index(dishes, d)
						used[i]++
					}
					if got := spread(used); got != best {
						t.Errorf("main ingredients %v, %d days, seed %d: spread %d, best %d: %s", col, days, seed, got, best, names(plan))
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
		days    int
		wantErr string
	}{
		{nil, 7, "no dishes to plan"},
		{week, 0, "days must be above 0, got 0"},
		{chicken, 2, `every dish has the main ingredient "chicken", so two days in a row would share it`},
	} {
		t.Run(fmt.Sprintf("%d dishes for %d days", len(tc.dishes), tc.days), func(t *testing.T) {
			_, err := Plan(tc.dishes, tc.days, 1)
			if err == nil || err.Error() != tc.wantErr {
				t.Errorf("Plan error = %v, want %q", err, tc.wantErr)
			}
		})
	}
	if plan, err := Plan(chicken, 1, 1); err != nil || len(plan) != 1 {
		t.Errorf("one day from one main ingredient: plan %v, error %v", plan, err)
	}
}
