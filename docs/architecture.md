# Architecture

This document describes how **planner** (Go), **ners** (Python NER), and the SvelteKit **UI** fit together. For naming and env vars, see [glossary.md](glossary.md). For the original split decision (Go core, Bun/TS UI), see [ADR 0001](../.docs/adr/0001-core-go-ui-bun-ts.md). The ADR predates the **multi-process deployment** here; this file is the source of truth for runtime layout.

## Services

- **planner** (`backend/cmd/planner`) exposes the **API only**: JSON endpoints, plus `GET/HEAD /health` for liveness. It **proxies** NER-related calls to **ners** when `NERS_BASE_URL` is set (`POST /api/v1/ners/anonymize`, `PUT /api/v1/ners/model-cache`). It does **not** serve the product web UI.
- **ners** (`ners/`) is a Python FastAPI service: Hugging Face NER, LRU model cache, `POST /v1/anonymize`, `PUT /v1/config/model-cache`, `GET /health`.
- **SvelteKit (`ui/`)** is a **standalone HTTP service** (Bun or Node running `adapter-node` output). It talks to **planner** only.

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
            │  fetch() to planner (may be cross-origin; see below)
            ▼
  ┌─────────────────────┐       HTTP (NERS_BASE_URL)      ┌─────────────────┐
  │  planner (Go)       │ ───────────────────────────────► │  ners (Python)  │
  │  /health, /api/...  │                                  │  /v1/...        │
  └─────────────────────┘                                  └─────────────────┘
```

### Browser vs server-side fetches

- **Browser:** Use `PUBLIC_API_URL` when the UI origin and **planner** origin differ (typical in Docker Compose on the host: UI at `http://localhost:3000`, planner at `http://localhost:8080`). When empty, relative URLs like `/health` assume the API is **same origin** (rare in production; useful with a reverse proxy).
- **SvelteKit server** (`load`, hooks, actions): Use **`API_URL`** (private, not `PUBLIC_*`) so SSR and server logic call **planner** by an origin reachable **from the UI container** (e.g. `http://planner:8080` on the Compose network), not `localhost`.

## Development (Docker Compose)

[`docker-compose.dev.yaml`](../docker-compose.dev.yaml):

- **`ners`**: `./ners` mounted at `/app`, installs `requirements.txt` on start, **uvicorn** on **8000**.
- **`planner`**: repo mounted at `/app`, working directory `backend/`, `go run ./cmd/planner`, **8080**, `NERS_BASE_URL=http://ners:8000`.
- **`ui`**: `./ui` mounted at `/app`, named volume for `node_modules`, SvelteKit/Vite dev on **5173**.

The Vite dev server **proxies** `/health` and `/api` to `VITE_DEV_PROXY_TARGET` (Compose sets `http://planner:8080`). The browser stays on `http://localhost:5173` and same-origin calls like `fetch('/health')` hit **planner** through that proxy.

For **SSR**, set **`API_URL=http://planner:8080`** (service name `planner` on the Compose network).

## Production

- **Three images / three processes:** **planner** (distroless Go), **ners** (Python slim + HF stack), **UI** (`bun` + adapter-node). See [`Dockerfile`](../Dockerfile), [`ners/Dockerfile`](../ners/Dockerfile), and [`docker-compose.yaml`](../docker-compose.yaml).
- **No UI inside the Go binary:** the old `go:embed` + `internal/webui` pipeline is removed.

### Cross-origin and CORS

If the browser talks to **planner** on a **different origin** than the UI, **planner** must allow CORS (or you terminate both behind one reverse proxy).

- Set **`CORS_ALLOW_ORIGIN`** on **planner** to the UI origin (e.g. `http://localhost:3000` for local Compose). When unset, **planner** does not add CORS headers.

## UI stack (current `ui/` template)

The UI is **SvelteKit 2**, **Svelte 5** (runes by default), **`@sveltejs/adapter-node`**, **Tailwind 4**, **Paraglide** (i18n), and the create-svelte template extras:

- **Better Auth**, **Drizzle**, **better-sqlite3** — local sessions and demo routes under `src/routes/demo/`.

**Template note (intentional for now):** the Kit app currently owns a **local SQLite-shaped** auth/data surface **in addition to** the Go API. Product APIs for the proxy still belong on **planner**. A later iteration can move session/auth to **planner** or strip demos; until then, treat **planner** as the source of truth for **core proxy APIs** and accept the template stack as **UI-local** scaffolding. See `ui/.env.example` for env wiring.

## Configuration reference

| Variable | Where | Purpose |
| -------- | ----- | ------- |
| `PORT` | planner, ners, UI | Listen port (defaults **8080** / **8000** / **3000**). |
| `NERS_BASE_URL` | planner | Base URL of **ners** (no trailing slash), e.g. `http://ners:8000`. If unset, NER proxy routes return 503. |
| `CORS_ALLOW_ORIGIN` | planner | If set, `Access-Control-Allow-Origin` for browser calls from that UI origin. |
| `VITE_DEV_PROXY_TARGET` | UI (Vite dev) | Upstream **planner** origin for `/health` and `/api` proxy (e.g. `http://planner:8080` in Compose). |
| `API_URL` | UI (server only) | Base URL for SvelteKit server-side requests to **planner** (no trailing slash). |
| `PUBLIC_API_URL` | UI (build + browser) | Base URL for browser-side API calls when UI and **planner** origins differ. |

## Local commands (host)

```bash
# Terminal 1 — planner
cd backend && go run ./cmd/planner

# Optional — ners (see ners/README.md)
# cd ners && uv sync && uv run ners-serve

# Terminal 2 — UI (proxies /health and /api to http://127.0.0.1:8080 by default)
cd ui && bun install && bun run dev
```

Open `http://127.0.0.1:5173`. Optional: `API_URL=http://127.0.0.1:8080` for SSR health checks during dev.

## Build

- **UI:** `cd ui && bun run build` → `build/` (adapter-node).
- **planner:** `cd backend && go build -o ../bin/planner ./cmd/planner`, or `make build-go` from the repo root.
- **ners:** Docker image via `ners/Dockerfile` or local `uv` / `pip` per [ners/README.md](../ners/README.md).

[`Makefile`](../Makefile): `make ui-build`, `make build-go`, `make build` runs UI build then Go build without embedding assets.
