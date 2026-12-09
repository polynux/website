#!/usr/bin/env bash
# Exercises scripts/install.sh in a throwaway fake root (unshare -r), with systemctl, journalctl and
# curl replaced by stubs: first install, update, failed update rolled back, pruning to three releases.
set -euo pipefail
cd "$(dirname "$0")/.."
if ! unshare -r true 2>/dev/null; then
  echo "test-install : unshare -r indisponible, test sauté" >&2
  exit 0
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root=$work/root
mkdir -p "$root/usr/local/bin" "$root/etc/systemd/system" "$work/stubs"

# Stubs: systemctl succeeds unless restarting with $work/restart-fails present; curl succeeds unless
# $work/curl-fails exists.
printf '#!/bin/sh\n[ "$1" = restart ] && [ -e "%s/restart-fails" ] && exit 1\nexit 0\n' "$work" >"$work/stubs/systemctl"
printf '#!/bin/sh\nexit 0\n' >"$work/stubs/journalctl"
printf '#!/bin/sh\n[ -e "%s/curl-fails" ] && exit 7\nexit 0\n' "$work" >"$work/stubs/curl"
printf '#!/bin/sh\nexit 0\n' >"$work/stubs/sleep"
chmod +x "$work"/stubs/*

release() { # $1 = version label, written into the fake binary and the page
  local dir=$work/rel-$1/polynux-site
  mkdir -p "$dir/dist"
  echo "page $1" >"$dir/dist/index.html"
  printf '#!/bin/sh\necho %s\n' "$1" >"$dir/polynux-site"
  echo "[Unit]" >"$dir/polynux-site.service"
  echo "LISTEN_ADDR=\"127.0.0.1:8080\"" >"$dir/polynux-site.env"
  cp scripts/install.sh "$dir/"
}
run() { # $1 = version label
  INSTALL_PREFIX=$root PATH="$work/stubs:$PATH" unshare -r bash "$work/rel-$1/polynux-site/install.sh" >/dev/null 2>&1
}
live_page() { cat "$root/srv/polynux-site/dist/index.html"; }
live_bin() { sh "$root/usr/local/bin/polynux-site"; }
check() { [[ $2 == "$3" ]] || { echo "test-install : $1 : attendu « $3 », obtenu « $2 »" >&2; exit 1; }; }

for v in v1 v2 v3 v4 v5 v6; do release "$v"; done

run v1
check "premier site" "$(live_page)" "page v1"
check "premier binaire" "$(live_bin)" "v1"
[[ -L $root/srv/polynux-site/dist ]] || { echo "test-install : dist n'est pas un lien" >&2; exit 1; }
check "mode du fichier env" "$(stat -c %a "$root/etc/polynux-site.env")" "600"

run v2
check "mise à jour du site" "$(live_page)" "page v2"
check "mise à jour du binaire" "$(live_bin)" "v2"

touch "$work/curl-fails"
if run v3; then echo "test-install : une version qui ne répond pas doit échouer" >&2; exit 1; fi
check "retour arrière du site" "$(live_page)" "page v2"
check "retour arrière du binaire" "$(live_bin)" "v2"
rm "$work/curl-fails"

touch "$work/restart-fails"
if run v6; then echo "test-install : un redémarrage en échec doit échouer" >&2; exit 1; fi
check "retour arrière après redémarrage raté (site)" "$(live_page)" "page v2"
check "retour arrière après redémarrage raté (binaire)" "$(live_bin)" "v2"
rm "$work/restart-fails"

run v4
run v5
check "dernière version" "$(live_page)" "page v5"
check "versions gardées" "$(find "$root/srv/polynux-site/releases" -mindepth 1 -maxdepth 1 | wc -l)" "3"

echo "test-install : ok (installation, mise à jour, retours arrière, nettoyage)"
