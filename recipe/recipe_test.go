package recipe

import (
	"reflect"
	"strings"
	"testing"
)

const oyakodon = `# Oyakodon
serves: 2

- chicken thigh: 200 g
- egg: 3
- soy sauce: 2 tbsp
- salt
`

func TestParse(t *testing.T) {
	got, err := Parse(strings.NewReader(oyakodon))
	if err != nil {
		t.Fatal(err)
	}
	want := Recipe{
		Name:   "Oyakodon",
		Serves: 2,
		Ingredients: []Ingredient{
			{Name: "chicken thigh", Amount: "200 g"},
			{Name: "egg", Amount: "3"},
			{Name: "soy sauce", Amount: "2 tbsp"},
			{Name: "salt"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse = %#v, want %#v", got, want)
	}
}

func TestStringRoundTrips(t *testing.T) {
	r, err := Parse(strings.NewReader(oyakodon))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.String(); got != oyakodon {
		t.Errorf("String =\n%s\nwant\n%s", got, oyakodon)
	}
}

func TestParseRejects(t *testing.T) {
	for _, tc := range []struct {
		name, in, wantErr string
	}{
		{"empty", "\n\n", "the file is empty"},
		{"no name", "serves: 2\n- egg: 1\n", `line 1: the first line must be "# <name>"`},
		{"no serves", "# Egg\n- egg: 1\n", "no serves line"},
		{"no ingredients", "# Egg\nserves: 1\n", "no ingredients"},
		{"zero serves", "# Egg\nserves: 0\n- egg: 1\n", `line 2: serves must be a whole number above 0, got "0"`},
		{"second serves", "# Egg\nserves: 1\nserves: 2\n- egg: 1\n", "line 3: a second serves line"},
		{"unknown line", "# Egg\nserves: 1\nboil it\n", `line 3: want "serves: <number>" or "- <ingredient>: <amount>", got "boil it"`},
		{"ingredient without a name", "# Egg\nserves: 1\n- : 1\n", "line 3: an ingredient line needs a name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tc.in))
			if err == nil || err.Error() != tc.wantErr {
				t.Errorf("Parse error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
