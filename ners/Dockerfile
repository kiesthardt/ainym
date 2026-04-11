# Pin digest in production: docker inspect python:3.12-slim-bookworm --format '{{index .RepoDigests 0}}'
FROM python:3.12-slim-bookworm

WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY ners/requirements.txt /app/requirements.txt
RUN pip install --no-cache-dir -r /app/requirements.txt

COPY ners/pyproject.toml /app/pyproject.toml
COPY ners/README.md /app/README.md
COPY ners/src /app/src

ENV PYTHONPATH=/app/src
ENV PORT=8000
EXPOSE 8000

CMD ["uvicorn", "ners.infrastructure.http_app:app", "--host", "0.0.0.0", "--port", "8000"]
