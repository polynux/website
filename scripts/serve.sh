#!/usr/bin/env bash
# Runs the whole site locally as on the VPS: Astro build served by the Go binary, with the contact API.
# Usage: scripts/serve.sh [config]   (default config: polynux.env if present, else none)
#   PORT=8080          listening port (127.0.0.1 only)
#   TURNSTILE=test     Cloudflare test keys, always pass (default); fail = always refused; off = no captcha
#   SEND_MAIL=1        really send the mail with the SMTP settings of the config (default: stored only)
# Requests land in data/contact/, statistics in data/analytics/ (both git-ignored).
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
fail() { echo "serve : $*" >&2; exit 1; }

config=${1:-polynux.env}
if [[ -f $config ]]; then
  set -a
  # shellcheck source=/dev/null
  source "$config"
  set +a
elif [[ -n ${1:-} ]]; then
  fail "configuration introuvable : $config"
fi

# Local run: no Plausible (it would count your own visits), no proxy in front.
unset PUBLIC_PLAUSIBLE_SRC PUBLIC_PLAUSIBLE_DOMAIN PLAUSIBLE_ORIGIN
export TRUST_PROXY=0

# Cloudflare's documented test keys: https://developers.cloudflare.com/turnstile/troubleshooting/testing/
case ${TURNSTILE:-test} in
  test) export PUBLIC_TURNSTILE_SITEKEY=1x00000000000000000000AA TURNSTILE_SECRET=1x0000000000000000000000000000000AA ;;
  fail) export PUBLIC_TURNSTILE_SITEKEY=1x00000000000000000000AA TURNSTILE_SECRET=2x0000000000000000000000000000000AA ;;
  off) unset PUBLIC_TURNSTILE_SITEKEY TURNSTILE_SECRET ;;
  *) fail "TURNSTILE doit valoir test, fail ou off" ;;
esac

if [[ ${SEND_MAIL:-} == 1 ]]; then
  [[ -n ${SMTP_USER:-} && -n ${SMTP_PASS:-} ]] || fail "SEND_MAIL=1 demande SMTP_USER et SMTP_PASS dans $config"
else
  unset SMTP_USER SMTP_PASS
fi

port=${PORT:-8080}
export LISTEN_ADDR=127.0.0.1:$port DIST_DIR=$root/dist DATA_DIR=$root/data

pnpm build
(cd server && go build -o polynux-site .)

echo
echo "Site : http://127.0.0.1:$port/   (Ctrl+C pour arrêter)"
echo "Captcha : ${TURNSTILE:-test} ; mail : $([[ ${SEND_MAIL:-} == 1 ]] && echo "envoyé à ${MAIL_TO:-contact@polynux.dev}" || echo "non envoyé")"
echo "Demandes : $DATA_DIR/contact/   statistiques : server/polynux-site stats -data $DATA_DIR"
echo
exec server/polynux-site
