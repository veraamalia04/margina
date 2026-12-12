from fastapi.testclient import TestClient

from app.main import app
from app import analyzer
from app.text import split_sentences
from tests.fixtures import INDICATORS, STRONG, WEAK

client = TestClient(app)


def _levels(text, **extra):
    r = client.post("/analyze", json={"response_text": text, "indicators": INDICATORS, **extra})
    assert r.status_code == 200, r.text
    return r.json()


def test_health():
    assert client.get("/health").json()["status"] == "ok"


def test_split_sentences_handles_abbreviations():
    s = split_sentences("Menurut Dr. Budi, hasil ini keliru. Saya memeriksa sumber lain.")
    assert len(s) == 2


def test_strong_response_scores_higher_than_weak():
    strong, weak = _levels(STRONG), _levels(WEAK)
    ss = sum(r["level"] for r in strong["results"])
    sw = sum(r["level"] for r in weak["results"])
    assert ss > sw
    assert all(r["evidence"] for r in strong["results"] if r["level"] > 0)
    assert all(r["evidence"] is None for r in weak["results"] if r["level"] == 0)


def test_levels_are_ordinal_0_to_2_and_versioned():
    out = _levels(STRONG)
    assert out["model_version"].startswith("baseline-")
    assert {r["level"] for r in out["results"]} <= {0, 1, 2}


def test_empty_after_sentence_split_scores_zero():
    out = _levels("Ok.")
    assert all(r["level"] == 0 for r in out["results"])


def test_invalid_method_is_rejected():
    r = client.post("/analyze", json={"response_text": "abc def ghi.", "indicators": INDICATORS, "method": "x"})
    assert r.status_code == 422


def test_embedding_unavailable_returns_503(monkeypatch):
    def boom():
        raise analyzer.EmbeddingUnavailable("tidak ada")
    monkeypatch.setattr(analyzer, "_embedder", boom)
    r = client.post("/analyze", json={"response_text": STRONG, "indicators": INDICATORS, "method": "embedding"})
    assert r.status_code == 503


def test_empty_response_rejected():
    r = client.post("/analyze", json={"response_text": "", "indicators": INDICATORS})
    assert r.status_code == 422


MID = ("Saya memakai ChatGPT untuk tugas ini. Menurut saya jawabannya kurang akurat di beberapa bagian. "
       "Sebaiknya kita memeriksa sumber lain. AI memang punya keterbatasan. Jawabannya saya pakai saja.")


def test_ordering_strong_mid_weak():
    t = {n: sum(r["level"] for r in _levels(x)["results"]) for n, x in (("s", STRONG), ("m", MID), ("w", WEAK))}
    assert t["s"] > t["m"] > t["w"]
