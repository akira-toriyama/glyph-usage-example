// Package planner plans dinners for a run of days in which no two days in a
// row share a main ingredient. It reads no recipe files: Plan takes any type
// that implements Dish.
package planner

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// Dish is a dinner that Plan can put on a day.
type Dish interface {
	// MainIngredient names the dish's main ingredient. Two dishes share a
	// main ingredient when the names are equal.
	MainIngredient() string
}

// Plan returns a dish for each of days days in a row, and no two days in a
// row share a main ingredient. Each day takes one of the dishes that the
// plan has used least so far among those that do not share the previous
// day's main ingredient. Among them, a dish whose main ingredient most of
// them share comes first, and the seed decides the rest: the same dishes in
// the same order, the same days and the same seed always give the same plan.
//
// Plan returns an error when dishes is empty, when days is below 1, and when
// days is above 1 but every dish has the same main ingredient.
func Plan[D Dish](dishes []D, days int, seed uint64) ([]D, error) {
	switch {
	case len(dishes) == 0:
		return nil, errors.New("no dishes to plan")
	case days < 1:
		return nil, fmt.Errorf("days must be above 0, got %d", days)
	case days > 1 && oneMainIngredient(dishes):
		return nil, fmt.Errorf("every dish has the main ingredient %q, so two days in a row would share it", dishes[0].MainIngredient())
	}
	// math/rand/v2 holds Perm's output for a seed to golden values, so a
	// plan stays the same across Go releases.
	order := rand.New(rand.NewPCG(seed, 0)).Perm(len(dishes))
	used := make([]int, len(dishes))
	plan := make([]D, 0, days)
	for range days {
		allowed := func(i int) bool {
			return len(plan) == 0 || dishes[i].MainIngredient() != plan[len(plan)-1].MainIngredient()
		}
		least := -1
		for i := range dishes {
			if allowed(i) && (least < 0 || used[i] < least) {
				least = used[i]
			}
		}
		// The main ingredient that the most least-used dishes share goes
		// first. Left for later, those dishes would have to follow one
		// another, which the rule bars.
		due := map[string]int{}
		for i := range dishes {
			if allowed(i) && used[i] == least {
				due[dishes[i].MainIngredient()]++
			}
		}
		pick := -1
		for _, i := range order {
			if !allowed(i) || used[i] != least {
				continue
			}
			if pick < 0 || due[dishes[i].MainIngredient()] > due[dishes[pick].MainIngredient()] {
				pick = i
			}
		}
		used[pick]++
		plan = append(plan, dishes[pick])
	}
	return plan, nil
}

func oneMainIngredient[D Dish](dishes []D) bool {
	for _, d := range dishes[1:] {
		if d.MainIngredient() != dishes[0].MainIngredient() {
			return false
		}
	}
	return true
}
