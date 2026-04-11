# Glossary

Canonical names for processes, repositories paths, and environment variables in this project.

| Term | Meaning |
|------|--------|
| **planner** | Go HTTP API: orchestrates chat, upstream settings, and calls **ners** for NER. Binary: `planner`; Compose service: **`planner`** (port **8080** by default). Formerly `anonymizer` / Compose **`api`**. |
| **ners** | Python microservice: Hugging Face NER models, LRU model cache, anonymize + cache-config HTTP. Code: **[`ners/`](../ners/)**; Compose service: **`ners`** (port **8000** in Compose). |
| **UI** | SvelteKit app in **`ui/`**; Compose service **`ui`**. Talks to **planner** only (not to **ners** directly unless you add that later). |

## Docker Compose service names

| Service | Image / build | Typical port (host) |
|---------|----------------|---------------------|
| `planner` | `ainym:planner` (Go) | 8080 |
| `ners` | `ainym:ners` (Python) | 8000 (optional publish) |
| `ui` | `ainym:ui` (Bun) | 3000 (prod) or 5173 (dev) |

## Environment variables

| Variable | Consumer | Purpose |
|----------|----------|--------|
| `NERS_BASE_URL` | **planner** | Base URL of **ners** (no trailing slash), e.g. `http://ners:8000` in Compose. If unset, planner NER proxy routes return 503. |
| `API_URL` | **UI** (SvelteKit server) | Base URL of **planner** for SSR/server `fetch`, e.g. `http://planner:8080` on the Compose network. |
| `PUBLIC_API_URL` | **UI** (browser) | Base URL of **planner** when the browser calls the API on a different origin. |
| `VITE_DEV_PROXY_TARGET` | **UI** (Vite dev) | Proxy target for `/health` and `/api` → **planner**, e.g. `http://planner:8080`. |
| `PORT` | **planner**, **ners**, **UI** | Listen port inside the container. |
| `CORS_ALLOW_ORIGIN` | **planner** | Allowed browser origin for cross-origin API calls. |

See also [architecture.md](architecture.md).
