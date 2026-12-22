// Package recipe reads, writes and scales kondate recipe files. The file
// format is described in the repository's README.
package recipe

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// Recipe is one recipe file.
type Recipe struct {
	Name   string
	Serves int
	// Main is the main ingredient that the main line names, and empty when
	// the file has no main line.
	Main        string
	Ingredients []Ingredient
}

// Ingredient is one "- name: amount" line. Amount is empty when the line
// gives none.
type Ingredient struct {
	Name   string
	Amount string
}

// Load reads the recipe file at path.
func Load(path string) (Recipe, error) {
	f, err := os.Open(path)
	if err != nil {
		return Recipe{}, err
	}
	defer f.Close()
	r, err := Parse(f)
	if err != nil {
		return Recipe{}, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// Parse reads one recipe in the recipe file format.
func Parse(in io.Reader) (Recipe, error) {
	var r Recipe
	sc := bufio.NewScanner(in)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if n == 1 {
			// Some editors write a byte order mark at the start of a UTF-8 file.
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if r.Name == "" {
			name, ok := strings.CutPrefix(line, "#")
			name = strings.TrimSpace(name)
			if !ok || name == "" {
				return Recipe{}, fmt.Errorf("line %d: the first line must be \"# <name>\"", n)
			}
			r.Name = name
			continue
		}
		if item, ok := strings.CutPrefix(line, "-"); ok {
			name, amount, _ := strings.Cut(item, ":")
			name = strings.TrimSpace(name)
			if name == "" {
				return Recipe{}, fmt.Errorf("line %d: an ingredient line needs a name", n)
			}
			r.Ingredients = append(r.Ingredients, Ingredient{Name: name, Amount: strings.TrimSpace(amount)})
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch {
		case ok && key == "serves":
			if r.Serves != 0 {
				return Recipe{}, fmt.Errorf("line %d: a second serves line", n)
			}
			serves, err := strconv.Atoi(value)
			if err != nil || serves < 1 {
				return Recipe{}, fmt.Errorf("line %d: serves must be a whole number above 0, got %q", n, value)
			}
			r.Serves = serves
		case ok && key == "main":
			if r.Main != "" {
				return Recipe{}, fmt.Errorf("line %d: a second main line", n)
			}
			if value == "" {
				return Recipe{}, fmt.Errorf("line %d: main must name an ingredient", n)
			}
			r.Main = value
		default:
			return Recipe{}, fmt.Errorf("line %d: want \"serves: <number>\", \"main: <ingredient>\" or \"- <ingredient>: <amount>\", got %q", n, line)
		}
	}
	if err := sc.Err(); err != nil {
		return Recipe{}, err
	}
	switch {
	case r.Name == "":
		return Recipe{}, errors.New("the file is empty")
	case r.Serves == 0:
		return Recipe{}, errors.New("no serves line")
	case len(r.Ingredients) == 0:
		return Recipe{}, errors.New("no ingredients")
	}
	return r, nil
}

// String writes r in the recipe file format, which Parse reads back.
func (r Recipe) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\nserves: %d\n", r.Name, r.Serves)
	if r.Main != "" {
		fmt.Fprintf(&b, "main: %s\n", r.Main)
	}
	b.WriteString("\n")
	for _, in := range r.Ingredients {
		if in.Amount == "" {
			fmt.Fprintf(&b, "- %s\n", in.Name)
			continue
		}
		fmt.Fprintf(&b, "- %s: %s\n", in.Name, in.Amount)
	}
	return b.String()
}
