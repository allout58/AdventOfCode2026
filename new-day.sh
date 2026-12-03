#!/usr/bin/env bash
# Usage: ./new-day.sh <n>   — scaffolds day<n>/ and inputs/day<n>/
set -euo pipefail
cd "$(dirname "$0")"

n="${1:?usage: $0 <day number>}"
day="day$n"

if [[ -e "$day" ]]; then
	echo "$day already exists" >&2
	exit 1
fi

mkdir -p "$day" "inputs/$day"
sed "s/\"DAY\"/\"$day\"/" template/main.go > "$day/main.go"
sed "s/DAY/Day$n/g" template/main_test.go > "$day/main_test.go"
touch "inputs/$day/input.txt" "inputs/$day/test.txt"
echo "Created $day/main.go and inputs/$day/{input,test}.txt"
echo "Run with: go run ./$day      (add -t for test.txt)"
echo "Test with: go test ./$day"