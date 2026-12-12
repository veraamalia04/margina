"""Analisis respons mahasiswa terhadap indikator berpikir kritis.

Keluaran per indikator: tingkat ordinal 0-2, kalimat bukti, skor kemiripan, metode, versi model.
Pendekatan awal berbasis kemiripan dengan deskripsi tiap tingkat rubrik (tanpa data latih).
Ambang dapat disetel setelah data acuan penilaian manusia terkumpul.
"""
from __future__ import annotations

import os
from dataclasses import dataclass

import numpy as np
from sklearn.feature_extraction.text import TfidfVectorizer

from .text import normalize, split_sentences

MODEL_VERSION = "0.1.0"

DEFAULT_THRESHOLDS = {
    "baseline": {"t1": 0.20, "t2": 0.42},
    "embedding": {"t1": 0.35, "t2": 0.50},
}


@dataclass
class Level:
    level: int
    description: str


@dataclass
class Indicator:
    id: int
    name: str
    levels: list[Level]
    keywords: list[str]


class EmbeddingUnavailable(RuntimeError):
    pass


_EMB_MODEL = None


def _embedder():
    global _EMB_MODEL
    if _EMB_MODEL is not None:
        return _EMB_MODEL
    try:
        from sentence_transformers import SentenceTransformer  # type: ignore
    except Exception as exc:  # paket belum dipasang
        raise EmbeddingUnavailable("sentence-transformers belum terpasang") from exc
    name = os.getenv("EMBEDDING_MODEL", "paraphrase-multilingual-MiniLM-L12-v2")
    try:
        _EMB_MODEL = SentenceTransformer(name)
    except Exception as exc:
        raise EmbeddingUnavailable(f"model '{name}' tidak dapat dimuat: {exc}") from exc
    return _EMB_MODEL


def keyword_hits(sentences: list[str], keywords: list[str]) -> np.ndarray:
    """Skor 0-1 per kalimat: banyaknya kata kunci indikator (setelah stemming) yang muncul, jenuh pada 2."""
    stems = {normalize(k) for k in keywords if normalize(k)}
    out = np.zeros(len(sentences))
    for i, sent in enumerate(sentences):
        norm = " " + normalize(sent) + " "
        hits = sum(1 for k in stems if k in norm)
        out[i] = min(1.0, hits / 2.0)
    return out


def _sim_baseline(sentences: list[str], texts: list[str]) -> np.ndarray:
    """Matriks kemiripan kosinus [kalimat x teks] dengan TF-IDF (kata + n-gram karakter)."""
    norm_s = [normalize(s) for s in sentences]
    norm_t = [normalize(t) for t in texts]
    corpus = norm_s + norm_t
    if not any(corpus):
        return np.zeros((len(sentences), len(texts)))
    word = TfidfVectorizer(ngram_range=(1, 2), sublinear_tf=True).fit(corpus)
    char = TfidfVectorizer(analyzer="char_wb", ngram_range=(3, 5), sublinear_tf=True).fit(corpus)

    def mat(items):
        from scipy.sparse import hstack

        return hstack([word.transform(items) * 0.6, char.transform(items) * 0.4]).tocsr()

    a, b = mat(norm_s), mat(norm_t)
    sims = (a @ b.T).toarray()
    return sims


def _sim_embedding(sentences: list[str], texts: list[str]) -> np.ndarray:
    model = _embedder()
    a = model.encode(sentences, normalize_embeddings=True)
    b = model.encode(texts, normalize_embeddings=True)
    return np.asarray(a) @ np.asarray(b).T


def analyze_indicator(sentences: list[str], ind: Indicator, method: str, th: dict) -> dict:
    by_level = {l.level: l.description for l in ind.levels}
    kw = " ".join(ind.keywords)
    # Deskripsi tingkat 1 dan 2 (tingkat 0 = tidak terpenuhi) diperkaya kata kunci indikator.
    texts = []
    for lv in (1, 2):
        d = by_level.get(lv, "")
        texts.append((d + " " + kw).strip())
    if not sentences or not any(t.strip() for t in texts):
        return _result(ind, 0, None, 0.0, 0.0, method)

    sims = (_sim_embedding if method == "embedding" else _sim_baseline)(sentences, texts)
    if method == "baseline":
        # Gabungan kemiripan kosinus (diskalakan) dan kecocokan kata kunci indikator.
        kwh = keyword_hits(sentences, ind.keywords)[:, None]
        sims = 0.5 * np.minimum(1.0, sims * 3.0) + 0.5 * kwh * np.minimum(1.0, sims * 6.0 + 0.3)
    s1_all, s2_all = sims[:, 0], sims[:, 1]
    best_i1, best_i2 = int(np.argmax(s1_all)), int(np.argmax(s2_all))
    s1, s2 = float(s1_all[best_i1]), float(s2_all[best_i2])

    if s2 >= th["t2"] and s2 >= s1 * 0.85:
        level, ev = 2, best_i2
    elif max(s1, s2) >= th["t1"]:
        level, ev = 1, (best_i2 if s2 >= s1 else best_i1)
    else:
        level, ev = 0, None
    return _result(ind, level, sentences[ev] if ev is not None else None, s1, s2, method)


def _result(ind: Indicator, level: int, evidence, s1: float, s2: float, method: str) -> dict:
    return {
        "indicator_id": ind.id,
        "indicator": ind.name,
        "level": level,
        "evidence": evidence,
        "score_level1": round(s1, 4),
        "score_level2": round(s2, 4),
        "confidence": round(max(s1, s2), 4),
        "method": method,
    }


def analyze(response_text: str, indicators: list[Indicator], method: str = "baseline", thresholds: dict | None = None) -> dict:
    if method not in ("baseline", "embedding"):
        raise ValueError("metode harus 'baseline' atau 'embedding'")
    th = {**DEFAULT_THRESHOLDS[method], **(thresholds or {})}
    sentences = split_sentences(response_text)
    results = [analyze_indicator(sentences, ind, method, th) for ind in indicators]
    return {
        "model_version": f"{method}-{MODEL_VERSION}",
        "method": method,
        "n_sentences": len(sentences),
        "thresholds": th,
        "results": results,
    }
