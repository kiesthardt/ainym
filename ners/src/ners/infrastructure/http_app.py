from __future__ import annotations

import os
import re
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

from ners.application.anonymize import AnonymizeUseCase
from ners.domain.models import AnonymizationResult, Substitution
from ners.infrastructure.hf_recognizer import HuggingFaceRecognizer
from ners.infrastructure.model_registry import LRUModelRegistry
from ners.infrastructure.substitution.placeholder import PlaceholderSubstitutionPolicy

MODEL_ID_RE = re.compile(r"^[a-zA-Z0-9]([a-zA-Z0-9_.\-/]*[a-zA-Z0-9])?$|^[a-zA-Z0-9]$")


def validate_model_id(model: str) -> str:
    m = model.strip()
    if not m or not MODEL_ID_RE.match(m):
        raise HTTPException(
            status_code=400,
            detail="invalid model id: use Hub id characters only (alphanumeric, _, -, ., /)",
        )
    return m


class AnonymizeRequest(BaseModel):
    text: str = Field(..., min_length=0)
    model: str = Field(..., min_length=1)


class SubstitutionDTO(BaseModel):
    entity_type: str
    start: int
    end: int
    original: str
    replacement: str
    label: str = ""


class AnonymizeResponse(BaseModel):
    anonymized_text: str
    substitutions: list[SubstitutionDTO]


class ModelCacheConfigRequest(BaseModel):
    max_loaded_models: int = Field(..., ge=0)


class ModelCacheConfigResponse(BaseModel):
    max_loaded_models: int
    loaded_models: list[str]


def _substitution_to_dto(s: Substitution) -> SubstitutionDTO:
    return SubstitutionDTO(
        entity_type=s.entity_type,
        start=s.start,
        end=s.end,
        original=s.original,
        replacement=s.replacement,
        label=s.label,
    )


def _result_to_response(r: AnonymizationResult) -> AnonymizeResponse:
    return AnonymizeResponse(
        anonymized_text=r.anonymized_text,
        substitutions=[_substitution_to_dto(s) for s in r.substitutions],
    )


def create_app(registry: LRUModelRegistry | None = None) -> FastAPI:
    default_cap = int(os.environ.get("NERS_MAX_LOADED_MODELS", "2"))
    reg = registry if registry is not None else LRUModelRegistry(max_loaded=default_cap)
    recognizer = HuggingFaceRecognizer(reg)
    policy = PlaceholderSubstitutionPolicy()
    use_case = AnonymizeUseCase(recognizer, policy)

    app = FastAPI(title="ners", version="0.1.0")

    @app.get("/health")
    def health() -> dict[str, str]:
        return {"status": "ok"}

    @app.post("/v1/anonymize", response_model=AnonymizeResponse)
    def anonymize(body: AnonymizeRequest) -> AnonymizeResponse:
        mid = validate_model_id(body.model)
        try:
            result = use_case.execute(body.text, mid)
        except OSError as e:
            raise HTTPException(status_code=502, detail=f"model load failed: {e}") from e
        except Exception as e:  # noqa: BLE001 — surface HF/transformers errors
            raise HTTPException(status_code=502, detail=f"inference failed: {e}") from e
        return _result_to_response(result)

    @app.put("/v1/config/model-cache", response_model=ModelCacheConfigResponse)
    def set_model_cache(body: ModelCacheConfigRequest) -> ModelCacheConfigResponse:
        loaded = reg.set_max_loaded(body.max_loaded_models)
        return ModelCacheConfigResponse(
            max_loaded_models=reg.max_loaded,
            loaded_models=loaded,
        )

    return app


app = create_app()
