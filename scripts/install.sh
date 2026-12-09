#!/usr/bin/env bash
# Installs a release built by scripts/build.sh. Run it on the VPS, as root, from the unpacked release:
#   tar xzf polynux-site.tar.gz && sudo ./polynux-site/install.sh
# Each release goes to /srv/polynux-site/releases/<date>; /srv/polynux-site/dist is a symlink switched
# atomically. If the new version does not start or answer, the previous one is put back.
set -euo pipefail

fail() { echo "install : $*" >&2; exit 1; }
[[ $(id -u) -eq 0 ]] || fail "à lancer en root (sudo ./install.sh)"
here=$(cd "$(dirname "$0")" && pwd)
for f in polynux-site polynux-site.service dist/index.html; do
  [[ -e $here/$f ]] || fail "$f manquant dans $here"
done

# INSTALL_PREFIX only exists for scripts/test-install.sh, which runs this script in a fake root.
prefix=${INSTALL_PREFIX:-}
site=$prefix/srv/polynux-site
bin=$prefix/usr/local/bin/polynux-site
envfile=$prefix/etc/polynux-site.env
unit=$prefix/etc/systemd/system/polynux-site.service
stamp=$(date +%Y%m%d-%H%M%S-%N)
install -d -m 0755 "$site" "$site/releases"

# A plain dist/ left by a manual install becomes a release, so it can serve as the rollback.
if [[ -d $site/dist && ! -L $site/dist ]]; then
  mv "$site/dist" "$site/releases/$stamp-manual"
  ln -s "releases/$stamp-manual" "$site/dist"
fi
previous=$(readlink "$site/dist" || true)

cp -r "$here/dist" "$site/releases/$stamp"
chmod -R u=rwX,go=rX "$site/releases/$stamp"

# Keep what is live now, to roll back to it.
if [[ -f $bin ]]; then cp -p "$bin" "$bin.prev"; fi
if [[ -f $envfile ]]; then cp -p "$envfile" "$envfile.prev"; fi

switch_dist() { # atomic: rename(2) of a new symlink over the old one
  ln -sfn "$1" "$site/dist.tmp"
  mv -T "$site/dist.tmp" "$site/dist"
}

install -m 0755 "$here/polynux-site" "$bin.new"
mv -f "$bin.new" "$bin"
install -m 0644 "$here/polynux-site.service" "$unit"
if [[ -f $here/polynux-site.env ]]; then
  install -m 0600 -o root -g root "$here/polynux-site.env" "$envfile"
elif [[ ! -f $envfile ]]; then
  fail "pas de polynux-site.env dans la release ni dans /etc"
fi
switch_dist "releases/$stamp"

healthy() {
  systemctl is-active --quiet polynux-site || return 1
  local addr
  addr=$(sed -nE 's/^LISTEN_ADDR="?([^"]*)"?$/\1/p' "$envfile" | tail -n1)
  addr=${addr:-127.0.0.1:8080}
  if command -v curl >/dev/null; then
    curl -fsS -o /dev/null --retry 3 --retry-connrefused --retry-delay 1 "http://$addr/" || return 1
  else
    echo "attention : curl absent, seul l'état du service est vérifié" >&2
  fi
}

rollback() {
  journalctl -u polynux-site -n 30 --no-pager >&2 || true
  if [[ -n $previous ]]; then
    echo "install : la nouvelle version ne démarre pas ou ne répond pas, retour à la précédente ($previous)" >&2
    switch_dist "$previous"
    if [[ -f $bin.prev ]]; then mv -f "$bin.prev" "$bin"; fi
    if [[ -f $envfile.prev ]]; then mv -f "$envfile.prev" "$envfile"; fi
    systemctl restart polynux-site || true
  fi
  fail "échec de l'installation (journal ci-dessus)"
}

# Every way the new version can fail to come up goes through the same rollback.
if ! { systemctl daemon-reload && systemctl enable --quiet polynux-site && systemctl restart polynux-site; }; then
  rollback
fi
sleep 1
if ! healthy; then rollback; fi

# Keep the three most recent releases; the live one is always among them.
find "$site/releases" -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | sort -r | tail -n +4 |
  while read -r old; do rm -rf "${site:?}/releases/$old"; done
rm -f "$bin.prev" "$envfile.prev"
echo "polynux-site $stamp est installé et répond."
