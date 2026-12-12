package recipe

import "testing"

func TestScaleAmount(t *testing.T) {
	for _, tc := range []struct {
		amount string
		factor float64
		want   string
	}{
		{"200 g", 2, "400 g"},
		{"1.5 tbsp", 2, "3 tbsp"},
		{"1/2", 3, "1.5"},
		{"100 g", 1.0 / 3, "33.33 g"},
		{"大さじ1", 2, "大さじ2"},
		{"２００ｇ", 2, "400ｇ"},
		{"大さじ２", 2, "大さじ4"},
		{"１．５カップ", 2, "3カップ"},
		{"１／２個", 3, "1.5個"},
		{".5 tsp", 2, "1 tsp"},
		{".5 tsp", 0.5, "0.25 tsp"},
		{"about .5 cup", 2, "about 1 cup"},
		{"．５カップ", 2, "1カップ"},
		{"approx.5 g", 2, "approx.10 g"},
		{"ａｂｏｕｔ ２ｇ", 2, "ａｂｏｕｔ 4ｇ"},
		{"a pinch", 2, "a pinch"},
		{"", 2, ""},
	} {
		if got := scaleAmount(tc.amount, tc.factor); got != tc.want {
			t.Errorf("scaleAmount(%q, %v) = %q, want %q", tc.amount, tc.factor, got, tc.want)
		}
	}
}

func TestScale(t *testing.T) {
	r := Recipe{Name: "Rice", Serves: 2, Ingredients: []Ingredient{
		{Name: "rice", Amount: "150 g"},
		{Name: "water", Amount: "1/2 cup"},
	}}
	got := r.Scale(4)
	if got.Serves != 4 || got.Ingredients[0].Amount != "300 g" || got.Ingredients[1].Amount != "1 cup" {
		t.Errorf("Scale(4) = %+v", got)
	}
	if r.Ingredients[0].Amount != "150 g" {
		t.Errorf("Scale changed the original: %+v", r)
	}
	if same := r.Scale(2); same.Ingredients[1].Amount != "1/2 cup" {
		t.Errorf("Scale(2) rewrote an amount it did not scale: %q", same.Ingredients[1].Amount)
	}
}
