package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func writeRecipe(t *testing.T, body string) string {
	t.Helper()
	return writeFile(t, t.TempDir(), "recipe.txt", body)
}

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestScale(t *testing.T) {
	path := writeRecipe(t, "# Rice\nserves: 2\n\n- rice: 150 g\n- salt: a pinch\n")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"scale", "-serves", "3", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr.String())
	}
	want := "# Rice\nserves: 3\n\n- rice: 225 g\n- salt: a pinch\n"
	if stdout.String() != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout.String(), want)
	}
}

func TestPlan(t *testing.T) {
	dir := t.TempDir()
	// Named so that the sorted order differs from the order on the command line.
	paths := []string{
		writeFile(t, dir, "c.txt", "# Curry\nserves: 4\nmain: pork\n- pork: 300 g\n"),
		writeFile(t, dir, "a.txt", "# Oyakodon\nserves: 2\nmain: chicken\n- chicken thigh: 200 g\n"),
		writeFile(t, dir, "b.txt", "# Teriyaki chicken\nserves: 2\nmain: chicken\n- chicken thigh: 300 g\n"),
	}
	var stdout, stderr bytes.Buffer
	if code := run(append([]string{"plan", "-days", "4", "-seed", "3"}, paths...), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr.String())
	}
	want := "day 1: Oyakodon (chicken)\nday 2: Curry (pork)\nday 3: Teriyaki chicken (chicken)\nday 4: Curry (pork)\n"
	if stdout.String() != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout.String(), want)
	}
	// The same files, in another order and through other paths.
	slices.Reverse(paths)
	paths[0] = dir + string(filepath.Separator) + "." + string(filepath.Separator) + filepath.Base(paths[0])
	var again bytes.Buffer
	if code := run(append([]string{"plan", "-days", "4", "-seed", "3"}, paths...), &again, &stderr); code != 0 || again.String() != stdout.String() {
		t.Errorf("with the files in another order: exit %d, stdout =\n%s\nwant\n%s", code, again.String(), stdout.String())
	}
	// After chicken, day 1 takes the one recipe whose main ingredient is not chicken.
	var after bytes.Buffer
	if code := run(append([]string{"plan", "-days", "4", "-seed", "3", "-after", "chicken"}, paths...), &after, &stderr); code != 0 {
		t.Fatalf("-after chicken: exit %d, stderr: %s", code, stderr.String())
	}
	want = "day 1: Curry (pork)\nday 2: Oyakodon (chicken)\nday 3: Curry (pork)\nday 4: Teriyaki chicken (chicken)\n"
	if after.String() != want {
		t.Errorf("-after chicken: stdout =\n%s\nwant\n%s", after.String(), want)
	}
}

func TestShop(t *testing.T) {
	dir := t.TempDir()
	paths := []string{
		writeFile(t, dir, "c.txt", "# Curry\nserves: 4\nmain: pork\n- pork: 300 g\n- salt\n"),
		writeFile(t, dir, "a.txt", "# Oyakodon\nserves: 2\nmain: chicken\n- chicken thigh: 200 g\n- egg: 3\n"),
		writeFile(t, dir, "b.txt", "# Teriyaki chicken\nserves: 2\nmain: chicken\n- chicken thigh: 300 g\n"),
	}
	// The plan of these arguments is Oyakodon, Curry, Teriyaki chicken and
	// Curry again, so Curry counts twice.
	args := append([]string{"shop", "-days", "4", "-seed", "3"}, paths...)
	for _, tc := range []struct {
		name  string
		flags []string
		want  string
	}{
		{"as written", nil, "- chicken thigh: 500 g\n- egg: 3\n- pork: 600 g\n- salt\n"},
		{"for 2 servings", []string{"-serves", "2"}, "- chicken thigh: 500 g\n- egg: 3\n- pork: 300 g\n- salt\n"},
		{"for 4 servings", []string{"-serves", "4"}, "- chicken thigh: 1000 g\n- egg: 6\n- pork: 600 g\n- salt\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(slices.Concat(args[:1], tc.flags, args[1:]), &stdout, &stderr); code != 0 {
				t.Fatalf("exit %d, stderr: %s", code, stderr.String())
			}
			if stdout.String() != tc.want {
				t.Errorf("stdout =\n%s\nwant\n%s", stdout.String(), tc.want)
			}
		})
	}
}

func TestShopListsWhatPlanPlans(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for _, r := range []struct{ name, main string }{
		{"a", "pork"}, {"b", "chicken"}, {"c", "chicken"}, {"d", "mackerel"},
	} {
		// Each recipe needs one unit of an ingredient named after it, so the
		// list counts how often the plan serves each recipe.
		paths = append(paths, writeFile(t, dir, r.name+".txt", fmt.Sprintf("# %s\nserves: 1\nmain: %s\n- %s: 1\n", r.name, r.main, r.name)))
	}
	// seeds holds the lists without -after; afters says whether -after
	// changed a list.
	seeds, afters := map[string]bool{}, false
	for seed := range 10 {
		var without string
		for _, after := range []string{"", "pork", "chicken", "mackerel"} {
			flags := []string{"-days", "5", "-seed", strconv.Itoa(seed), "-after", after}
			var plan, shop, stderr bytes.Buffer
			if code := run(slices.Concat([]string{"plan"}, flags, paths), &plan, &stderr); code != 0 {
				t.Fatalf("plan: exit %d, stderr: %s", code, stderr.String())
			}
			if code := run(slices.Concat([]string{"shop"}, flags, paths), &shop, &stderr); code != 0 {
				t.Fatalf("shop: exit %d, stderr: %s", code, stderr.String())
			}
			served := map[string]int{}
			for line := range strings.Lines(plan.String()) {
				served[strings.Fields(line)[2]]++ // "day 1: a (pork)"
			}
			var want strings.Builder
			for _, name := range slices.Sorted(maps.Keys(served)) {
				fmt.Fprintf(&want, "- %s: %d\n", name, served[name])
			}
			if shop.String() != want.String() {
				t.Errorf("%v: shop printed\n%s\nbut plan served\n%s", flags, shop.String(), plan.String())
			}
			if after == "" {
				without = shop.String()
				seeds[without] = true
			} else if shop.String() != without {
				afters = true
			}
		}
	}
	if len(seeds) < 2 {
		t.Errorf("every seed gave the same list, so this test cannot tell whether shop reads -seed")
	}
	if !afters {
		t.Errorf("-after changed no list, so this test cannot tell whether shop reads -after")
	}
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	good := writeFile(t, dir, "good.txt", "# Oyakodon\nserves: 2\nmain: chicken\n- chicken thigh: 200 g\n")
	noMain := writeFile(t, dir, "no-main.txt", "# Rice\nserves: 2\n- rice: 150 g\n")
	noName := writeFile(t, dir, "no-name.txt", "serves: 2\n- rice: 150 g\n")
	for _, tc := range []struct {
		name       string
		paths      []string
		wantCode   int
		wantStderr string
	}{
		{"no fault", []string{good}, 0, ""},
		// A fault in one file does not hide the fault in the next.
		{"two faulty files", []string{noMain, good, noName}, 1,
			"kondate: " + noMain + ": no main line, which plan and shop need in every recipe\n" +
				"kondate: " + noName + ": line 1: the first line must be \"# <name>\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(append([]string{"check"}, tc.paths...), &stdout, &stderr)
			if code != tc.wantCode || stdout.String() != "" || stderr.String() != tc.wantStderr {
				t.Errorf("exit %d, stdout %q, stderr\n%s\nwant exit %d, no stdout and stderr\n%s", code, stdout.String(), stderr.String(), tc.wantCode, tc.wantStderr)
			}
		})
	}
}

func TestExitCodes(t *testing.T) {
	good := writeRecipe(t, "# Rice\nserves: 2\n- rice: 150 g\n")
	bad := writeRecipe(t, "rice\n")
	chicken := writeRecipe(t, "# Oyakodon\nserves: 2\nmain: chicken\n- chicken thigh: 200 g\n")
	for _, tc := range []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"no command", nil, 2, "usage: kondate"},
		{"unknown command", []string{"cook"}, 2, `unknown command "cook"`},
		{"scale without -serves", []string{"scale", good}, 2, "usage: kondate scale"},
		{"scale without a file", []string{"scale", "-serves", "2"}, 2, "usage: kondate scale"},
		{"scale a missing file", []string{"scale", "-serves", "2", filepath.Join(t.TempDir(), "none.txt")}, 1, "no such file"},
		{"scale a broken file", []string{"scale", "-serves", "2", bad}, 1, "line 1"},
		{"plan without a file", []string{"plan"}, 2, "usage: kondate plan"},
		{"plan 0 days", []string{"plan", "-days", "0", chicken}, 2, "usage: kondate plan"},
		{"plan 367 days", []string{"plan", "-days", "367", chicken}, 2, "usage: kondate plan"},
		{"plan a broken file", []string{"plan", bad}, 1, "line 1"},
		{"plan a recipe with no main line", []string{"plan", good}, 1, "no main line"},
		{"plan two days from one main ingredient", []string{"plan", "-days", "2", chicken}, 1, `every dish has the main ingredient "chicken"`},
		{"plan after the one main ingredient", []string{"plan", "-days", "1", "-after", "chicken", chicken}, 1, "day 1 would share it with the dinner before"},
		{"check without a file", []string{"check"}, 2, "usage: kondate check"},
		{"shop without a file", []string{"shop"}, 2, "usage: kondate shop"},
		{"shop 0 days", []string{"shop", "-days", "0", chicken}, 2, "usage: kondate shop"},
		{"shop 367 days", []string{"shop", "-days", "367", chicken}, 2, "usage: kondate shop"},
		{"shop for 0 servings", []string{"shop", "-serves", "0", chicken}, 2, "usage: kondate shop"},
		{"shop a recipe with no main line", []string{"shop", good}, 1, "no main line"},
		{"shop after the one main ingredient", []string{"shop", "-days", "1", "-after", "chicken", chicken}, 1, "day 1 would share it with the dinner before"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code != tc.wantCode || !strings.Contains(stderr.String(), tc.wantStderr) {
				t.Errorf("exit %d, stderr %q; want exit %d and %q", code, stderr.String(), tc.wantCode, tc.wantStderr)
			}
		})
	}
}
