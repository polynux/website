#!/usr/bin/env bash
# Builds the site and the server into release/polynux-site.tar.gz, ready for install.sh on the VPS.
# Usage: scripts/build.sh [config]   (default config: polynux.env at the repo root)
# SKIP_CHECK=1 skips `pnpm check`; ALLOW_INCOMPLETE_LEGAL=1 ships a legal notice with blanks.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
fail() { echo "build : $*" >&2; exit 1; }

config=${1:-polynux.env}
[[ -f $config ]] || fail "configuration introuvable : $config (copiez polynux.env.example en polynux.env)"
config=$(realpath "$config")
if [[ $(stat -c %a "$config") != [0-7]00 ]]; then
  echo "attention : $config est lisible par d'autres utilisateurs ; chmod 600 $config" >&2
fi
set -a
# shellcheck source=/dev/null
source "$config"
set +a

# Settings that must agree, checked before anything is built.
if [[ -n ${PUBLIC_TURNSTILE_SITEKEY:-} && -z ${TURNSTILE_SECRET:-} ]]; then
  fail "PUBLIC_TURNSTILE_SITEKEY est défini mais pas TURNSTILE_SECRET"
fi
if [[ -z ${PUBLIC_TURNSTILE_SITEKEY:-} && -n ${TURNSTILE_SECRET:-} ]]; then
  fail "TURNSTILE_SECRET est défini mais pas PUBLIC_TURNSTILE_SITEKEY : le formulaire serait toujours refusé"
fi
if [[ -n ${PUBLIC_PLAUSIBLE_SRC:-} && -z ${PUBLIC_PLAUSIBLE_DOMAIN:-} ]]; then
  fail "PUBLIC_PLAUSIBLE_SRC est défini mais pas PUBLIC_PLAUSIBLE_DOMAIN"
fi
if [[ -n ${PUBLIC_PLAUSIBLE_SRC:-} && -z ${PLAUSIBLE_ORIGIN:-} ]]; then
  [[ $PUBLIC_PLAUSIBLE_SRC =~ ^(https?://[^/]+)/ ]] || fail "PUBLIC_PLAUSIBLE_SRC doit être une URL complète (https://…/script.js)"
  PLAUSIBLE_ORIGIN=${BASH_REMATCH[1]}
fi
if [[ -n ${SMTP_USER:-} && -z ${SMTP_PASS:-} ]]; then
  fail "SMTP_USER est défini mais pas SMTP_PASS"
fi

# Server settings only: the deploy and build keys never reach the VPS.
emit() {
  local key=$1 value=$2
  [[ $value != *$'\n'* ]] || fail "$key contient un retour à la ligne"
  value=${value//\\/\\\\}
  value=${value//\"/\\\"}
  printf '%s="%s"\n' "$key" "$value"
}
server_env=$(
  echo "# Généré par scripts/build.sh depuis $(basename "$config"). Ne pas modifier à la main sur le VPS."
  emit LISTEN_ADDR "${LISTEN_ADDR:-127.0.0.1:8080}"
  emit DIST_DIR /srv/polynux-site/dist
  emit DATA_DIR /var/lib/polynux-site
  for key in TRUST_PROXY TURNSTILE_SECRET SMTP_HOST SMTP_PORT SMTP_USER SMTP_PASS MAIL_FROM MAIL_TO ANALYTICS PLAUSIBLE_ORIGIN; do
    emit "$key" "${!key:-}"
  done
)
# The server secrets are in $server_env now; keep them out of the environment of pnpm and its
# dependencies' install scripts.
unset TURNSTILE_SECRET SMTP_USER SMTP_PASS
# The palette lab is a local tool; a release never carries it.
export PUBLIC_PALETTE_LAB= # empty, so a .env file cannot turn it back on

echo "==> Dépendances"
pnpm install --frozen-lockfile --config.confirmModulesPurge=false
if [[ ${SKIP_CHECK:-0} != 1 ]]; then
  echo "==> Vérifications"
  pnpm run check
fi

echo "==> Site (Astro)"
pnpm build
if grep -rqs 'palette-lab' dist; then
  fail "le sélecteur de palettes s'est retrouvé dans dist/ : une release ne doit jamais l'embarquer"
fi
if grep -rqs 'data-legal-todo' dist; then
  if [[ ${ALLOW_INCOMPLETE_LEGAL:-0} == 1 ]]; then
    echo "attention : mentions légales incomplètes (ALLOW_INCOMPLETE_LEGAL=1)" >&2
  else
    fail "mentions légales incomplètes : remplissez les PUBLIC_LEGAL_* dans $config (ou ALLOW_INCOMPLETE_LEGAL=1)"
  fi
fi

echo "==> Serveur (Go)"
stage=$(mktemp -d "$root/release.XXXXXX")
trap 'rm -rf "$stage"' EXIT
out=$stage/polynux-site
mkdir -p "$out"
(cd server && CGO_ENABLED=0 GOOS=linux GOARCH=${DEPLOY_GOARCH:-amd64} go build -trimpath -ldflags="-s -w" -o "$out/polynux-site" .)
cp -r dist "$out/dist"
cp deploy/polynux-site.service scripts/install.sh "$out/"

(
  umask 077
  printf '%s\n' "$server_env" >"$stage/polynux-site/polynux-site.env"
  tar -C "$stage" -czf "$stage/polynux-site.tar.gz" polynux-site
)
# The previous release is replaced only now that the new one is complete.
rm -rf release
mv "$stage" release
trap - EXIT

echo "==> Release : release/polynux-site.tar.gz (contient les secrets du serveur, ne pas la partager)"
