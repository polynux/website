#!/usr/bin/env bash
# The one command that checks everything: formatting, types, Go vet and tests, script syntax.
# Run it with `pnpm check`.
set -euo pipefail
cd "$(dirname "$0")/.."

echo "==> Format (Prettier)"
pnpm exec prettier --check .

echo "==> Types (astro check)"
pnpm exec astro check

echo "==> Palettes (contraste, cohérence avec global.css)"
node scripts/check-palettes.ts

echo "==> Go (gofmt, vet, tests)"
(
  cd server
  unformatted=$(gofmt -l .)
  if [[ -n $unformatted ]]; then
    echo "gofmt : fichiers à formater : $unformatted" >&2
    exit 1
  fi
  go vet ./...
  go test -race -count=1 ./...
)

echo "==> Scripts (bash -n, shellcheck si présent)"
for s in scripts/*.sh; do bash -n "$s"; done
if command -v shellcheck >/dev/null; then shellcheck scripts/*.sh; fi

echo "==> Installation (test en faux root)"
bash scripts/test-install.sh

echo "Tout est bon."
