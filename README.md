# kondate

kondate is a command-line tool and Go library that plans a week of dinners from
a folder of recipe files. It also lists the ingredients that the dinners need,
scales a recipe to another number of servings, and reports faulty recipe files.

This repository is a worked example of adopting
[glyph](https://github.com/akira-toriyama/glyph): its commits, pull requests and
releases are the example.

## The glyph example

The pull requests below were merged by squash. Each has a merge-preview
comment that says what merging it does to the version. Each release below
was a draft that glyph rewrote on every push to `main` until the draft was
published.

### Adoption

- [`glyph.toml`](glyph.toml) holds the commit grammar, written by
  `glyph init --gemoji`.
- Three workflows call glyph:
  [`commit-lint.yml`](.github/workflows/commit-lint.yml) lints the commit
  messages, [`version-preview.yml`](.github/workflows/version-preview.yml)
  posts the merge-preview comment and writes the sigil of the pull request's
  title, and [`release.yml`](.github/workflows/release.yml) writes the draft
  release. Each pins a release tag of glyph.
- The repository settings allow only squash merges, as `glyph doctor`
  recommends.
- [c3de50d] scaffolds kondate, [48defd9] adds `glyph.toml`, and [7673db4]
  adds the three workflows. These commits were pushed straight to `main`,
  each with the sigil `=`, so no release was drafted.
- The repository needed no baseline tag. With no tag, glyph reads the whole
  history when it drafts a release, and every commit before [#1] carried a
  sigil.
- [#1] is the first pull request. Its `^` commit drafted [v0.1.0], whose
  notes have no compare link because no earlier tag exists.

### Pull requests

- [#5] holds four commits: a refactor (`=`), the plan command (`^`), a fix
  for a bug in v0.1.1 (`~`) and documentation (`=`). On `main`, the squash
  left one subject: the pull request's title, with `^`. The notes of
  [v0.2.0] still list the fix under Fixes, because glyph reads the commits
  inside each pull request.
- The merge-preview comment of [#4] says that merging raises the patch
  version. The one of [#6] says that the next release stays v0.2.0, because
  a minor bump was already pending. The one of [#9] says that merging does
  not change the version.
- The title of [#18] was written with `?` where its sigil goes. The
  merge-preview job replaced the `?` with `^`, the highest sigil among the
  four commits. The timeline of #18 shows the change of title, and the end of
  the merge-preview comment names the two sigils.
- [#12] changes the `planner` API and moves the module path to `/v2`, in
  two commits with `!`. glyph does not read `go.mod`, so the author added
  `/v2` in the same pull request.

### A refused commit

- [#6] adds `kondate plan -json`, and [#7] reverts it. GitHub wrote the
  revert commit as `Revert ":sparkles:^ print the plan as JSON with -json (#6)"`,
  and the lint job refused it: the message cannot say whether a published
  release offers the feature that the revert commit removes. The author's
  comment on #7 shows the refusal, the `git tag --contains` that listed no
  tag, and the reworded subject, `:rewind:^ Revert "…"`.
- In [v0.2.0], a line that glyph did not write says that the release does
  not ship `-json`, though the notes list both #6 and #7. The line is above
  the marker line,
  `<!-- glyph: notes written ABOVE this line survive every push; … -->`.
  glyph writes the notes of a draft below that marker and keeps whatever is
  written above it.

### Releases

- [v0.1.1] is a patch release, from the `~` of [#4].
- [v0.2.0] is a minor release: one draft collected [#5], [#6] and [#7].
- [v0.3.0] comes from the `!` of [#8]: below 1.0.0, a `!` raises the minor
  version.
- [v1.0.0] comes from [#10], whose `%` declares kondate stable.
- [v2.0.0] is a major release, from the `!` commits of [#12].
- [v2.1.0] is a minor release, from [#18]. Its notes list the `^` commit under
  Features and the `~` commit under Fixes.
- A `Co-authored-by:` trailer adds `with` and the co-author's name to the
  commit's line in the notes, as in [v0.1.1].

### What glyph does not need

- [`CLAUDE.md`](CLAUDE.md) tells Claude Code how to write commits, pull
  requests and releases here: what glyph checks, and the judgments that it
  cannot check. glyph does not read it. [#2] added it.
- [`test.yml`](.github/workflows/test.yml) runs kondate's tests, and
  [`dependabot.yml`](.github/dependabot.yml) asks Dependabot for weekly
  updates of the Go modules. [#3] added both.
- The `CodeQL` and `Analyze (actions)` checks on pull requests come from
  GitHub code scanning.
- Automation opens two kinds of pull request. Dependabot's pull requests
  update the Go modules. Their commits carry no sigil: `exclude_authors` in
  `glyph.toml` keeps them out of the lint and the version, and the next
  release lists them under Dependencies. Pull requests titled
  `:arrow_up:(ci)= pin glyph vX.Y.Z (…)` change the release tag of glyph
  that the three workflows pin.

[c3de50d]: https://github.com/akira-toriyama/glyph-usage-example/commit/c3de50db2ea0a772ec93eb1430be04e30f711e71
[48defd9]: https://github.com/akira-toriyama/glyph-usage-example/commit/48defd9a8df9797e0262b1219a83cf541eee149b
[7673db4]: https://github.com/akira-toriyama/glyph-usage-example/commit/7673db49c3cd37419761e4adbbd57bb95761390e
[#1]: https://github.com/akira-toriyama/glyph-usage-example/pull/1
[#2]: https://github.com/akira-toriyama/glyph-usage-example/pull/2
[#3]: https://github.com/akira-toriyama/glyph-usage-example/pull/3
[#4]: https://github.com/akira-toriyama/glyph-usage-example/pull/4
[#5]: https://github.com/akira-toriyama/glyph-usage-example/pull/5
[#6]: https://github.com/akira-toriyama/glyph-usage-example/pull/6
[#7]: https://github.com/akira-toriyama/glyph-usage-example/pull/7
[#8]: https://github.com/akira-toriyama/glyph-usage-example/pull/8
[#9]: https://github.com/akira-toriyama/glyph-usage-example/pull/9
[#10]: https://github.com/akira-toriyama/glyph-usage-example/pull/10
[#12]: https://github.com/akira-toriyama/glyph-usage-example/pull/12
[#18]: https://github.com/akira-toriyama/glyph-usage-example/pull/18
[v0.1.0]: https://github.com/akira-toriyama/glyph-usage-example/releases/tag/v0.1.0
[v0.1.1]: https://github.com/akira-toriyama/glyph-usage-example/releases/tag/v0.1.1
[v0.2.0]: https://github.com/akira-toriyama/glyph-usage-example/releases/tag/v0.2.0
[v0.3.0]: https://github.com/akira-toriyama/glyph-usage-example/releases/tag/v0.3.0
[v1.0.0]: https://github.com/akira-toriyama/glyph-usage-example/releases/tag/v1.0.0
[v2.0.0]: https://github.com/akira-toriyama/glyph-usage-example/releases/tag/v2.0.0
[v2.1.0]: https://github.com/akira-toriyama/glyph-usage-example/releases/tag/v2.1.0

## Install

```sh
go install github.com/akira-toriyama/glyph-usage-example/v2/cmd/kondate@latest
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
  `kondate plan` and `kondate shop` need it in every recipe they read.
- Each `- ingredient: amount` line is one ingredient. The amount may be left
  out, as for the salt above.

Blank lines are skipped, and so is a byte order mark at the start of the file.
Any line not described above is an error.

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
- `-after MAIN` plans a day 1 whose main ingredient is not MAIN. MAIN is the
  main ingredient of the dinner before day 1, such as the dinner on the last
  day of a previous plan.
- The same recipes, `-days`, `-seed` and `-after` always give the same plan,
  whatever the paths of the files and their order on the command line.
- Each day takes one of the recipes that the plan has used least so far,
  among those that do not share the main ingredient of the day before.
- Two recipes share a main ingredient when their `main:` lines give the same
  text. A plan of two or more days needs at least two main ingredients among
  its recipes. With `-after MAIN`, a plan also needs a recipe whose main
  ingredient is not MAIN.

### kondate shop

```sh
kondate shop -days 3 -serves 2 recipes/*.txt
```

This prints the ingredients that the dinners of a plan need, sorted by name,
and names each ingredient once:

```text
- carrot: 0.5
- chicken thigh: 200 g
- cooked rice: 400 g
- dashi: 300 ml
- egg: 3
- ginger: 10 g
- mackerel fillet: 2
- mirin: 3 tbsp
- miso: 2 tbsp
- onion: 1
- potato: 1.5
- sake: 50 ml
- salt: a pinch
- soy sauce: 3.5 tbsp
- sugar: 1 tsp + 1.5 tbsp
- thinly sliced beef: 100 g
- water: 150 ml
```

- The dinners are the ones that `kondate plan` plans with the same files,
  `-days`, `-seed` and `-after`.
- `-serves N` gives the amounts for N servings of each dinner: each recipe
  is scaled as `kondate scale` scales it. Without the flag, the amounts are
  for the servings that each recipe gives.
- Amounts of one ingredient that are the same apart from their first number
  are added up: `150 ml` and `150 ml` of dashi make `300 ml`. A sum is a
  decimal in ASCII digits, rounded to two places. Amounts that cannot be
  added are joined by ` + `, as for the sugar above. An amount that nothing is
  added to is printed as its recipe gives it: as written, or as `-serves`
  scales it.
- Two ingredient lines name the same ingredient only when their names are the
  same text.

### kondate check

```sh
kondate check recipes/*.txt
```

This reads every file and reports each one that `kondate plan` and
`kondate shop` cannot use. A folder with two faulty files can give:

```text
kondate: recipes/curry.txt: no main line, which plan and shop need in every recipe
kondate: recipes/miso-soup.txt: line 2: serves must be a whole number above 0, got "two"
```

- A report gives the first fault of its file. A file can hold more than one.
- The reports go to standard error, and the exit code is 1. When no file has a
  fault, the command prints nothing and the exit code is 0.

## Go packages

A Go program can import two of kondate's packages:

```go
import (
	"github.com/akira-toriyama/glyph-usage-example/v2/planner"
	"github.com/akira-toriyama/glyph-usage-example/v2/recipe"
)
```

- [`recipe`](recipe) reads and writes recipe files, scales recipes and adds
  up their ingredients.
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
