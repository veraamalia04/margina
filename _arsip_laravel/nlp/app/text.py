"""Pra-pemrosesan teks Bahasa Indonesia yang ringan: pemisah kalimat, normalisasi, stopword."""
import re

STOPWORDS = set(
    """yang dan di ke dari dalam untuk pada dengan ini itu atau adalah akan juga sebagai oleh
    karena sehingga agar saya kami kita mereka dia ia tidak bukan ada dapat bisa lebih sangat
    sudah telah masih hanya serta namun tetapi jika maka para suatu sebuah setiap antara
    tersebut hal saat ketika setelah sebelum bahwa yaitu yakni dll dsb the of a an and to is""".split()
)

_ABBR = re.compile(r"\b(dr|prof|ir|dll|dsb|yth|no|hlm|tsb|spt|mis|dkk)\.", re.IGNORECASE)
_SPLIT = re.compile(r"(?<=[.!?])\s+(?=[A-Z0-9\"'(])|\n+")


def split_sentences(text: str) -> list[str]:
    text = (text or "").strip()
    if not text:
        return []
    protected = _ABBR.sub(lambda m: m.group(1) + "<DOT>", text)
    parts = _SPLIT.split(protected)
    out = []
    for p in parts:
        p = p.replace("<DOT>", ".").strip()
        if len(p.split()) >= 3:
            out.append(p)
    return out


_TOKEN = re.compile(r"[a-z0-9]+")
_SUFFIX = ("kan", "nya", "lah", "kah", "an", "i")
_PREFIX = ("meng", "meny", "mem", "men", "me", "peng", "peny", "pem", "pen", "per", "ber", "ter", "di", "ke", "se")


def stem(token: str) -> str:
    """Stemmer sangat sederhana (pelepas imbuhan umum). Cukup untuk kemiripan leksikal pada prototipe."""
    t = token
    if len(t) <= 4:
        return t
    for s in _SUFFIX:
        if t.endswith(s) and len(t) - len(s) >= 4:
            t = t[: -len(s)]
            break
    for p in _PREFIX:
        if t.startswith(p) and len(t) - len(p) >= 4:
            t = t[len(p):]
            break
    return t


def normalize(text: str) -> str:
    tokens = _TOKEN.findall((text or "").lower())
    return " ".join(stem(t) for t in tokens if t not in STOPWORDS and len(t) > 1)
