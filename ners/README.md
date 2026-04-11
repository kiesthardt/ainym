# ners

Python NER microservice for ainym: Hugging Face token-classification models, LRU in-memory cache, and pluggable anonymization policies.

See [docs/glossary.md](../docs/glossary.md) for how **ners** relates to **planner** and **UI**.

## Run locally

**With uv** (recommended; from repo root):

```bash
make ners-uv-sync    # install project + dev tools (pytest, pip-audit)
make ners-serve      # http://0.0.0.0:8000  (override port: PORT=9000 make ners-serve)
```

Or manually:

```bash
cd ners
uv sync --extra dev
uv run uvicorn ners.infrastructure.http_app:app --host 0.0.0.0 --port 8000
```

**With pip + venv** (no uv):

```bash
cd ners
python3 -m venv .venv && . .venv/bin/activate
pip install -r requirements.txt
export PYTHONPATH=src
uvicorn ners.infrastructure.http_app:app --host 0.0.0.0 --port 8000
```

---

## Supply chain: files and guarantees

| File | Role |
|------|------|
| [`pyproject.toml`](pyproject.toml) | Declares direct dependencies and version *ranges*; `[project.optional-dependencies] dev` adds pytest, httpx, pip-audit. |
| `uv.lock` | Full **resolved** graph for uv (create/update with `make ners-uv-lock`). **Commit** when you use uv so upgrades are explicit diffs. |
| [`requirements.txt`](requirements.txt) | **Pinned primary** runtime deps — what [`Dockerfile`](Dockerfile) in this directory installs and what **CI** passes to `pip-audit`. Must stay aligned with the lock when you bump versions. |

**Security goals:** reproducible resolves (lock), same declared pins for image + audit (`requirements.txt`), and automated vulnerability checks (`pip-audit`, locally and in CI).

---

## Makefile workflows (repo root)

Requires **`uv`** on `PATH`. On **NixOS**, use the repo **flake devShell** (`direnv allow`) so `UV_PYTHON` points at Nix-built CPython and downloads are disabled — otherwise uv’s managed interpreters can fail (stub-ld).

| Target | Purpose |
|--------|---------|
| `make ners-uv-lock` | Resolve deps and write/update **`ners/uv.lock`**. |
| `make ners-export-requirements` | Regenerate **`requirements.txt`** from the lock (runtime only). Needs a current lock first. |
| `make ners-lock-export` | **`ners-uv-lock`** then **`ners-export-requirements`** — use after editing `pyproject.toml`. |
| `make ners-uv-sync` | `uv sync --extra dev` — dev venv for tests and audits. |
| `make ners-uv-sync-frozen` | `uv sync --frozen --extra dev` — fail if lock is out of date (stricter, CI-like). |
| `make ners-test` | `uv run pytest`. |
| `make ners-audit` | `pip-audit -r requirements.txt` — **same file CI audits** (Docker install surface). |
| `make ners-audit-env` | `pip-audit` on the **current venv** (after sync). |
| `make ners-check` | **`ners-uv-sync`** → **`ners-test`** → **`ners-audit`** — single gate before pushing **ners** changes. |
| `make ners-serve` | Run the FastAPI app via uv. |

### Routine check (before PR / often)

```bash
make ners-check
```

### After changing dependencies in `pyproject.toml`

1. Edit [`pyproject.toml`](pyproject.toml).
2. Refresh lock and Docker/CI pins:

   ```bash
   make ners-lock-export
   ```

3. Verify tests and audit:

   ```bash
   make ners-check
   ```

4. Commit **`pyproject.toml`**, **`uv.lock`**, and **`requirements.txt`** together.

### Strict “matches lock only”

```bash
make ners-uv-sync-frozen
make ners-test
make ners-audit
```

---

## CI alignment

GitHub Actions runs **`pip-audit -r ners/requirements.txt`** (no uv required on the runner). Keeping **`requirements.txt`** updated via **`make ners-lock-export`** after lock changes avoids “green locally, red in CI” on audit or Docker drift.

---

## Limits

- **`pip-audit`** reports **known CVEs** in its data sources; it is not a full security review.
- **`requirements.txt`** pins **direct** runtime packages; transitives come from resolver export — tighten further with hashed exports if you need stricter reproducibility later.
