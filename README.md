# Advent of Code 2026 — Go

    direnv allow          # or: devenv shell
    ./new-day.sh 1        # scaffold day1/ and inputs/day1/
    go run ./day1         # run against inputs/day1/input.txt
    go run ./day1 -t      # run against inputs/day1/test.txt

Shared helpers live in `utils/`. `template/` is the starting point for each day
(new-day.sh copies it and swaps in the day name).
