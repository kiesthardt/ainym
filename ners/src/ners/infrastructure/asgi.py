"""CLI entry: `uv run ners-serve` or uvicorn ners.infrastructure.http_app:app."""

from __future__ import annotations

import os


def main() -> None:
    import uvicorn

    host = os.environ.get("HOST", "0.0.0.0")
    port = int(os.environ.get("PORT", "8000"))
    uvicorn.run(
        "ners.infrastructure.http_app:app",
        host=host,
        port=port,
        factory=False,
    )


if __name__ == "__main__":
    main()
