from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

from . import analyzer

app = FastAPI(title="VERA NLP Service", version=analyzer.MODEL_VERSION)


class LevelIn(BaseModel):
    level: int = Field(ge=0, le=2)
    description: str = ""


class IndicatorIn(BaseModel):
    id: int
    name: str
    levels: list[LevelIn]
    keywords: list[str] = []


class AnalyzeIn(BaseModel):
    response_text: str = Field(min_length=1, max_length=20000)
    indicators: list[IndicatorIn] = Field(min_length=1)
    method: str = "baseline"
    thresholds: dict[str, float] | None = None


@app.get("/health")
def health():
    return {"status": "ok", "model_version": analyzer.MODEL_VERSION}


@app.post("/analyze")
def analyze(body: AnalyzeIn):
    inds = [
        analyzer.Indicator(
            id=i.id,
            name=i.name,
            levels=[analyzer.Level(l.level, l.description) for l in i.levels],
            keywords=i.keywords,
        )
        for i in body.indicators
    ]
    try:
        return analyzer.analyze(body.response_text, inds, body.method, body.thresholds)
    except analyzer.EmbeddingUnavailable as exc:
        raise HTTPException(status_code=503, detail=str(exc))
    except ValueError as exc:
        raise HTTPException(status_code=422, detail=str(exc))
