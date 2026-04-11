.PHONY: ui-install ui-build build-go build test docker-build dev-services prod-services \
	ners-uv-lock ners-uv-sync ners-uv-sync-frozen ners-export-requirements \
	ners-lock-export ners-test ners-audit ners-audit-env ners-check ners-serve

# --- ners (Python): uv + supply chain (requires `uv` on PATH; see ners/README.md) ---
# Typical bump: edit ners/pyproject.toml → make ners-lock-export → make ners-check → commit pyproject + uv.lock + requirements.txt

ners-uv-lock:
	cd ners && uv lock

ners-uv-sync:
	cd ners && uv sync --extra dev

ners-uv-sync-frozen:
	cd ners && uv sync --frozen --extra dev

# Refresh ners/requirements.txt from uv.lock for Docker / pip-audit -r (run ners-uv-lock first if lock is missing)
ners-export-requirements:
	cd ners && uv export --no-dev --no-hashes -o requirements.txt

ners-lock-export: ners-uv-lock ners-export-requirements

ners-test:
	cd ners && uv run pytest

# Audit the pinned file used by Docker and CI (matches .github/workflows/ci.yml)
ners-audit:
	cd ners && uv run pip-audit -r requirements.txt

# Audit packages in the ners virtualenv (after uv sync)
ners-audit-env:
	cd ners && uv run pip-audit

ners-check: ners-uv-sync ners-test ners-audit

ners-serve:
	cd ners && uv run uvicorn ners.infrastructure.http_app:app --host 0.0.0.0 --port $${PORT:-8000}

ui-install:
	cd ui && bun install

ui-build: ui-install
	cd ui && bun run build

ui-serve:
	cd ui && bun run dev

build-go:
	mkdir -p bin
	cd backend && go build -o ../bin/planner ./cmd/planner

go-serve:
	cd backend && go run ./cmd/planner

# UI build output is consumed by the UI Docker image or adapter-node run, not by Go.
build: ui-build build-go

test:
	cd backend && go test ./...
	# cd ui && bun run test

docker-build:
	docker build -t ainym:planner --target runtime .
	docker build -t ainym:ners -f ners/Dockerfile .
	docker build -t ainym:ui --target ui-runtime .

# Run ners + planner only (no UI). Foreground logs; Ctrl+C stops.
# Dev: bind mounts, go run, ners on host :8000 and planner on :8080.
dev-services:
	docker compose -f docker-compose.dev.yaml up --build ners planner

# Prod-like images from Dockerfiles. Planner on host :8080; ners is internal to the compose network only.
prod-services:
	docker compose -f docker-compose.yaml up --build ners planner
