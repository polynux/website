// French dictionary: the reference shape. en.ts must provide the same keys.
//   = non-breaking space (French typography before : ? ;).

export const fr = {
  meta: {
    title: "Polynux Développement — Je reprends, sécurise et entretiens votre site",
    description:
      "Polynux Développement, Guillaume Dorce : reprise, sécurisation et entretien de sites WordPress, PrestaShop ou sur mesure. Hébergement, domaine, e-mails, sauvegardes.",
    ogLocale: "fr_FR",
  },
  skip: "Aller au contenu",
  wordmark: "Polynux Développement",
  langLabel: "Langue / Language",
  themeLabel: "Thème sombre",

  intro: {
    dialogTitle: "Avertissement",
    dialogLine1: "Ce site n’est plus entretenu depuis 2011.",
    dialogLine2: "Voulez-vous le moderniser ?",
    ok: "OK",
    modernise: "Le moderniser",
    marquee: "★ Bienvenue sur le site de Guillaume !! ★ Bonne visite ★ Bienvenue sur le site de Guillaume !! ★",
    nav: ["Accueil", "Mes services", "Mes réalisations", "Contact", "Livre d’or"],
    wordart: "Je fais des sites internet !!!",
    p1Before: "Création, reprise et maintenance de sites internet. Cliquez ",
    p1Link: "ici",
    p1After: " pour m’envoyer un e-mail.",
    badge: "NOUVEAU",
    p2: " Site optimisé pour Internet Explorer 6, résolution 800×600.",
    counter: "Vous êtes le visiteur n° ",
    updated: "Dernière mise à jour : 14/03/2011",
    rangeLabel: "Comparer ce site avant et après entretien",
    skip: "Passer l’intro",
    toastA: "Modernisé.",
    toastB: "Maintenant, je l’entretiens.",
    toastC: "Tirez la poignée pour revoir 2011.",
    toastO: "Tirez la poignée pour le moderniser vous-même.",
  },

  h1: "Je modernise et j’entretiens votre site. Et tout ce qui est dessous.",
  sub: "Je reprends les sites cassés ou abandonnés, sur WordPress, PrestaShop ou sur mesure, avec l’hébergement, le nom de domaine, les e-mails et les sauvegardes. Une seule personne, de bout en bout.",
  casesH: "Où en est votre site ?",
  doorsLabel: "Votre situation",
  doors: {
    casse: "Il est cassé",
    abandonne: "Il est abandonné",
    nexiste: "Il n'existe pas encore",
  },
  caseIdle: "Choisissez votre situation : je vous dis ce que je fais et combien ça coûte pour commencer.",
  cases: {
    casse: {
      text: "C'est cassé : je répare. Diagnostic puis dépannage au temps passé.",
      price: "Dépannage : 60 €/h.",
      cta: "Pré-remplir le message",
      msg: "Bonjour, mon site est cassé : voici ce que je vois…\nAdresse du site : \nCe qui ne marche plus : ",
    },
    abandonne: {
      text: "C'est abandonné : je le reprends. Je commence par un audit, puis je remets à jour et j'entretiens chaque mois.",
      price: "Audit dès 150 €, entretien dès 40 €/mois.",
      cta: "Pré-remplir le message",
      msg: "Bonjour, mon site est abandonné par mon ancien prestataire.\nAdresse du site : \nCe que je sais : ",
    },
    nexiste: {
      text: "Il n'existe pas encore : on le construit. Devis d'abord, puis un site neuf ou sur mesure.",
      price: "Site neuf ou sur mesure sur devis, 400 €/jour.",
      cta: "Pré-remplir le message",
      msg: "Bonjour, je n'ai pas encore de site.\nMon activité : \nCe qu'il me faut (présentation, boutique, prise de contact) : ",
    },
  },
  heroPrices: "Dépannage 60 €/h · Audit dès 150 € · Entretien dès 40 €/mois",
  cta: "Me parler de votre site",
  agencyQ: "Vous êtes une agence ou un recruteur ?",
  agencyLink: "Voir la fiche technique",

  coupeTitle: "Votre site, vu en coupe",
  layersLabel: "Les cinq couches de votre site",
  layers: [
    { name: "La page", desc: "Ce que vos clients voient : textes, images, boutique, formulaires." },
    { name: "Le code", desc: "WordPress, PrestaShop ou sur mesure, extensions et modules à jour." },
    {
      name: "L'hébergement",
      desc: "Choisi avec vous, configuré par moi. Je ne suis pas un hébergeur : je règle ça avec vous.",
    },
    { name: "Le domaine et les e-mails", desc: "Nom de domaine, DNS, certificat, adresses e-mail." },
    { name: "Les sauvegardes", desc: "Chiffrées, hors site, et testées." },
  ],
  coupeEnd: "Cinq couches. Une seule personne.",
  coupeEnd2: "Je m’occupe de tout.",

  servH: "Ce que je fais",
  servLede:
    "Des prix de départ, affichés. Chaque site est différent : je vous envoie un devis après un premier échange.",
  services: [
    {
      t: "Audit",
      d: "Sécurité, versions, mobile, référencement, cookies et RGPD : un état des lieux clair, en français.",
      p: "dès 150 €",
    },
    {
      t: "Dépannage",
      d: "Paiement qui bloque, page blanche, formulaire muet : je trouve la cause et je corrige.",
      p: "60 € de l’heure",
    },
    {
      t: "Entretien mensuel",
      d: "Mises à jour, sauvegardes, surveillance et petites évolutions, chaque mois.",
      p: "dès 40 € / mois",
    },
    {
      t: "Site neuf ou sur mesure",
      d: "Site vitrine, boutique, module PrestaShop, extension WordPress, application Laravel.",
      p: "sur devis, 400 € / jour",
    },
    {
      t: "Hébergement",
      d: "On choisit l’hébergeur ensemble, je configure le compte, le domaine, le DNS et les e-mails.",
      p: "à la mise en place",
    },
    {
      t: "Migrations",
      d: "PrestaShop 1.6 vers 8, nouvelle version de PHP, changement d’hébergeur, sans casse.",
      p: "sur devis",
    },
  ],
  tva: "TVA non applicable, art. 293 B du CGI.",
  learn: "Un logiciel que je n'ai jamais utilisé ? Je m'y mets.",

  chH: "Ce qui change quand je m’en occupe",
  chL: "Ce que je trouve le plus souvent en reprenant un site, et ce que j’en fais.",
  fixes: [
    { a: "Logiciel jamais mis à jour", b: "Mis à jour chaque mois, testé avant" },
    { a: "Pas de sauvegarde, ou jamais testée", b: "Sauvegardes chiffrées hors site, vérifiées" },
    { a: "Bandeau cookies absent", b: "Conforme au RGPD" },
    { a: "Site lent", b: "Allégé et mis en cache" },
    { a: "Prestataire injoignable", b: "Quelqu’un qui répond" },
  ],

  workH: "Réalisations",
  work: [
    {
      title: "AFPS · Association Former Pour Sauver",
      desc: "Association de formation aux premiers secours : site WordPress, transfert du nom de domaine, identité visuelle complète (logo, flyers, QR codes).",
      layers: "Couches : la page, le domaine.",
    },
    {
      title: "Pinatonphotos · pinatonphotos.fr",
      desc: "Photographe professionnel : application Laravel sur mesure avec galeries privées protégées par mot de passe pour chaque client, environ 74 Go de photos. Je l'héberge, je la maintiens, sauvegardes chiffrées.",
      layers: "Couches : la page, le code, l’hébergement, les sauvegardes.",
    },
  ],

  stepsH: "Comment ça commence",
  steps: [
    { t: "Vous m'écrivez", d: "Racontez-moi votre site en deux phrases, même sans les mots techniques." },
    {
      t: "Je regarde votre site",
      d: "Je l'audite : ce qui casse, ce qui risque de casser, ce que ça coûte de le remettre d'aplomb.",
    },
    {
      t: "Je le reprends et je m'en occupe",
      d: "Réparation ou construction, puis entretien chaque mois. Vous ne cherchez plus personne.",
    },
  ],

  ficheH: "La fiche technique",
  ficheL: "Pour les agences et les recruteurs : d’où je viens, ce que je sais faire, et mon CV.",
  ficheP: "Parcours",
  timeline: [
    {
      years: "2022–2026",
      org: "BM-Services",
      text: "agence web à La Canourgue : thèmes et modules WordPress et PrestaShop, outils internes, serveurs d’hébergement, un mois d’intérim comme administrateur réseau.",
    },
    { years: "2022", org: "OpenClassrooms", text: "alternance développeur web." },
    { years: "2019–2021", org: "EPITA", text: "école d’ingénieur en informatique." },
  ],
  ficheS: "Ce que je prends en charge",
  matrix: [
    {
      t: "La page et le code",
      d: "WordPress, PrestaShop, PHP et JavaScript sur mesure, Laravel ; migrations PrestaShop 1.6 vers 8.",
    },
    { t: "L’hébergement", d: "VPS, Docker, Proxmox, OPNsense : un serveur sain et suivi." },
    { t: "Le domaine et les e-mails", d: "DNS, certificats, messagerie : des noms qui répondent." },
    { t: "L’entretien et les sauvegardes", d: "Mises à jour, Borg, surveillance, audits sécurité, SEO, mobile, RGPD." },
  ],
  ficheST: "Sous-traitance pour agences : reprise, maintenance, développement, 400 € / jour.",
  projH: "Ce que je construis pour moi",
  projects: [
    {
      name: "staging",
      desc: "Crée en une commande une copie de test d’un site client, pour essayer sans toucher au vrai.",
      tag: "Go",
    },
    {
      name: "tarteauxmyrtilles",
      desc: "Bandeau de cookies léger et conforme au RGPD, utilisé sur les sites clients.",
      tag: "JavaScript",
    },
    {
      name: "platypus-launcher",
      desc: "Lanceur de jeux pour Linux, avec extensions Steam, Epic, GOG et Amazon.",
      tag: "Go",
    },
    {
      name: "jellyfin-lite · plex-lite",
      desc: "Applications natives qui redonnent vie à un vieil iPad.",
      tag: "Objective-C",
    },
    {
      name: "Homelab",
      desc: "Cluster Proxmox, pare-feu OPNsense, Pi-hole, Docker, sauvegardes Borg : là où j’essaie avant de le faire pour vous.",
      tag: "Infra",
    },
  ],
  cvBtn: "Télécharger mon CV (PDF)",
  missionBtn: "Me proposer une mission",
  missionMsg: "Bonjour, je voudrais vous proposer une mission : ",
  github: "GitHub · polynux",
  relay: "Pas une agence, pas un hébergeur : un développeur qui prend le relais.",

  contactH: "Contact",
  form: {
    name: "Nom",
    email: "E-mail",
    site: "Adresse du site (optionnel)",
    sitePh: "https://votresite.fr",
    siteHint: "Si vous en avez déjà un, même cassé.",
    chipsL: "Dites-le avec vos mots :",
    chips: ["La boutique ne vend plus", "Je n’ai plus de nouvelles de mon site", "Je ne sais pas, il est bizarre"],
    message: "Votre besoin",
    messagePh: "Mon site affiche une erreur depuis…",
    honeypot: "Ne pas remplir ce champ",
    send: "Envoyer le message",
    sending: "Envoi…",
    noJs: "Ce formulaire a besoin de JavaScript pour sa vérification anti-robot. Sans JavaScript, écrivez-moi directement à contact@polynux.dev.",
    turnstileDev: "Turnstile (développement) : pas de clé configurée",
    fieldErrors: {
      name: "Indiquez votre nom.",
      email: "Indiquez une adresse e-mail valide.",
      site: "300 caractères au maximum.",
      message: "Écrivez au moins 10 caractères.",
    },
    status: {
      ok: "Message bien reçu. Je reviens vers vous par e-mail.",
      error: "Le message n’a pas pu être envoyé. Vérifiez les champs et réessayez, ou écrivez à contact@polynux.dev.",
      invalid: "Certains champs sont à corriger : voyez le message sous chacun.",
      captcha: "La vérification anti-robot n’a pas abouti. Refaites-la, puis renvoyez le message.",
      rate_limited: "Trop d’envois en peu de temps. Réessayez dans quelques minutes, ou écrivez à contact@polynux.dev.",
      too_large: "Le message est trop long. Raccourcissez-le, ou écrivez à contact@polynux.dev.",
      server: "Le message n’a pas pu être enregistré. Réessayez plus tard, ou écrivez à contact@polynux.dev.",
      network: "Le message n’est pas parti : la connexion a échoué. Écrivez-moi directement à contact@polynux.dev.",
    },
  },

  footer: {
    line1: "Polynux Développement · Guillaume Dorce · La Canourgue (48)",
    line2: "Statistiques de visite anonymes avec Plausible, sans cookie de suivi.",
    measured: "Cette page, mesurée dans votre navigateur :",
    requests: "requêtes",
    thirdParty: "domaine tiers",
    none: "aucun",
    unmeasurable: "non mesurable ici",
    recheck: "revérifier",
    legalLink: "Mentions légales",
    units: ["o", "Ko", "Mo"],
  },
  legal: {
    path: "/mentions-legales/",
    metaTitle: "Mentions légales — Polynux Développement",
    metaDescription: "Mentions légales et données personnelles du site polynux.dev.",
    h1: "Mentions légales",
    back: "Retour à l’accueil",
    todo: "à compléter",
    publisherH: "Éditeur du site",
    publisherLead:
      "Ce site est édité par Guillaume Dorce, entrepreneur individuel (micro-entreprise), sous le nom commercial Polynux Développement.",
    address: "Adresse",
    siret: "SIRET",
    phone: "Téléphone",
    phoneLine: "Téléphone :",
    email: "E-mail",
    vat: "TVA non applicable, art. 293 B du CGI.",
    directorH: "Directeur de la publication",
    director: "Guillaume Dorce.",
    hostH: "Hébergement",
    hostLead: "Le site est servi depuis un serveur virtuel loué à :",
    dataH: "Données personnelles",
    dataContactH: "Formulaire de contact",
    dataContact:
      "Quand vous m’écrivez, je reçois votre nom, votre adresse e-mail, l’adresse de votre site si vous la donnez, votre message, ainsi que l’adresse IP et le navigateur utilisés pour l’envoi. Ces données servent uniquement à répondre à votre demande et à préparer un éventuel devis. Elles sont enregistrées sur le serveur du site, dans l’Union européenne, et m’arrivent par e-mail via Proton Mail (Proton AG, Suisse, pays reconnu par la Commission européenne comme offrant une protection adéquate). Je les conserve trois ans après notre dernier échange, puis je les supprime. Le nom, l’adresse e-mail et le message sont obligatoires : sans eux, je ne peux pas vous répondre. Base légale : la réponse à votre demande et les démarches précontractuelles qui en découlent (article 6.1.b du RGPD).",
    dataCaptchaH: "Protection contre les robots",
    dataCaptcha:
      "Le formulaire utilise Cloudflare Turnstile (Cloudflare, Inc., États-Unis) pour vérifier qu’il est rempli par une personne. Cloudflare reçoit pour cela des informations techniques sur votre navigateur. Cloudflare adhère au Data Privacy Framework UE–États-Unis. Base légale : mon intérêt légitime à protéger le formulaire contre les envois automatiques (article 6.1.f du RGPD).",
    dataStatsH: "Mesure d’audience",
    dataStats:
      "Le serveur compte les pages vues sans cookie. Pour cette mesure, votre adresse IP n’est jamais enregistrée : un identifiant anonyme, recalculé chaque jour, sert seulement à compter les visiteurs uniques. Si votre navigateur envoie le signal « Do Not Track » ou « Global Privacy Control », la visite n’est pas comptée. Une instance Plausible hébergée par mes soins, elle aussi sans cookie, peut compléter ces statistiques. Base légale : mon intérêt légitime à connaître la fréquentation du site (article 6.1.f du RGPD).",
    dataStorageH: "Cookies et stockage local",
    dataStorage:
      "Le site ne dépose aucun cookie. Votre navigateur garde seulement, de son côté, votre choix de thème sombre et le fait que l’animation d’accueil a déjà été jouée. Rien n’est transmis.",
    rightsH: "Vos droits",
    rights:
      "Vous pouvez demander l’accès, la rectification, l’effacement, la limitation ou la portabilité de vos données, ou vous opposer à leur traitement, en écrivant à contact@polynux.dev. Si vous estimez que vos droits ne sont pas respectés, vous pouvez saisir la CNIL (cnil.fr).",
    ipH: "Propriété intellectuelle",
    ip: "Les textes et visuels de ce site appartiennent à Guillaume Dorce. Les polices Archivo et Atkinson Hyperlegible sont distribuées sous licence SIL Open Font License.",
  },
  notFound: {
    title: "Page introuvable · Polynux Développement",
    code: "Erreur 404",
    fix: "Cette page est cassée.",
    sub: "Pas de panique, réparer c’est mon métier. La page que vous cherchez n’existe pas, ou plus. Passez la souris sur le titre si vous voulez la casser encore un peu.",
    home: "Retour à l’accueil",
    rep: "Signaler le lien cassé",
    repHref: "mailto:contact@polynux.dev?subject=Lien%20cass%C3%A9",
  },
};

export type Dict = typeof fr;
