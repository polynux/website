# Déploiement de polynux.dev

Un seul binaire Go (`polynux-site`) sert le site statique Astro, reçoit le
formulaire de contact (`POST /api/contact`) et tient un journal de visites
sans cookie ni JavaScript. Il écoute sur `127.0.0.1:8080`, derrière le
reverse proxy existant.

## Construire

Sur la machine de développement, à la racine du dépôt :

```sh
pnpm install && pnpm build          # produit dist/
cd server && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../polynux-site .
```

Les variables publiques Astro (`PUBLIC_TURNSTILE_SITEKEY`,
`PUBLIC_PLAUSIBLE_SRC`, `PUBLIC_PLAUSIBLE_DOMAIN`) se passent au moment de
`pnpm build`.

## Installer sur le VPS

```sh
# une seule fois : créer le dossier du site, à votre nom pour que rsync puisse y écrire
ssh vps 'sudo install -d -o "$USER" -m 0755 /srv/polynux-site'

scp polynux-site deploy/polynux-site.service deploy/polynux-site.env.example vps:/tmp/
rsync -a --delete --mkpath dist/ vps:/srv/polynux-site/dist/

# sur le VPS, en root
install -m 0755 /tmp/polynux-site /usr/local/bin/polynux-site
install -m 0644 /tmp/polynux-site.service /etc/systemd/system/polynux-site.service
install -m 0600 /tmp/polynux-site.env.example /etc/polynux-site.env   # puis remplir les secrets
systemctl daemon-reload
systemctl enable --now polynux-site
journalctl -u polynux-site -f                                          # journaux
```

systemd crée lui-même `/var/lib/polynux-site` (`StateDirectory`), où sont rangés
les messages du formulaire et les statistiques.

Pour une mise à jour : recopier `dist/` et/ou le binaire, puis
`systemctl restart polynux-site`.

## Reverse proxy (Caddy)

```caddy
polynux.dev {
	reverse_proxy 127.0.0.1:8080
}
www.polynux.dev {
	redir https://polynux.dev{uri} permanent
}
```

Avec `TRUST_PROXY=1` dans `/etc/polynux-site.env`, l'IP du visiteur est lue
dans le premier `X-Forwarded-For`. Caddy remplace cet en-tête par l'IP réelle
du client (il ignore celui envoyé par le client), donc il n'est pas falsifiable.
Ne mettez pas `TRUST_PROXY=1` si le binaire est exposé directement.

## Demandes de contact

Chaque demande est enregistrée **avant** l'envoi du mail, dans
`/var/lib/polynux-site/contact/AAAAMMJJ-HHMMSS-xxxxxxxx.json` (mode 0600).
Le champ `mail_sent` indique si le mail est parti ; sinon `mail_error` donne la
raison. Une demande n'est donc jamais perdue, même si Proton est indisponible.

```sh
ls -l /var/lib/polynux-site/contact/
grep -l '"mail_sent": false' /var/lib/polynux-site/contact/*.json   # mails non envoyés
```

## Statistiques

```sh
polynux-site stats -days 30 -data /var/lib/polynux-site
```

Affiche pages vues, visiteurs uniques (comptés par jour), pages et sites
référents les plus fréquents, répartition FR/EN et mobile/ordinateur. Les
fichiers bruts sont dans `/var/lib/polynux-site/analytics/AAAA-MM-JJ.jsonl`.
Ils ne contiennent ni IP ni identifiant stable : l'empreinte visiteur utilise
un sel aléatoire gardé en mémoire et changé à minuit UTC. Les robots et les
navigateurs qui envoient `DNT: 1` ou `Sec-GPC: 1` ne sont pas comptés.
`ANALYTICS=off` désactive le journal.

## Tester en local (mode dev)

Sans `SMTP_USER` ni `TURNSTILE_SECRET`, le serveur enregistre les demandes
sans envoyer de mail et sans vérifier le captcha (un avertissement s'affiche
au démarrage).

```sh
pnpm build
cd server && DIST_DIR=../dist DATA_DIR=/tmp/polynux-data go run .
# dans un autre terminal
curl -i -H 'Accept: application/json' \
  -d name=Test -d email=test@example.fr -d message='Un message de test.' \
  http://127.0.0.1:8080/api/contact
ls /tmp/polynux-data/contact/
```

Tests : `cd server && go vet ./... && go test -race ./...`.

## À faire

- La CSP autorise encore `'unsafe-inline'` pour les scripts et styles
  générés par Astro ; à remplacer par des empreintes (hashes) quand le site
  sera stabilisé.
