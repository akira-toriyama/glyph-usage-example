package recipe

import (
	"reflect"
	"testing"
)

func TestTotalAddsAmounts(t *testing.T) {
	for _, tc := range []struct {
		amounts []string
		want    string
	}{
		{[]string{"200 g", "300 g"}, "500 g"},
		{[]string{"1/2", "1"}, "1.5"},
		{[]string{"about 2 cups", "about .5 cups"}, "about 2.5 cups"},
		{[]string{"1/3 cup", "1/3 cup", "1/3 cup"}, "1 cup"},
		{[]string{"２００ｇ", "１００ｇ"}, "300ｇ"},
		{[]string{"２００ g", "100 g"}, "300 g"},
		{[]string{"1/2 cup"}, "1/2 cup"},
		{[]string{"0.125 kg"}, "0.125 kg"},
		{[]string{"200 g", "200g"}, "200 g + 200g"},
		{[]string{"about 2 cups", "2 cups"}, "about 2 cups + 2 cups"},
		{[]string{"2 tbsp", "1 tsp", "1 tbsp"}, "3 tbsp + 1 tsp"},
		{[]string{"a pinch", "5"}, "a pinch + 5"},
		{[]string{"a pinch", "1 g", "a pinch"}, "a pinch + 1 g + a pinch"},
		{[]string{"½ cup", "½ cup"}, "½ cup + ½ cup"},
		{[]string{"", "a pinch"}, "a pinch"},
		{[]string{"", ""}, ""},
	} {
		var recipes []Recipe
		for _, a := range tc.amounts {
			recipes = append(recipes, Recipe{Ingredients: []Ingredient{{Name: "x", Amount: a}}})
		}
		got := Total(recipes)
		if want := []Ingredient{{Name: "x", Amount: tc.want}}; !reflect.DeepEqual(got, want) {
			t.Errorf("Total of %q = %+v, want %+v", tc.amounts, got, want)
		}
	}
}

func TestTotalListsEachNameOnceByName(t *testing.T) {
	rice := Recipe{Ingredients: []Ingredient{{Name: "rice", Amount: "150 g"}, {Name: "salt"}}}
	egg := Recipe{Ingredients: []Ingredient{{Name: "egg", Amount: "1"}, {Name: "rice", Amount: "100 g"}}}
	got := Total([]Recipe{rice, egg, rice})
	want := []Ingredient{
		{Name: "egg", Amount: "1"},
		{Name: "rice", Amount: "400 g"},
		{Name: "salt"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Total = %+v, want %+v", got, want)
	}
}
