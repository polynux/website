# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Astro (already in the repo, user keeps it), built as a static site served from Guillaume's own VPS. A small API on the same VPS is acceptable for the contact form and its captcha. Captcha: Cloudflare Turnstile. Analytics: his own self-hosted Plausible instance (to be re-hosted; the site must take its URL as configuration). Contact form: sends through his Proton Mail SMTP account (Pro plan) and also stores every request on disk (decided 2026-12-09).

## Users

1. **Primary: small businesses (TPE/PME) and associations**, mostly in Lozère, Aveyron, Hérault and Tarn, plus remote clients. Owners or managers, not technical. They have a WordPress or PrestaShop site that is broken, outdated, unmaintained, or doesn't exist yet, and they need someone reliable to build, take over, fix, host or maintain it.
2. **Secondary: web agencies** looking for a subcontractor, and **recruiters** to whom Guillaume sends his CV. They check skills, background and real work.

## Product Purpose

Personal and freelance site of Guillaume Dorce, trading as **Polynux Développement** (micro-entreprise, La Canourgue, 48). It presents what he does and has done and turns visitors into contacts. Success: a business owner understands within seconds that he can take care of their site end to end, and writes to contact@polynux.dev or uses the contact form.

## Positioning

A freelance developer who **takes over, secures and maintains** the sites of small businesses (WordPress, PrestaShop, custom PHP/JS), and **also handles what sits underneath**: choosing and configuring the hosting, domain and DNS, backups, staging, updates. Engineering background (EPITA), four years building and maintaining client sites at a web agency (BM-Services, 2022–2026), plus a real self-hosted infrastructure of his own. He is not limited to his usual stack: picking up a product or software he has never used is part of the job.

## Operating Context

- Visitors arrive from prospecting emails, free audits, word of mouth, Malt/LinkedIn, or a CV sent to a recruiter or agency.
- Many are on a phone and not technical: the language must be plain French, without jargon.
- Bilingual: French is primary (freelance clients); an English version exists for agencies, recruiters and remote work.

## Capabilities and Constraints

- What he does: website creation (vitrine, e-commerce), takeover of existing sites, fixes, maintenance, PHP/CMS upgrades and migrations, hosting setup, custom development (PrestaShop modules, WordPress plugins, Laravel, Node), GDPR/cookie compliance, site audits.
- **Hosting:** he mainly chooses and sets up a hosting provider for the client (account, server settings, domain, DNS, email), rather than hosting sites himself. Self-hosting is the exception (Pinatonphotos). Do not present him as a hosting company.
- Contact: email **contact@polynux.dev** plus a simple contact form with captcha.
- **Prices:** show "à partir de" prices somewhere on the site (decided 2026-12-09). Figures come from his prospecting profile (audit from 100 € — lowered from 150 € on 2026-12-09, correctifs 60 €/h or 400 €/jour, maintenance 40–120 €/mois); 400 €/jour also applies to subcontracting for agencies. Confirm any other figure with him before publishing.
- **Not to mention:** his former personal domain (named in the agent's private notes, not here).
- Domain: polynux.dev.

## Brand Commitments

- Name: **Guillaume Dorce**, business name **Polynux Développement**. "polynux" is also his handle on GitHub and Forgejo.
- Voice: direct, concrete, honest, no hype; French plain-speak for clients.

## Evidence on Hand

- **Client sites (nameable):** AFPS / Association Former Pour Sauver (WordPress site, domain transfer, visual identity: logo, flyers, QR codes), Pinatonphotos (pinatonphotos.fr, custom Laravel photo gallery with private client galleries of about 74 GB, managed hosting, encrypted backups).
- **Career:** BM-Services 2022–2026 (WordPress/PrestaShop themes and modules, internal tools, SaaS SISTERS design, interim network administrator for a month, hosting infrastructure). EPITA engineering 2019–2021, OpenClassrooms web developer work-study 2022. CV: `public/cv-guillaume-dorce.pdf`.
- **Personal projects (public, GitHub `polynux` / Forgejo):** `gsb` (Linux game-save backup into per-game Borg repositories; shown on the site with `codemode-mcp`, 2026-12-09), `staging` (Go tool creating throwaway staging environments per client), `tarteauxmyrtilles` (GDPR-friendly cookie manager), `platypus-launcher` (Linux game launcher in Go with store plugins), `jellyfin-lite` / `plex-lite` (native clients for an old jailbroken iPad, Objective-C), `gpui-go` (Go bindings for gpui), `codemode-mcp` (MCP server), `matrix-ansible`, `discord-lookup`, `auto-bing-search` (Chrome extension), homelab (Proxmox cluster, OPNsense, Pi-hole, Docker, Caddy, Borg backups).
- **Skills:** PHP, JS/TS, C, Go, Shell, SQL, Lua; WordPress, PrestaShop, Laravel, Node, React, Astro; Docker, Ansible, Proxmox, VPS. English B2 (TOEIC), German B1.
- **Absent, do not fabricate:** testimonials, client logos beyond AFPS and Pinatonphotos, figures, prices, years-of-experience claims beyond the CV.

## Product Principles

1. Reassure a non-technical owner first: what he does, for whom, how to reach him.
2. Prove with real work (client sites, tools he built, infrastructure he runs) rather than adjectives.
3. One person, end to end: from the site to the server it runs on.
4. Fast and light: the site itself demonstrates the craft (performance, accessibility, no tracking clutter).
5. French first, English equal in content.

## Accessibility & Inclusion

WCAG AA. Audience includes non-technical and older business owners on phones: readable sizes, clear contrast, no motion that hides content, reduced-motion respected.
