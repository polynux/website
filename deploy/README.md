# Déploiement de polynux.dev

Un seul binaire Go (`polynux-site`) sert le site statique Astro, reçoit le
formulaire de contact (`POST /api/contact`) et tient un journal de visites
sans cookie ni JavaScript. Il écoute sur `127.0.0.1:8080`, derrière le
reverse proxy existant.

## Configuration

Toute la configuration tient dans un fichier, `polynux.env`, à la racine du
dépôt (ignoré par git, il contient les secrets). Le modèle commenté est
`polynux.env.example` :

- **site** (intégré au build, public) : clé de site Turnstile, Plausible,
  informations des mentions légales (`PUBLIC_LEGAL_*`) ;
- **serveur** (copié dans `/etc/polynux-site.env` sur le VPS) : secret
  Turnstile, SMTP Proton, destinataire, statistiques ;
- **déploiement** : hôte, port et utilisateur SSH du VPS, architecture.

```sh
cp polynux.env.example polynux.env && chmod 600 polynux.env   # puis remplir
```

## Vérifier

```sh
pnpm check     # Prettier, astro check, gofmt, go vet, tests Go, syntaxe des scripts
```

## Construire

```sh
scripts/build.sh            # lit polynux.env, produit release/polynux-site.tar.gz
```

Le script vérifie d'abord que la configuration est cohérente (clé de site
Turnstile sans secret, ou l'inverse, etc.), lance `pnpm check`, construit le
site et le binaire Linux, puis range dans la release le binaire, `dist/`,
l'unité systemd, `install.sh` et le fichier d'environnement du serveur (mode
0600). Il refuse de produire une release tant que les mentions légales sont
incomplètes ; `ALLOW_INCOMPLETE_LEGAL=1` passe outre, `SKIP_CHECK=1` saute les
vérifications. La release contient les secrets du serveur : ne la partagez pas.

## Déployer

```sh
scripts/deploy.sh           # construit, envoie et installe sur le VPS (DEPLOY_* de polynux.env)
SKIP_BUILD=1 scripts/deploy.sh   # renvoie la dernière release sans reconstruire
```

`deploy.sh` envoie l'archive dans un dossier temporaire privé du VPS, puis
lance `sudo ./polynux-site/install.sh` (votre mot de passe sudo est demandé)
et efface le dossier. `install.sh` peut aussi se lancer à la main sur le VPS :

```sh
tar xzf polynux-site.tar.gz && sudo ./polynux-site/install.sh
```

Chaque version du site est copiée dans `/srv/polynux-site/releases/<date>`, et
`/srv/polynux-site/dist` est un lien symbolique basculé d'un seul coup vers la
nouvelle. Le script installe aussi le binaire, l'unité et `/etc/polynux-site.env`,
redémarre le service et vérifie qu'il répond. Sinon, il remet la version
précédente (site, binaire et configuration) et s'arrête en erreur. Les trois
versions les plus récentes sont gardées. systemd crée lui-même `/var/lib/polynux-site` (`StateDirectory`),
où sont rangés les messages du formulaire et les statistiques.

```sh
journalctl -u polynux-site -f        # journaux du service
```

## Reverse proxy (Caddy)

polynux.dev passe par le proxy de Cloudflare : Caddy reçoit donc les requêtes
des serveurs de Cloudflare, pas des visiteurs. Pour que le binaire voie la
vraie IP (limite de 5 envois par IP, comptage des visiteurs), Caddy doit faire
confiance à Cloudflare, et à lui seul, pour l'en-tête `CF-Connecting-IP` :

```caddy
{
	servers {
		# Plages de Cloudflare : https://www.cloudflare.com/ips/ (à revoir de temps en temps)
		trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
		client_ip_headers CF-Connecting-IP
	}
}

polynux.dev {
	reverse_proxy 127.0.0.1:8080 {
		header_up X-Real-IP {client_ip}
	}
}
www.polynux.dev {
	redir https://polynux.dev{uri} permanent
}
```

`{client_ip}` vaut `CF-Connecting-IP` seulement quand la requête vient d'une
plage de Cloudflare ; sinon (accès direct au VPS), c'est l'adresse de la
connexion, et un en-tête forgé est ignoré. Avec `TRUST_PROXY=1` (valeur par
défaut de `polynux.env`), le binaire lit uniquement `X-Real-IP`, que Caddy
remplace toujours ; il ne lit jamais `X-Forwarded-For`, dont le premier
élément vient du visiteur quand Cloudflare est devant. La ligne `header_up`
est indispensable : sans elle, Caddy transmet tel quel un `X-Real-IP` envoyé
par le visiteur, qui choisirait alors son IP (et contournerait la limite
d'envois). Ne mettez pas `TRUST_PROXY=1` si le binaire est exposé directement.

Le bloc global `servers` s'applique à tous les sites de ce Caddy : leurs
journaux verront aussi la vraie IP des visiteurs passant par Cloudflare.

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
sudo polynux-site stats -days 30 -data /var/lib/polynux-site
```

Affiche pages vues, visiteurs uniques (comptés par jour), pages et sites
référents les plus fréquents, répartition FR/EN et mobile/ordinateur. Les
fichiers bruts sont dans `/var/lib/polynux-site/analytics/AAAA-MM-JJ.jsonl`.
Ils ne contiennent ni IP ni identifiant stable : l'empreinte visiteur utilise
un sel aléatoire gardé en mémoire et changé à minuit UTC. Les robots et les
navigateurs qui envoient `DNT: 1` ou `Sec-GPC: 1` ne sont pas comptés.
`ANALYTICS=off` désactive le journal.

## Tester en local

`pnpm dev` et `pnpm preview` ne servent que le site Astro : le formulaire y
échoue toujours, faute d'API. Pour tout tester comme sur le VPS (site servi par
le binaire Go, formulaire, captcha, statistiques) :

```sh
pnpm serve                       # http://127.0.0.1:8080/
PORT=8090 pnpm serve             # autre port
TURNSTILE=fail pnpm serve        # captcha toujours refusé (tester le message d'erreur)
TURNSTILE=off pnpm serve         # sans captcha
SEND_MAIL=1 pnpm serve           # envoie vraiment le mail avec le SMTP de polynux.env
```

Le script lit `polynux.env` s'il existe (mentions légales, SMTP), construit le
site et le binaire, puis lance le serveur. Par défaut, il utilise les clés de
test de Cloudflare (captcha toujours accepté, mais vraiment vérifié auprès de
Cloudflare), n'envoie aucun mail et ne charge pas Plausible. Les demandes
arrivent dans `data/contact/`, les statistiques dans `data/analytics/`
(`server/polynux-site stats -data data`) ; `data/` est ignoré par git.

Tests : `pnpm check`.

## Tester des palettes de couleurs

`pnpm dev` affiche en bas à gauche un sélecteur de palettes : la palette
actuelle (« Signal ») et des variantes, en clair et en sombre, appliquées au
vrai site. Le choix est gardé d'une page à l'autre et visible dans l'URL
(`?palette=encre`), pour partager un lien. Avec le binaire Go :
`PUBLIC_PALETTE_LAB=1 pnpm serve`. Une release n'embarque jamais le sélecteur
(`build.sh` retire la variable).

Les palettes sont dans `src/styles/palettes.ts` : une dizaine de couleurs de
base par thème, le reste (couches et tranches de la coupe) en est dérivé.
`pnpm check` vérifie le contraste AA de chaque palette. Pour adopter une
palette, recopier ses valeurs dans `global.css` et changer `LIVE` dans
`palettes.ts` (`pnpm check` compare l'entrée `LIVE` à `global.css`).

## À faire

- La CSP autorise encore `'unsafe-inline'` pour les scripts et styles
  générés par Astro ; à remplacer par des empreintes (hashes) quand le site
  sera stabilisé.
