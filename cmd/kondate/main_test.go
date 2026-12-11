package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRecipe(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "recipe.txt")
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

func TestExitCodes(t *testing.T) {
	good := writeRecipe(t, "# Rice\nserves: 2\n- rice: 150 g\n")
	bad := writeRecipe(t, "rice\n")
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
