# AGENTS.md

You are working on a small website starter. Read this file first; it is the
whole onboarding. Keep it current when you change structure, contracts or commands.

## 1. What this is

One Go binary (`cmd/site`) = PocketBase as a library + templ SSR + UI8Kit
primitives. One core, three presets (`blog`, `corporate`, `shop`) chosen with
`site init --preset`. No Node, no client framework; `app.js` is progressive
enhancement only (every flow works without JavaScript except the Copy button).

## 2. Repository map

```
cmd/site/              main.go (PocketBase app, OnServe -> web), commands.go (init, dev, user, role, demo)
internal/config/       environment (SITE_*), production checks
internal/preset/       presets, sections, field kinds: the single source of what each preset has
internal/migrations/   schema; the only place where collections change
internal/content/      settings, list/detail queries, markdown (goldmark + bluemonday), slugs
internal/auth/         cabinet sign-in, roles (admin, editor), cookie session
internal/shop/         cart cookie, order message, contact URL validation
internal/money/        integer minor units, Format/Parse
internal/media/        upload -> WebP
internal/security/     CSP nonce, headers, admin guard, same-origin, rate limiter, client IP
internal/seed/         demo content (local only)
internal/i18n/         dictionary lookup
internal/view/         typed view models: the contract between data and templates
internal/web/          routes, handlers, middleware, tests (web.go, public.go, cabinet.go)
internal/web/screens/  page templates (layout, public, shop, cabinet) built from blocks
internal/web/static/   embedded app.css (built), app.js, fonts, favicon
ui/blocks/             UI8Kit blocks: one Block root each, props in doc.go
ui/dict/en.json        every visible string
ui/kit/                vendored UI8Kit (do not edit)
ui/styles/             Tailwind entry, theme tokens, fonts, kit.css
deploy/                deploy guide, env example, systemd unit, Caddy example
skills/site-starter/   agent skill: brand and launch a site from this repo
.cursor/rules/         UI8Kit contract rules + 20-starter.mdc (this file in short)
```

## 3. Architecture and data flow

```
request -> guard (admin paths) -> headers (CSP nonce, HSTS in prod) -> handler
handler -> content/shop/auth (PocketBase records) -> view.* models -> screens.* -> blocks -> ui/kit
```

- Handlers never pass `*core.Record` to templates. Convert to `internal/view` types.
- Templates never query data and never contain literal user-facing text.
- Public pages show only records with `status = published`. `/media/...` serves
  files of published records only (signed-in users see drafts).
- Collections: one per section (`articles`, `cases`, `services`, `products`),
  `leads` (corporate contact form), `settings` (single record), `users` (cabinet
  accounts with `role`). All collection API rules are `nil` (superuser only); the
  site reads and writes through the Go app, never through the public REST API.

## 4. Contracts (do not break)

1. **`/_/` and `/api/*` are never public.** `security.IsAdminPath` + `AdminAllowed`:
   allowed only from `SITE_ADMIN_ALLOW` peers *and* without forwarding headers;
   otherwise 404. `/api/health` is the only exception. Production access = SSH tunnel.
2. **Superuser = PocketBase superuser.** The cabinet uses `users` with roles
   `admin` (content, requests, settings) and `editor` (content, requests).
   Password auth through the PocketBase API stays disabled on `users`.
3. **Exactly one contact button** on the order page and one on the seller card,
   both from `settings.contact_url` / `contact_label`. Never add a second channel,
   a fallback phone or a "write us" link. Allowed schemes: `https:`, `mailto:`, `tel:`
   (`shop.ValidContactURL`). The footer has no contact link on purpose.
4. **Orders are not stored.** The cart is the `site_cart` cookie (`slug:qty|...`);
   prices are always re-read from the database. The checkout builds a message
   (`shop.Message`) the buyer copies. Tests assert both rules.
5. **Schema changes only through new files in `internal/migrations/`** (never edit
   an applied migration, never change collections in `/_/` on a live site).
6. **Images are WebP.** Uploads go through `media.ToWebP` (max width 1600).
7. **Text from the dictionary.** Add keys to `ui/dict/en.json`; `dict_test.go`
   fails on missing keys and unknown Lucide icon names.
8. **Generated files are committed**: `*_templ.go` and `internal/web/static/app.css`.
   `make verify` fails if `templ generate` changes anything.
9. **Demo data is local only.** `site dev` and `site demo seed` refuse production
   and non-localhost base URLs.
10. **No secrets in git.** Configuration is environment (`deploy/site.env.example`).

## 5. UI rules (UI8Kit contract, short form)

Full rules: `.cursor/rules/0*.mdc`, `10-contract-package.mdc`.

- One block = one `.templ` file in `ui/blocks/` with exactly one `@c.Block` root;
  never a Block inside a loop (repeated parts are their own block, e.g. `item-card`).
- Only kit primitives (`c.Stack`, `c.Grid`, `c.Text`, `c.Title`, `c.Link`,
  `c.Button`, `c.Card`, ...) and `icons.LucideIcon`. Retag with `Tag`, not raw HTML.
  Recorded exceptions: the `<html>/<head>/<body>` shell in `layout.templ`, and
  sanitized markdown through `templ.Raw` in the detail screen.
- Spacing on the 8+4 scale inside blocks; colours only from tokens
  (`bg-card`, `text-muted-foreground`, ...), never hex.
- Use `Align: "stretch"` on stacks that hold cards or forms (the kit default is `start`).
- Fonts are self-hosted (Istok Web); no CDNs (CSP forbids them anyway).

## 6. Security model

- CSP with a per-request nonce (`script-src 'self' 'nonce-…'`, no inline styles);
  `X-Frame-Options: DENY`, `nosniff`, referrer and permissions policies; HSTS when
  `SITE_ENV=production`.
- POSTs require same origin (`Origin` / `Sec-Fetch-Site`), cookies are
  `HttpOnly`, `SameSite=Lax`, `Secure` in production.
- Rate limits: sign-in 5/min, contact form 5/10 min, keyed by client IP
  (`X-Forwarded-For` trusted only from `SITE_TRUSTED_PROXIES`).
- Sign-out rotates the user's token key (all sessions end).

## 7. Recipes

**Add a field to a section** (e.g. `products.sku`):
1. New migration `internal/migrations/<unix>_products_sku.go` adding the field.
2. Add a `preset.Field{Name: "sku", Label: "field.sku", Kind: preset.KindText, Max: 64}` to the section.
3. Add `field.sku` to `ui/dict/en.json`. The cabinet form and save code are generated
   from the section fields. Show it on the site through `view.Detail`/`view.Card`.
4. `make generate && make verify`.

**Add a section to a preset**: add the `preset.Section` + migration for the
collection (copy `contentCollection`), dictionary keys `section.<name>.*`,
seed entries if useful, then run the smoke test for every preset.

**Add a block**: `ui/blocks/<name>.templ` with one `@c.Block` root, props type in
`ui/blocks/doc.go`, text through props (never literals), then `make generate`.

**Change colours or fonts**: `ui/styles/theme.css` / `fonts.css`, then `make css`.

**Change the contact channel**: cabinet → Settings (admin) or
`site init --contact-url … --contact-label …`. Still exactly one.

## 8. Verify before every commit

```sh
make verify                     # gofmt, vet, test -race, govulncheck, templ diff
make build && make run          # then click through: home, list, detail, cabinet
```

Go tests cover all three presets (`internal/web/web_test.go`: smoke of every page,
admin/API hidden, shop order flow with exactly one contact, cabinet create/edit/
delete/settings, sign-in rate limit). CI (`.github/workflows/ci.yml`) runs the same.
Dependabot alerts are on; there is no `dependabot.yml` on purpose (no update PRs).

## 9. Deploy checklist

See `deploy/README.md`. In short: `make verify && make build` → snapshot →
push the binary → restart (migrations run on start) → check `/healthz`, that `/_/`
and `/api/*` are 404 from outside and HSTS is present. Back up `pb_data` with
restic; a snapshot is not a backup. Never run `site demo seed` on a server.

## 10. Git

Small commits on `main`, English messages, `make verify` green before pushing.
