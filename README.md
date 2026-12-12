# kondate

kondate is a command-line tool and Go library that plans a week of dinners from
a folder of recipe files. It also scales a recipe to another number of
servings.

This repository is a worked example of adopting
[glyph](https://github.com/akira-toriyama/glyph): its commits, pull requests and
releases are the example.

## Install

```sh
go install github.com/akira-toriyama/glyph-usage-example/cmd/kondate@latest
```

## Recipe files

A recipe file holds one recipe:

```text
# Oyakodon
serves: 2
main: chicken

- chicken thigh: 200 g
- egg: 3
- soy sauce: 2 tbsp
- salt
```

- The first line is `#` and the recipe's name.
- `serves:` gives the number of servings that the amounts are for.
- `main:` names the main ingredient. A file may leave the line out, but
  `kondate plan` needs it in every recipe it reads.
- Each `- ingredient: amount` line is one ingredient. The amount may be left
  out, as for the salt above.

Blank lines are skipped. Any line not described above is an error.

The [recipes](recipes) folder holds sample recipe files.

## Commands

### kondate scale

```sh
kondate scale -serves 4 recipes/oyakodon.txt
```

This prints the recipe for 4 servings, in the recipe file format. The first
number in each amount is multiplied, and the text around it is kept: `200 g`
for 2 servings is `400 g` for 4. A number is a whole number (`3`), a decimal
(`1.5`) or a fraction (`1/2`), in ASCII or full-width characters. A decimal
may begin with its point (`.5`) when the point is the first character of the
amount or follows white space. After any other character, the point stays
text (`approx.5 g`). The result
is a decimal rounded to two places. It is written in ASCII digits: `２００ｇ`
for 2 servings is `400ｇ` for 4. An amount with no number, such as `a pinch`,
is printed unchanged.

### kondate plan

```sh
kondate plan recipes/*.txt
```

This prints a dinner for each day of a week, and no two days in a row share
a main ingredient:

```text
day 1: Oyakodon (chicken)
day 2: Saba misoni (mackerel)
day 3: Nikujaga (beef)
day 4: Teriyaki chicken (chicken)
day 5: Saba misoni (mackerel)
day 6: Oyakodon (chicken)
day 7: Nikujaga (beef)
```

- `-days N` plans N days instead of 7, from 1 to 366.
- `-seed N` can give another plan. Without it, the seed is 1.
- The same recipes, `-days` and `-seed` always give the same plan, whatever
  the paths of the files and their order on the command line.
- Each day takes one of the recipes that the plan has used least so far,
  among those that do not share the main ingredient of the day before.
- Two recipes share a main ingredient when their `main:` lines give the same
  text. A plan of two or more days needs at least two main ingredients among
  its recipes.

## Go packages

A Go program can import two of kondate's packages:

```go
import (
	"github.com/akira-toriyama/glyph-usage-example/planner"
	"github.com/akira-toriyama/glyph-usage-example/recipe"
)
```

- [`recipe`](recipe) reads and writes recipe files, and scales recipes.
- [`planner`](planner) chooses a dinner for each day. It plans any type that
  implements its `Dish` interface, so it does not need `recipe`.

In a clone of this repository, `go doc -all ./recipe` and
`go doc -all ./planner` print their documentation.

## Versions

From 1.0.0 on, only a new major version changes or removes any of these:

- the commands, their flags and what they print to standard output
- the exit codes: 0 when a command succeeds, 1 when it fails and 2 when its
  arguments are wrong
- the recipe file format
- the exported names of the `recipe` and `planner` packages

A minor version adds to them, and a patch version fixes them. Each major
version from 2 on has a module path of its own, such as
`github.com/akira-toriyama/glyph-usage-example/v2`, as Go modules require.

## License

[MIT](LICENSE)
