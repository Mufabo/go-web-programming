#!/usr/bin/env bash
# Check that every exercise template is well-formed:
#   - gofmt reports no unformatted files
#   - go vet passes
#   - every package and its tests compile
# The tests themselves are NOT run: the templates are unfinished on purpose,
# so their tests fail until the exercise has been solved.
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

echo "All exercise templates are formatted, vetted and compile."
