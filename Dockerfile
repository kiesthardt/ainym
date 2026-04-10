# syntax=docker/dockerfile:1

# --- UI (SvelteKit + Bun) ---
FROM oven/bun:1.2 AS ui-builder
WORKDIR /src/ui
COPY ui/package.json ui/bun.lock* ./
RUN bun install --frozen-lockfile || bun install
COPY ui/ ./
RUN bun run build

# --- Go API binary (no embedded UI) ---
FROM golang:1.26-bookworm AS go-builder
WORKDIR /src/backend
COPY backend/go.mod ./
RUN go mod download
COPY backend/cmd/ ./cmd/
COPY backend/internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/anonymizer ./cmd/anonymizer

# --- Dev (docker compose: mount repo at /app) ---
FROM golang:1.26-bookworm AS dev
WORKDIR /app/backend
ENV CGO_ENABLED=0
RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates \
  && rm -rf /var/lib/apt/lists/*
CMD ["go", "run", "./cmd/anonymizer"]

# --- API runtime ---
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=go-builder /out/anonymizer /anonymizer
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/anonymizer"]

# --- UI runtime (adapter-node) ---
# Copy node_modules from the builder so native deps (e.g. better-sqlite3) match the build.
FROM oven/bun:1.2 AS ui-runtime
WORKDIR /app
ENV NODE_ENV=production
COPY --from=ui-builder /src/ui/build ./build
COPY --from=ui-builder /src/ui/package.json ./
COPY --from=ui-builder /src/ui/node_modules ./node_modules
EXPOSE 3000
ENV PORT=3000
USER bun
CMD ["bun", "build/index.js"]
