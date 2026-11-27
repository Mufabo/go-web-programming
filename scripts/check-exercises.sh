#!/usr/bin/env bash
# Check that every exercise template is well-formed:
#   - gofmt reports no unformatted files
#   - go vet passes
#   - every package and its tests compile
#   - the tests of the complete example applications pass
# The tests of the exercise templates are NOT run: the templates are
# unfinished on purpose, so their tests fail until the exercise is solved.
set -euo pipefail

cd "$(dirname "$0")/../exercises"

unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then
  echo "These files need gofmt:"
  echo "$unformatted"
  exit 1
fi

go vet ./...
# -run '^$' matches no test, so this compiles every test binary without running it.
go test -count=1 -run '^$' ./... > /dev/null

# Complete example applications, which are not exercises: their tests must pass.
complete_examples=(
  ./part03/03_00_BankSystem
)
go test -count=1 "${complete_examples[@]}"

echo "All exercise templates are formatted, vetted and compile, and the complete examples pass their tests."
