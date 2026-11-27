# starter

A majestic-monolith website starter in Go: **one binary** with PocketBase embedded
as a library (SQLite, migrations, files, superuser admin), server-side rendering
with [templ](https://templ.guide) and UI8Kit primitives, and three presets on one core:

| Preset      | Public sections                      | Extras                                     |
|-------------|--------------------------------------|--------------------------------------------|
| `blog`      | Articles                             |                                            |
| `corporate` | Services, Cases, Articles            | Contact form, requests (leads) in the cabinet |
| `shop`      | Products, Articles                   | Cookie cart, order request message, one seller contact button |

No Node, no SPA, no payments. The shop never stores orders: the buyer copies a
ready message and sends it through the seller's single contact channel.

## Run locally (only Go 1.27 needed)

```sh
make run                    # shop preset with demo content on http://127.0.0.1:8090
make run PRESET=corporate   # or blog
go run ./cmd/site           # same as `site dev`
```

The demo seed runs only outside production and only for a localhost base URL.
The demo cabinet login is printed on start and written to
`pb_data/demo-credentials.txt` (mode 0600). Set `SITE_DEMO_PASSWORD` to choose it.

- Site: <http://127.0.0.1:8090/>
- Cabinet (admin and editor roles): <http://127.0.0.1:8090/cabinet>
- PocketBase admin (superuser): <http://127.0.0.1:8090/_/>, local only. In production
  it is reachable only through an SSH tunnel (see `deploy/README.md`).

## CLI

```sh
site init --preset shop --brand "Acme Goods" --contact-url mailto:hi@acme.example --contact-label Email
site user add owner@acme.example --name Owner --role admin   # cabinet account
site role grant editor@acme.example editor
site superuser upsert root@acme.example '<password>'          # PocketBase superuser
site demo seed [--reset]                                     # local only
site serve --http 127.0.0.1:8090                             # production
```

## Develop

```sh
make generate   # after editing *.templ (generated files are committed)
make css        # after adding classes (downloads the Tailwind standalone CLI once)
make verify     # gofmt, vet, test -race, govulncheck, templ diff
make build      # bin/site
```

Read [AGENTS.md](AGENTS.md) before changing code: it is the map of the repository,
its contracts and recipes. Deployment (incus, systemd, Caddy, backups) is in
[deploy/README.md](deploy/README.md). An agent skill that turns this repository into a
branded site is in [skills/site-starter/SKILL.md](skills/site-starter/SKILL.md).

## License

MIT, see [LICENSE](LICENSE). Vendored parts: `ui/kit` (UI8Kit, MIT),
`ui/styles` (see `ui/styles/NOTICE.md`), Istok Web font (SIL OFL 1.1).
