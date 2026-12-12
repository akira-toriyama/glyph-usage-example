// Command kondate plans a week of dinners from a folder of recipe files.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/akira-toriyama/glyph-usage-example/planner"
	"github.com/akira-toriyama/glyph-usage-example/recipe"
)

// command is one subcommand: kondate <name> [arguments].
type command struct {
	name    string
	summary string
	run     func(args []string, stdout, stderr io.Writer) int
}

// commands is the order usage lists them in.
var commands = []command{
	{name: "scale", summary: "print a recipe for another number of servings", run: runScale},
	{name: "plan", summary: "plan a dinner for each day of a week", run: runPlan},
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run returns the exit code: 0 success, 1 a command failed, 2 bad usage.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "help", "-h", "-help", "--help":
		printUsage(stdout)
		return 0
	}
	for _, c := range commands {
		if c.name == args[0] {
			return c.run(args[1:], stdout, stderr)
		}
	}
	fmt.Fprintf(stderr, "kondate: unknown command %q\n\n", args[0])
	printUsage(stderr)
	return 2
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: kondate <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "commands:")
	for _, c := range commands {
		fmt.Fprintf(w, "  %-8s %s\n", c.name, c.summary)
	}
}

func runScale(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scale", flag.ContinueOnError)
	fs.SetOutput(stderr)
	serves := fs.Int("serves", 0, "the number of servings to print the recipe for")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: kondate scale -serves N FILE")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 || *serves < 1 {
		fs.Usage()
		return 2
	}
	r, err := recipe.Load(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "kondate: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, r.Scale(*serves))
	return 0
}

// maxDays is the longest plan: a year.
const maxDays = 366

func runPlan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	days := fs.Int("days", 7, "the number of days to plan, from 1 to 366")
	seed := fs.Uint64("seed", 1, "the seed that decides the plan")
	asJSON := fs.Bool("json", false, "print the plan as a JSON array")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: kondate plan [-days N] [-seed N] [-json] FILE...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() == 0 || *days < 1 || *days > maxDays {
		fs.Usage()
		return 2
	}
	dishes := make([]dish, 0, fs.NArg())
	for _, path := range fs.Args() {
		r, err := recipe.Load(path)
		if err != nil {
			fmt.Fprintf(stderr, "kondate: %v\n", err)
			return 1
		}
		if r.Main == "" {
			fmt.Fprintf(stderr, "kondate: %s: no main line, which plan needs in every recipe\n", path)
			return 1
		}
		dishes = append(dishes, dish{r})
	}
	// Sorted by content, so that the plan depends on the recipes alone: not
	// on the paths that name their files, and not on the order of the paths.
	slices.SortFunc(dishes, func(a, b dish) int { return strings.Compare(a.String(), b.String()) })
	plan, err := planner.Plan(dishes, *days, *seed)
	if err != nil {
		fmt.Fprintf(stderr, "kondate: %v\n", err)
		return 1
	}
	if *asJSON {
		out := make([]planDay, len(plan))
		for i, d := range plan {
			out[i] = planDay{Day: i + 1, Name: d.Name, Main: d.Main}
		}
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(stderr, "kondate: %v\n", err)
			return 1
		}
		return 0
	}
	for i, d := range plan {
		fmt.Fprintf(stdout, "day %d: %s (%s)\n", i+1, d.Name, d.Main)
	}
	return 0
}

// planDay is one element of the array that plan -json prints. Scripts read
// its JSON field names: once a release prints them, a rename is a ! change.
type planDay struct {
	Day  int    `json:"day"`
	Name string `json:"name"`
	Main string `json:"main"`
}

// dish is a recipe as the planner sees it.
type dish struct{ recipe.Recipe }

func (d dish) MainIngredient() string { return d.Main }
