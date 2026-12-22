# CLAUDE.md — glyph-usage-example

This repository builds kondate, the program its README describes. It is also
a worked example of adopting [glyph](https://github.com/akira-toriyama/glyph):
people and agents study its commits, pull requests and releases. glyph
computes each version and each release note from the sigils in the commit
subjects, so a wrong sigil makes a wrong release. For how glyph works, read
its README at the tag that the workflows in `.github/workflows/` pin.

## What glyph checks

Run the check and read the refusal, which says what to do. Add nothing to this
file for a rule on this list.

- The commit grammar is `glyph.toml`. Before every push, run
  `glyph lint --range origin/main..HEAD`: the pre-push hook blocks only a push
  to `main`, and changes reach `main` here through pull requests.
- Run `glyph hook install` once in each clone. The commit-msg hook then lints
  each message as you write it.
- When a pull request holds two or more commits besides merge commits, the
  squash lands its title as the subject on `main`, and the lint job judges the
  title against the grammar. Write `?` where the title's sigil goes, as in
  `:sparkles:? add the shop command`: the merge-preview job replaces the `?`
  with the highest sigil among the commits. The job also corrects a sigil
  written by hand that is not the highest.
- The lint refuses three subjects that git writes for a revert: a
  `Revert "…"` of a `^` commit, a `Revert "…"` whose quoted text does not
  begin with a subject that the grammar accepts, and the placeholder that
  `git revert --reference` writes. A revert you word yourself is an ordinary
  commit.
- The lint refuses `fixup!`, `squash!` and `amend!` commits; the commit-msg
  hook only warns about them. Run `git rebase --autosquash origin/main` before
  you push.
- `GITHUB_TOKEN="$(gh auth token)" glyph doctor` checks the repository's merge
  settings and the permissions and inputs of each workflow that calls glyph.
  It also checks that every `uses:` of glyph pins a release tag, and whether
  the hooks are current and fire.
- The release run refuses to draft a version that is not above every
  published release.

## What glyph cannot check

No tool checks these, so each is yours to get right. Add to this list when you
meet a judgment it lacks.

- **Choose the sigil as a user of kondate sees the change.** A user sees the
  commands, their flags and output, the recipe file format, and the exported
  API of every package outside `cmd/`. `~` fixes something they use, `^` adds
  something, `!` changes or removes something they rely on, and `=` changes
  none of these: documentation, tests and workflows are `=`. Take the gemoji
  code from `glyph emoji`.
- **A fix to what the same pull request added is `=`.** `~` is for a bug that
  a published release has.
- **Reverting a `^` commit is `!` when a published release offers the feature
  and someone could use it, and `^` otherwise.** The lint's refusal says how
  to list the releases that offer it.
- **When a change and its revert are commits of one pull request, drop both**
  before merging: glyph counts every commit of a pull request.
- **When one release holds a change and its revert, say so in the draft**:
  the notes list both. Write it above the draft's marker line,
  `<!-- glyph: notes written ABOVE this line survive every push; glyph rewrites everything BELOW it -->`.
- **Use `%` only to declare kondate stable at 1.0.0.** Below 1.0, a `!` steps
  the minor version and never reaches 1.0.0.
- **From 1.0.0 on, a pull request with a `!` also adds the next `/vN` to the
  module path**, and changes the imports and the README's install command to
  match. glyph does not read `go.mod`, so it cannot catch a missed one.
- **A bot's dependency update does not change the version.**
  `exclude_authors` keeps its commit out of the lint and the version, and the
  next release lists it under Dependencies. When users need the update in a
  release, write a commit with a sigil for it.
- **Merge only when the lint job is green and the merge-preview comment shows
  the version change you meant.** `main` has no required checks, so nothing
  stops a merge on red. A version you did not mean comes from a wrong sigil.
- **Follow CI's verdict over the `glyph` on your machine**, which can be
  another version than the one the workflows pin.

## Rules of this repository

- Commit only changes that belong in kondate. Probes, test runs of glyph and
  throwaway releases go to
  [glyph-livefire](https://github.com/akira-toriyama/glyph-livefire).
- Never rewrite or delete the history of `main`, a tag or a published release.
  They are the example, and the Go module proxy and checksum database keep
  every version they have fetched.
- Every change is a pull request, merged by squash.
- A commit subject is English, in the imperative mood, starts with a lowercase
  letter, ends without a period and stays within about 72 characters: it
  becomes one line of the release notes. Reasons go in the body. The lint does
  not check the length.
- Put `Co-authored-by:` trailers together at the very end of the message. The
  release notes credit their names after `with`.
- A pull request's description says in a few lines what the change does and
  why. It has no `SetLane-task:` line, which the owner's other repositories
  put at the end of a description: here the line would link to a private
  repository, and no workflow reads it.
- Pull requests that move the glyph pin or a dependency come from automation:
  merge them as they are, and never move a pin by hand.
- When the lint refuses a commit and you reword it, leave one comment on the
  pull request with the refusal and the fix: the reworded commit replaces the
  refused one in the pull request's commit list.
- Publish a release only when you are asked to:
  1. Run `gh release view <tag> --json tagName,isDraft,targetCommitish,body`,
     and check that the target is the head of `main`.
  2. Run `gh release edit <tag> --draft=false`.
  3. Run `git fetch --tags`, and check that the tag exists.
- In a draft, write only above the marker line. Leave the tag and everything
  below the marker as glyph wrote them.
- When the README links to this example's history, it links only to what does
  not change: merged pull requests, published tags and commits. It never
  states the current version, a draft or a count.
