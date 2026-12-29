"""Heuristic memory candidate extraction for the FALA AI runtime.

Runtime proposes candidates; Go core is the storage policy authority. Only
explicit requests or high-confidence durable preference/fact patterns are
proposed, and secret-like content is always dropped.
"""

from __future__ import annotations

import re
from typing import Any

MAX_CANDIDATES_PER_TURN = 3
MIN_CONTENT_LENGTH = 8
MAX_CONTENT_LENGTH = 500

SECRET_PATTERN = re.compile(
    r"(?i)\b(password|passwd|api[_ -]?key|token|secret|pin|kata sandi|kode rahasia|"
    r"private key)\b|bearer\s"
)

SENSITIVE_PATTERN = re.compile(
    r"(?i)\b(kesehatan|penyakit|diagnosis|obat|terapi|gaji|penghasilan|keuangan|"
    r"utang|hutang|trauma|rahasia|medis|rekening|saldo)\b"
)

_EXPLICIT_TRIGGER = re.compile(
    r"(?i)\b(?:tolong\s+|please\s+)?"
    r"(?:ingat(?:lah)?|catat(?:lah)?|simpan(?:lah)?|jangan\s+lupa|remember|note)"
    r"\b(?:\s+(?:bahwa|kalau|kalo|that))?[\s:,]*(?P<body>.+)"
)

_TRAILING = " \t\n\r.!?,;:\"'"
_LEADING_PRONOUN = re.compile(r"(?i)^(?:aku|saya|gue|gw|i)\b")

_CATEGORY_KEYWORDS: list[tuple[str, tuple[str, ...]]] = [
    ("boundary", ("jangan", "berhenti", "batas", "boundary", "tidak mau", "stop")),
    (
        "preference",
        (
            "suka", "tidak suka", "favorit", "favourite", "favorite", "prefer",
            "lebih suka", "benci", "like", "love",
        ),
    ),
    ("relationship", ("pacar", "teman", "keluarga", "ibu", "ayah", "saudara", "partner")),
    ("goal", ("ingin", "mau", "target", "rencana", "goal", "dream", "berencana", "want")),
    ("project", ("proyek", "project", "kuliah", "skripsi", "usaha", "bisnis", "kerja")),
    ("routine", ("biasanya", "rutin", "setiap hari", "tiap hari", "selalu", "habit", "routine")),
    ("fact", ("tinggal", "nama", "lahir", "tinggal di", "kerja", "live", "name")),
]

_IMPLICIT_PATTERNS: list[tuple[re.Pattern[str], str, str, float]] = [
    (
        re.compile(
            r"(?i)\b(?:aku|saya|gue|gw)\s+(?:tidak|nggak|gak|ga)\s+(?:suka|menyukai)\s+(?P<g>.+)"
        ),
        "preference",
        "pattern_dislike",
        0.88,
    ),
    (
        re.compile(
            r"(?i)\b(?:aku|saya|gue|gw)\s+(?:sangat\s+|banget\s+|lebih\s+)?(?:suka|menyukai)\s+(?P<g>.+)"
        ),
        "preference",
        "pattern_preference",
        0.88,
    ),
    (
        re.compile(r"(?i)\b(?:aku|saya|gue|gw)\s+(?:tinggal|berdomisili)\s+di\s+(?P<g>.+)"),
        "fact",
        "pattern_location",
        0.9,
    ),
    (
        re.compile(r"(?i)\bnama\s+(?:aku|saya|gue|gw)\s+(?:adalah\s+)?(?P<g>.+)"),
        "fact",
        "pattern_name",
        0.92,
    ),
    (
        re.compile(r"(?i)\b(?:aku|saya|gue|gw)\s+(?:biasanya|selalu|rutin)\s+(?P<g>.+)"),
        "routine",
        "pattern_routine",
        0.86,
    ),
    (
        re.compile(r"(?i)\b(?:aku|saya|gue|gw)\s+(?:sedang\s+)?(?:belajar|mempelajari)\s+(?P<g>.+)"),
        "goal",
        "pattern_learning",
        0.86,
    ),
    (
        re.compile(r"(?i)\b(?:aku|saya|gue|gw)\s+(?:ingin|mau|berencana|pengen)\s+(?P<g>.+)"),
        "goal",
        "pattern_goal",
        0.86,
    ),
    (
        re.compile(r"(?i)\bmy name is\s+(?P<g>.+)"),
        "fact",
        "pattern_name",
        0.92,
    ),
    (
        re.compile(r"(?i)\bi live in\s+(?P<g>.+)"),
        "fact",
        "pattern_location",
        0.9,
    ),
    (
        re.compile(r"(?i)\bi (?:really\s+)?(?:like|love)\s+(?P<g>.+)"),
        "preference",
        "pattern_preference",
        0.88,
    ),
    (
        re.compile(r"(?i)\bi (?:want|plan) to\s+(?P<g>.+)"),
        "goal",
        "pattern_goal",
        0.86,
    ),
]

_IMPORTANCE_BY_CATEGORY = {
    "boundary": 9,
    "goal": 7,
    "relationship": 6,
    "project": 6,
    "preference": 5,
    "fact": 5,
    "routine": 4,
    "emotional_pattern": 5,
    "other": 3,
}


def _clean(text: str) -> str:
    cleaned = text.strip(_TRAILING)
    # Keep only the first sentence to avoid dumping whole paragraphs.
    for sep in (". ", "? ", "! "):
        if sep in cleaned:
            cleaned = cleaned.split(sep, 1)[0].strip(_TRAILING)
    if len(cleaned) > 180:
        cleaned = cleaned[:180].rstrip(_TRAILING)
    return cleaned


def _classify_category(content: str) -> str:
    lowered = content.casefold()
    for category, keywords in _CATEGORY_KEYWORDS:
        if any(keyword in lowered for keyword in keywords):
            return category
    return "fact"


def _normalize_explicit(body: str) -> str:
    body = body.strip()
    if _LEADING_PRONOUN.match(body):
        body = _LEADING_PRONOUN.sub("Owner", body, count=1)
    return body


def _make_candidate(
    *,
    content: str,
    category: str,
    confidence: float,
    explicit: bool,
    reason: str,
) -> dict[str, Any] | None:
    content = _clean(content)
    if len(content) < MIN_CONTENT_LENGTH or len(content) > MAX_CONTENT_LENGTH:
        return None
    if content.endswith("?"):
        return None
    if SECRET_PATTERN.search(content):
        return None
    sensitivity = "sensitive" if SENSITIVE_PATTERN.search(content) else "normal"
    permission_scope = "restricted" if sensitivity == "sensitive" else "owner_only"
    return {
        "content": content,
        "category": category,
        "confidence": confidence,
        "importance": _IMPORTANCE_BY_CATEGORY.get(category, 5),
        "sensitivity": sensitivity,
        "permission_scope": permission_scope,
        "explicit": explicit,
        "reason": reason,
    }


def extract_memory_candidates(
    user_message: str,
    *,
    max_candidates: int = MAX_CANDIDATES_PER_TURN,
) -> list[dict[str, Any]]:
    """Extract durable memory candidates from a single user message."""
    text = (user_message or "").strip()
    if not text or len(text) > 4000:
        return []
    candidates: list[dict[str, Any]] = []
    seen: set[str] = set()

    def add(candidate: dict[str, Any] | None) -> None:
        if not candidate or len(candidates) >= max_candidates:
            return
        key = candidate["content"].casefold()
        if key in seen:
            return
        seen.add(key)
        candidates.append(candidate)

    explicit = _EXPLICIT_TRIGGER.search(text)
    if explicit:
        body = _normalize_explicit(explicit.group("body"))
        category = _classify_category(body)
        add(
            _make_candidate(
                content=body,
                category=category,
                confidence=0.95,
                explicit=True,
                reason="explicit_remember",
            )
        )
    # Implicit durable patterns. Skip question turns to reduce false positives.
    if not text.endswith("?"):
        for pattern, category, reason, confidence in _IMPLICIT_PATTERNS:
            match = pattern.search(text)
            if not match:
                continue
            fragment = _clean(match.group("g"))
            if reason == "pattern_dislike":
                content = f"Owner tidak suka {fragment}"
            elif reason == "pattern_location":
                content = f"Owner tinggal di {fragment}"
            elif reason == "pattern_name":
                content = f"Nama owner adalah {fragment}"
            elif reason == "pattern_routine":
                content = f"Owner biasanya {fragment}"
            elif reason == "pattern_learning":
                content = f"Owner sedang belajar {fragment}"
            elif reason == "pattern_goal":
                content = f"Owner ingin {fragment}"
            elif category == "preference":
                content = f"Owner suka {fragment}"
            else:
                content = fragment
            add(
                _make_candidate(
                    content=content,
                    category=category,
                    confidence=confidence,
                    explicit=False,
                    reason=reason,
                )
            )
            if len(candidates) >= max_candidates:
                break
    return candidates
