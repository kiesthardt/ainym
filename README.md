# ainym

AINYM — your AI proxy for anonymized LLM access.

**Architecture:** **planner** (Go API) + **ners** (Python NER) + standalone SvelteKit **UI** (Bun). See [docs/architecture.md](docs/architecture.md) and [docs/glossary.md](docs/glossary.md).

## Development environment (Nix)

The project uses [Nix flakes](https://nixos.wiki/wiki/Flakes) and
[direnv](https://direnv.net) for a reproducible dev shell. When you `cd` into the
repository, direnv activates the flake and exposes:

| Tool | Purpose |
|------|---------|
| `go` | Go toolchain (see `backend/go.mod` for language version; flake pins a newer compiler) |
| `gotools` | `goimports`, `godoc`, etc. |
| `gopls` | Go language server |
| `bun` | JS/TS runtime and package manager for `ui/` |
| `node` | Node.js (tooling compatibility) |
| `fnm` | Node version manager (optional; `.nvmrc` is provided) |

### Prerequisites

1. **Nix** with flakes enabled  
   ```bash
   sh <(curl -L https://nixos.org/nix/install)
   ```  
   In `~/.config/nix/nix.conf`:
   ```
   experimental-features = nix-command flakes
   ```

2. **direnv** and **nix-direnv** (recommended)

### First-time setup

```bash
git clone https://github.com/kiesthardt/ainym.git
cd ainym
direnv allow
```

### Development environment

```bash
# inside the repository
cursor . # opens the project in Cursor, maintaining the dev environment
```

## Repository layout

- **`backend/cmd/planner`** — Go HTTP API (**planner**: `/health`, `/api/...`). Does **not** serve the web UI.
- **`ners/`** — Python NER microservice (Hugging Face, `/v1/anonymize`). See [ners/README.md](ners/README.md).
- **`backend/internal/httpserver`** — API mux and optional CORS (`CORS_ALLOW_ORIGIN`).
- **`ui/`** — SvelteKit app (Bun, `adapter-node`). See `ui/.env.example`.

### Local commands (host)

```bash
# Planner on :8080
cd backend && go run ./cmd/planner

# UI on :5173 (in another terminal); proxies /health and /api to http://127.0.0.1:8080
cd ui && bun install && bun run dev
```

Open **http://127.0.0.1:5173**. For SSR calls to **planner** during dev, set `API_URL=http://127.0.0.1:8080` (see `ui/.env.example`).

```bash
make ui-build   # SvelteKit → ui/build/
make build-go   # Go binary → bin/planner
make build      # ui-build then build-go
make test       # go test ./... in backend/
make ners-check # ners: uv sync (dev extras) + pytest + pip-audit (needs uv; use flake shell on NixOS)
# Full ners supply-chain workflows: [ners/README.md](ners/README.md)
```

```bash
cd ui && bun run check   # svelte-check
```

### Node version (fnm)

```bash
fnm install
fnm use
```

Uses `.nvmrc` when present.

## Docker

### Production-like (planner + ners + UI)

**planner** on **8080**, **ners** on **8000** (internal to Compose), UI on **3000**. The UI uses `API_URL` to reach **planner** and `PUBLIC_API_URL` for browser-side calls from the host.

```bash
docker compose -f docker-compose.yaml up --build
# planner: http://localhost:8080/health
# UI:      http://localhost:3000/
```

### Dev (planner + ners + SvelteKit in Compose)

**planner** on **8080**, **ners** on **8000**, Vite dev on **5173**. Open **http://localhost:5173**.

```bash
docker compose -f docker-compose.dev.yaml up --build
```

Compose sets `VITE_DEV_PROXY_TARGET` and `API_URL` to `http://planner:8080`.

### Transport note

The approval API defaults to UDS / loopback on bare metal. In Docker, services
talk over the compose network using **TCP** and service DNS names (see
`.docs/APPROVAL-API.md` when that stack is implemented).

## CI

GitHub Actions runs `bun run check` in `ui/`, `go test ./...` in `backend/`, `pip-audit` on `ners/requirements.txt`, Docker builds for **planner**, **ners**, and UI images, compose config validation, and smoke tests (planner `/health`, UI home page).
