#!/usr/bin/env bash
# Builds, uploads and installs on the VPS in one go, using the DEPLOY_* settings of the config.
# Usage: scripts/deploy.sh [config]   (SKIP_BUILD=1 reuses release/polynux-site.tar.gz)
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
config=${1:-polynux.env}
[[ -f $config ]] || { echo "deploy : configuration introuvable : $config" >&2; exit 1; }
config=$(realpath "$config")
set -a
# shellcheck source=/dev/null
source "$config"
set +a
: "${DEPLOY_HOST:?DEPLOY_HOST manquant dans la configuration}"
target="${DEPLOY_USER:+$DEPLOY_USER@}$DEPLOY_HOST"
port=${DEPLOY_PORT:-22}

if [[ ${SKIP_BUILD:-0} != 1 ]]; then scripts/build.sh "$config"; fi
[[ -f release/polynux-site.tar.gz ]] || { echo "deploy : release/polynux-site.tar.gz absent" >&2; exit 1; }

# A private temporary directory on the VPS (mktemp -d is mode 0700). The archive holds the server
# secrets, so the directory is removed on every exit path, including a failed upload.
remote=$(ssh -p "$port" "$target" 'mktemp -d')
cleanup() { ssh -p "$port" "$target" "rm -rf '$remote'" >/dev/null 2>&1 || true; }
trap cleanup EXIT
scp -P "$port" release/polynux-site.tar.gz "$target:$remote/"
ssh -t -p "$port" "$target" "cd '$remote' && tar xzf polynux-site.tar.gz && sudo ./polynux-site/install.sh"
