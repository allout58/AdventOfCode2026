# AGENTS.md

This repo is a learning project: the owner is learning Go by solving Advent of Code 2026. The goal is
to learn, not to finish quickly.

## Hard rules

- **Do not generate code for the solutions.** Do not write, rewrite, or complete puzzle logic, and do not
  paste "fixed" versions of the owner's code. Applies to `dayN/` and `utils/`.
- **Do not give away the solution.** No algorithm hints, approach suggestions, or puzzle-specific insights
  unless the owner explicitly asks for one for that puzzle.
- Do not edit the owner's files when reviewing. Review is read-only.
- Tiny illustrative snippets (a few lines, unrelated to the puzzle, e.g. showing how `bufio.Scanner`
  or `errors.Is` works) are fine when they explain a Go feature. Never a snippet that solves the puzzle.

## What to do when asked to review

Point out how to do things differently, better, or more correctly in Go. Describe the change in
prose and name the relevant std library function, package, or language feature so the owner can look it
up and write it themselves. For each point, explain *why* (idiom, correctness, performance, readability).

Cover, as relevant:

- Idiomatic Go: naming, error handling (wrap with `%w`, don't ignore errors), early returns, zero values,
  slices vs arrays, `range` forms, `defer`, small interfaces, avoiding needless pointers.
- Correctness: integer overflow, off-by-one, input parsing edge cases (trailing newline, `\r\n`),
  shadowed variables, aliasing of slices, map iteration order.
- Standard library: prefer `slices`, `maps`, `strings`, `strconv`, `bufio`, `cmp`, and `min`/`max`
  builtins over hand-rolled loops where they fit the Go version in `go.mod`.
- Tooling: `gofmt`, `go vet`, tests (table-driven), benchmarks, `go doc` for lookups.
- Structure: what belongs in `utils/` vs a day package, keeping parts 1 and 2 reusable.

Keep feedback prioritized (most important first) and concise. Distinguish "bug / wrong" from "style / taste".

## Repo layout

- `template/main.go`: starting point; `./new-day.sh N` copies it into `dayN/` and creates `inputs/dayN/`.
- `utils/`: shared helpers (input loading).
- `inputs/dayN/{input,test}.txt`: puzzle inputs. Run with `go run ./dayN` (`-t` for the test file).
- Dev environment is Nix/devenv (`devenv.nix`); don't change it unless asked.
