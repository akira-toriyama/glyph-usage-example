# kondate

kondate is a command-line tool and Go library that plans a week of dinners from
a folder of recipe files. It is under construction: so far, it reads a recipe
file and scales it to another number of servings.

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

- chicken thigh: 200 g
- egg: 3
- soy sauce: 2 tbsp
- salt
```

- The first line is `#` and the recipe's name.
- `serves:` gives the number of servings that the amounts are for.
- Each `- ingredient: amount` line is one ingredient. The amount may be left
  out, as for the salt above.

Blank lines are skipped. Any line not described above is an error.

The [recipes](recipes) folder holds three recipe files.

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

## License

[MIT](LICENSE)
