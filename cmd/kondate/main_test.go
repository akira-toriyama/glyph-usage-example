package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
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
}

// TestPlanJSON pins the bytes of plan -json, which scripts read.
func TestPlanJSON(t *testing.T) {
	dir := t.TempDir()
	paths := []string{
		writeFile(t, dir, "a.txt", "# Fish & chips\nserves: 2\nmain: cod\n- cod: 300 g\n"),
		writeFile(t, dir, "b.txt", "# Oyakodon\nserves: 2\nmain: chicken\n- chicken thigh: 200 g\n"),
	}
	var stdout, stderr bytes.Buffer
	if code := run(append([]string{"plan", "-days", "4", "-json"}, paths...), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr.String())
	}
	want := `[{"day":1,"name":"Fish & chips","main":"cod"},{"day":2,"name":"Oyakodon","main":"chicken"},{"day":3,"name":"Fish & chips","main":"cod"},{"day":4,"name":"Oyakodon","main":"chicken"}]` + "\n"
	if stdout.String() != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout.String(), want)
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
