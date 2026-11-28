#!/usr/bin/env bash
# Build the book as an EPUB with pandoc.
#   bash scripts/build-epub.sh            -> dist/go-web-programming.epub
#   VERSION=v1.2.0 bash scripts/build-epub.sh
set -euo pipefail

cd "$(dirname "$0")/.."

# Without VERSION, the commit is described by the nearest version tag, for
# example v1.0.0-3-g1a2b3c4, or by its hash alone when there is no such tag.
# Only v* tags count: the rolling "latest" tag of the workflow is not a version.
VERSION="${VERSION:-$(git describe --tags --match 'v*' --always 2>/dev/null || echo dev)}"
OUT_DIR="dist"
OUT="$OUT_DIR/go-web-programming.epub"
mkdir -p "$OUT_DIR"

# Chapters are concatenated in file-name order: 00-preface.md, 01-..., 07-...
mapfile -t CHAPTERS < <(ls chapters/*.md | sort)

pandoc \
  --from=markdown+smart+pipe_tables+fenced_code_attributes \
  --to=epub3 \
  --metadata-file=book/metadata.yaml \
  --metadata="date:$(date +%Y-%m-%d)" \
  --metadata="subtitle:Version ${VERSION}" \
  --css=book/epub.css \
  --toc --toc-depth=2 \
  --split-level=1 \
  --highlight-style=tango \
  --resource-path=.:chapters:book \
  --output="$OUT" \
  "${CHAPTERS[@]}"

echo "Wrote $OUT ($(du -h "$OUT" | cut -f1))"
