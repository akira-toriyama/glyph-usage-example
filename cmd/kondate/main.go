// Command kondate plans a week of dinners from a folder of recipe files.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/akira-toriyama/glyph-usage-example/v2/planner"
	"github.com/akira-toriyama/glyph-usage-example/v2/recipe"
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
	{name: "shop", summary: "list the ingredients that a plan needs", run: runShop},
	{name: "check", summary: "report the recipe files that plan and shop cannot use", run: runCheck},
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

// addPlanFlags adds the flags that choose a plan. plan and shop share them,
// so that the same arguments give both commands the same plan.
func addPlanFlags(fs *flag.FlagSet) *planner.Options {
	opts := new(planner.Options)
	fs.IntVar(&opts.Days, "days", 7, "the number of days to plan, from 1 to 366")
	fs.Uint64Var(&opts.Seed, "seed", 1, "the seed that decides the plan")
	fs.StringVar(&opts.After, "after", "", "the main ingredient of the dinner before day 1, which day 1 does not share")
	return opts
}

func runPlan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	opts := addPlanFlags(fs)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: kondate plan [-days N] [-seed N] [-after MAIN] FILE...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() == 0 || opts.Days < 1 || opts.Days > maxDays {
		fs.Usage()
		return 2
	}
	plan, err := planDishes(fs.Args(), *opts)
	if err != nil {
		fmt.Fprintf(stderr, "kondate: %v\n", err)
		return 1
	}
	for i, d := range plan {
		fmt.Fprintf(stdout, "day %d: %s (%s)\n", i+1, d.Name, d.Main)
	}
	return 0
}

func runShop(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("shop", flag.ContinueOnError)
	fs.SetOutput(stderr)
	opts := addPlanFlags(fs)
	serves := fs.Int("serves", 0, "the number of servings of each dinner to list the amounts for, instead of the number its recipe gives")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: kondate shop [-days N] [-seed N] [-after MAIN] [-serves N] FILE...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	scale := false
	fs.Visit(func(f *flag.Flag) { scale = scale || f.Name == "serves" })
	if fs.NArg() == 0 || opts.Days < 1 || opts.Days > maxDays || (scale && *serves < 1) {
		fs.Usage()
		return 2
	}
	plan, err := planDishes(fs.Args(), *opts)
	if err != nil {
		fmt.Fprintf(stderr, "kondate: %v\n", err)
		return 1
	}
	recipes := make([]recipe.Recipe, len(plan))
	for i, d := range plan {
		recipes[i] = d.Recipe
		if scale {
			recipes[i] = d.Scale(*serves)
		}
	}
	for _, in := range recipe.Total(recipes) {
		if in.Amount == "" {
			fmt.Fprintf(stdout, "- %s\n", in.Name)
			continue
		}
		fmt.Fprintf(stdout, "- %s: %s\n", in.Name, in.Amount)
	}
	return 0
}

// runCheck judges each file by loadDish, the function that plan and shop read
// it with, so that a file it accepts is one that they can use.
func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: kondate check FILE...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}
	code := 0
	for _, path := range fs.Args() {
		if _, err := loadDish(path); err != nil {
			fmt.Fprintf(stderr, "kondate: %v\n", err)
			code = 1
		}
	}
	return code
}

// planDishes reads the recipe files at paths and plans dinners from them.
func planDishes(paths []string, opts planner.Options) ([]dish, error) {
	dishes, err := loadDishes(paths)
	if err != nil {
		return nil, err
	}
	return planner.Plan(dishes, opts)
}

// loadDishes reads the recipe files at paths. It sorts the recipes by
// content, so that a plan depends on the recipes alone: not on the paths that
// name their files, and not on the order of the paths.
func loadDishes(paths []string) ([]dish, error) {
	dishes := make([]dish, 0, len(paths))
	for _, path := range paths {
		d, err := loadDish(path)
		if err != nil {
			return nil, err
		}
		dishes = append(dishes, d)
	}
	slices.SortFunc(dishes, func(a, b dish) int { return strings.Compare(a.String(), b.String()) })
	return dishes, nil
}

// loadDish reads the recipe file at path, which needs a main line.
func loadDish(path string) (dish, error) {
	r, err := recipe.Load(path)
	if err != nil {
		return dish{}, err
	}
	if r.Main == "" {
		return dish{}, fmt.Errorf("%s: no main line, which plan and shop need in every recipe", path)
	}
	return dish{r}, nil
}

// dish is a recipe as the planner sees it.
type dish struct{ recipe.Recipe }

func (d dish) MainIngredient() string { return d.Main }
