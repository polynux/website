#!/usr/bin/env bash
# Installs a release built by scripts/build.sh. Run it on the VPS, as root, from the unpacked release:
#   tar xzf polynux-site.tar.gz && sudo ./polynux-site/install.sh
set -euo pipefail

fail() { echo "install : $*" >&2; exit 1; }
[[ $(id -u) -eq 0 ]] || fail "à lancer en root (sudo ./install.sh)"
here=$(cd "$(dirname "$0")" && pwd)
for f in polynux-site polynux-site.service dist/index.html; do
  [[ -e $here/$f ]] || fail "$f manquant dans $here"
done

site=/srv/polynux-site
install -d -m 0755 "$site"

# The new site is copied next to the live one, then swapped in, so visitors never see a half-copied dist.
rm -rf "$site/dist.new" "$site/dist.old"
cp -r "$here/dist" "$site/dist.new"
chmod -R u=rwX,go=rX "$site/dist.new"
if [[ -d $site/dist ]]; then mv "$site/dist" "$site/dist.old"; fi
mv "$site/dist.new" "$site/dist"
rm -rf "$site/dist.old"

install -m 0755 "$here/polynux-site" /usr/local/bin/polynux-site.new
mv -f /usr/local/bin/polynux-site.new /usr/local/bin/polynux-site
install -m 0644 "$here/polynux-site.service" /etc/systemd/system/polynux-site.service
if [[ -f $here/polynux-site.env ]]; then
  install -m 0600 -o root -g root "$here/polynux-site.env" /etc/polynux-site.env
elif [[ ! -f /etc/polynux-site.env ]]; then
  fail "pas de polynux-site.env dans la release ni dans /etc"
fi

systemctl daemon-reload
systemctl enable --quiet polynux-site
systemctl restart polynux-site
sleep 1
if ! systemctl is-active --quiet polynux-site; then
  journalctl -u polynux-site -n 30 --no-pager >&2
  fail "le service ne démarre pas (journal ci-dessus)"
fi

addr=$(sed -nE 's/^LISTEN_ADDR="?([^"]*)"?$/\1/p' /etc/polynux-site.env | tail -n1)
addr=${addr:-127.0.0.1:8080}
if command -v curl >/dev/null && curl -fsS -o /dev/null "http://$addr/"; then
  echo "polynux-site est installé et répond sur $addr"
else
  echo "polynux-site est installé (service actif ; vérification HTTP non faite)"
fi
