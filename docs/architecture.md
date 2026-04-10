# Architecture

This document describes how the **Go API** and **SvelteKit UI** fit together. For the original split decision (Go core, Bun/TS UI), see [ADR 0001](../.docs/adr/0001-core-go-ui-bun-ts.md). The ADR predates the **two-process deployment** described here; this file is the source of truth for runtime layout.

## Two services

- **Go (`backend/cmd/anonymizer`)** exposes the **API only**: JSON (and future streaming) endpoints, plus `GET/HEAD /health` for liveness. **It does not serve the product web UI** (no HTML shell, no embedded `ui/dist`).
- **SvelteKit (`ui/`)** is a **standalone HTTP service** (Bun or Node to run `adapter-node` output). It serves HTML, client assets, and SvelteKit server routes. It loads data from the Go service using HTTP.

```text
  Browser
     │
     │  HTML, JS, CSS (same origin as UI service)
     ▼
  ┌─────────────────────┐
  │  SvelteKit (Bun)    │  adapter-node, port e.g. 3000 (prod) / 5173 (Vite dev)
  │  ui/                │
  └─────────┬───────────┘
            │
            │  fetch() to Go API (may be cross-origin; see below)
            ▼
  ┌─────────────────────┐
  │  Go anonymizer      │  port e.g. 8080
  │  /health, /api/...  │
  └─────────────────────┘
```

### Browser vs server-side fetches

- **Browser:** Use `PUBLIC_API_URL` when the UI origin and API origin differ (typical in Docker Compose on the host: UI at `http://localhost:3000`, API at `http://localhost:8080`). When empty, relative URLs like `/health` assume the API is **same origin** (rare in production; useful with a reverse proxy).
- **SvelteKit server** (`load`, hooks, actions): Use **`API_URL`** (private, not `PUBLIC_*`) so SSR and server logic call Go by an origin reachable **from the UI container** (e.g. `http://api:8080` on the Compose network), not `localhost`.

## Development (Docker Compose)

[`docker-compose.dev.yaml`](../docker-compose.dev.yaml):

- **`api`**: repo mounted at `/app`, working directory `backend/`, `go run ./cmd/anonymizer`, API on **8080**.
- **`ui`**: `./ui` mounted at `/app`, named volume for `node_modules`, SvelteKit/Vite dev on **5173**.

The Vite dev server **proxies** `/health` and `/api` to `VITE_DEV_PROXY_TARGET` (Compose sets `http://api:8080`). The browser stays on `http://localhost:5173` and same-origin calls like `fetch('/health')` hit Go through that proxy.

For **SSR**, the SvelteKit server does not use the Vite proxy; set **`API_URL=http://api:8080`** (service name `api` on the Compose network) so server-side `fetch` reaches Go.

## Production

- **Two images / two processes:** one for the Go binary (distroless or minimal), one for the UI (`bun` image running `adapter-node` build output). See the multi-target [`Dockerfile`](../Dockerfile) and [`docker-compose.yaml`](../docker-compose.yaml).
- **No UI inside the Go binary:** the old `go:embed` + `internal/webui` pipeline is removed.

### Cross-origin and CORS

If the browser talks to Go on a **different origin** than the UI, Go must allow CORS (or you terminate both behind one reverse proxy so the browser sees one origin).

- Set **`CORS_ALLOW_ORIGIN`** on the Go process to the UI origin (e.g. `http://localhost:3000` for local Compose). When unset, Go does not add CORS headers.

Alternatively, put a reverse proxy in front of UI + API and serve both under one host; then you can use relative `/api` from the browser and no CORS on Go.

## UI stack (current `ui/` template)

The UI is **SvelteKit 2**, **Svelte 5** (runes by default), **`@sveltejs/adapter-node`**, **Tailwind 4**, **Paraglide** (i18n), and the create-svelte template extras:

- **Better Auth**, **Drizzle**, **better-sqlite3** — local sessions and demo routes under `src/routes/demo/`.

**Template note (intentional for now):** the Kit app currently owns a **local SQLite-shaped** auth/data surface **in addition to** the Go API. Product APIs for the proxy (approval queue, policy, etc.) still belong on **Go**. A later iteration can move session/auth to Go or strip demos; until then, treat Go as the source of truth for **core proxy APIs** and accept the template stack as **UI-local** scaffolding. See `ui/.env.example` for env wiring to Go.

## Configuration reference

| Variable | Where | Purpose |
| -------- | ----- | ------- |
| `PORT` | Go | Listen port (default `8080`). |
| `CORS_ALLOW_ORIGIN` | Go | If set, `Access-Control-Allow-Origin` for browser calls from that UI origin. |
| `VITE_DEV_PROXY_TARGET` | UI (Vite dev) | Upstream Go origin for `/health` and `/api` proxy (e.g. `http://api:8080` in Compose). |
| `API_URL` | UI (server only) | Base URL for SvelteKit server-side requests to Go (no trailing slash). |
| `PUBLIC_API_URL` | UI (build + browser) | Base URL for browser-side API calls when UI and API origins differ. |

## Local commands (host)

```bash
# Terminal 1 — API
cd backend && go run ./cmd/anonymizer

# Terminal 2 — UI (proxies /health and /api to http://127.0.0.1:8080 by default)
cd ui && bun install && bun run dev
```

Open `http://127.0.0.1:5173`. Optional: `API_URL=http://127.0.0.1:8080` for SSR health checks during dev.

## Build

- **UI:** `cd ui && bun run build` → `build/` (adapter-node).
- **Go:** `cd backend && go build -o ../bin/anonymizer ./cmd/anonymizer` (no UI copy into the repo), or `make build-go` from the repo root.

[`Makefile`](../Makefile): `make ui-build`, `make build-go`, `make build` runs UI build then Go build without embedding assets.
