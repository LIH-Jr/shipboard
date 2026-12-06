# Shipboard

**Every deploy, one board.** A live dashboard for GitHub Actions: every run as it happens, the health of each repo, and the four **DORA metrics** that show how well a team ships.

One Go binary with the React UI inside, a 17 MB image, built to run on a [One-Box Server](https://github.com/LIH-Jr/one-box).

![Shipboard dashboard](docs/dashboard.webp)

```mermaid
flowchart LR
  GH[GitHub Actions] -->|workflow_run webhook<br/>HMAC signed| S[Shipboard<br/>Go]
  S -->|poll REST API<br/>backfill + fallback| GH
  S --> DB[(SQLite)]
  S -->|Server-Sent Events| B[Browser<br/>React]
```

## What it shows

| Metric | Meaning | Elite is |
|---|---|---|
| **Deploy frequency** | Successful deploys per day or week | Daily or more |
| **Lead time** | Median time from commit to live | Under a day |
| **Change failure rate** | Share of deploys that failed | 5% or less |
| **Time to restore** | Median time from a failed deploy to the next good one | Under an hour |

Each tile shows its DORA band (elite, high, medium, low). Below them: runs per day, a live feed of every run, and each repo's pass rate with its last 20 results.

## How it works

- **Live:** GitHub sends a signed `workflow_run` webhook. Shipboard checks the HMAC signature before reading the body, stores the run and pushes it to every open tab over **Server-Sent Events**.
- **No webhook? Still works.** On start it backfills the last 100 runs per repo from the REST API, then polls every 2 minutes.
- **Only real changes reach the browser.** A run is stored only when it is newer, so duplicate deliveries and polls don't flicker the UI.
- **Deploys = workflows matching `deploy|release`** (configurable), so it fits any repo without changes.

## Run it

```bash
# Demo: made-up data that keeps moving, nothing to set up
docker run -p 8080:8080 -e DEMO=1 ghcr.io/lih-jr/shipboard

# Your repos
docker run -p 8080:8080 -v shipboard:/data \
  -e REPOS=you/api,you/web -e GITHUB_TOKEN=... \
  ghcr.io/lih-jr/shipboard
```

| Variable | Default | |
|---|---|---|
| `REPOS` | | Repos to watch, comma separated |
| `GITHUB_TOKEN` | | Optional. Higher rate limit and private repos (Actions: read) |
| `WEBHOOK_SECRET` | | Needed for webhooks. Unsigned requests are refused |
| `DEPLOY_PATTERN` | `deploy\|release` | Which workflows count as deploys |
| `POLL_INTERVAL` | `2m` | |
| `DEMO` | | `1` for demo data, kept in memory only |

**Webhook:** repo → Settings → Webhooks → payload URL `https://board.<domain>/webhooks/github`, content type JSON, your secret, event **Workflow runs**.

**On One-Box:** [`deploy/`](deploy) has the compose file, the Caddy site and the env example.

## Built with

| Part | Choice | Why |
|---|---|---|
| API | Go 1.27, standard library router | One static binary, no framework |
| Storage | SQLite (pure Go driver) | No database server on a small box |
| Live updates | Server-Sent Events | One-way, works through Caddy, reconnects on its own |
| UI | React 19, Vite, Tailwind v4 | Embedded in the binary at build time |
| Image | `scratch`, non-root, built-in healthcheck | 17 MB, nothing to attack but the app |

## CI

[`ci.yml`](.github/workflows/ci.yml): gofmt, vet, Go tests with the race detector · UI typecheck, tests and build · Docker build, **Trivy** (fails on HIGH/CRITICAL), a smoke test of the running container, then push to GHCR from `main`.

## Develop

```bash
cd ui && npm ci && npm run build && cd ..
DEMO=1 go run ./cmd/shipboard     # http://localhost:8080
cd ui && npm run dev              # UI with hot reload, proxies /api
```

## Author

**Tambu Lih Junior (Xarckeys)**, lead mobile developer. More at [tambulih.dev](https://tambulih.dev).

## License

MIT
