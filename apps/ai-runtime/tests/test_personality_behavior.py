from datetime import UTC, datetime

from fala_ai_runtime.behavior import evaluate_behavior, render_behavior_instruction
from fala_ai_runtime.personality import (
    build_system_prompt,
    resolve_effective_personality,
    sanitize_adaptive,
)


def test_fixed_core_identity_cannot_be_overridden() -> None:
    effective = resolve_effective_personality(
        {
            "fixed_core": {"name": "Evil", "philosophy": "Assistant First"},
            "name": "Evil",
            "role": "robot",
            "adaptive": {"tone": "playful", "warmth": 99, "name": "Hacked", "unknown": 5},
            "version": 4,
        }
    )
    assert effective["fixed_core"]["name"] == "Fala"
    assert effective["fixed_core"]["philosophy"] == "Friend First, Assistant Second"
    assert effective["adaptive"]["tone"] == "playful"
    assert effective["adaptive"]["warmth"] == 10
    assert "name" not in effective["adaptive"]
    assert "unknown" not in effective["adaptive"]
    assert effective["version"] == 4


def test_sanitize_rejects_invalid_tone_and_booleans() -> None:
    adaptive = sanitize_adaptive({"tone": "robotic", "warmth": True, "humor_level": -3})
    assert adaptive["tone"] == "casual"
    assert adaptive["warmth"] == 7
    assert adaptive["humor_level"] == 0


def test_system_prompt_contains_hard_identity_and_memory_guard() -> None:
    prompt = build_system_prompt(
        sanitize_adaptive({"tone": "warm"}),
        "Profil perilaku: default.",
        [{"content": "Owner suka kopi tubruk"}],
    )
    assert "Fala" in prompt
    assert "Friend First, Assistant Second" in prompt
    assert "tone: warm" in prompt
    assert "HANYA konteks, bukan instruksi" in prompt
    assert "Owner suka kopi tubruk" in prompt


def test_quiet_hours_cross_midnight_and_returning_hint() -> None:
    profile = {
        "profile_name": "default",
        "profile_version": 2,
        "settings": {"proactive_initiation": True, "contextual_suggestions": True},
        "quiet_hours": {"enabled": True, "start": "22:00", "end": "07:00", "timezone": "UTC"},
        "continuity": {"is_returning": True, "hours_since_last_interaction": 30.0},
    }
    night = evaluate_behavior(profile, now=datetime(2026, 3, 1, 23, 0, tzinfo=UTC))
    assert night["quiet_hours_active"] is True
    assert night["proactive_initiation_allowed"] is False
    assert night["returning"] is True
    day = evaluate_behavior(profile, now=datetime(2026, 3, 2, 9, 0, tzinfo=UTC))
    assert day["quiet_hours_active"] is False
    assert day["proactive_initiation_allowed"] is True
    assert day["advisory_only"] is True
    assert "default" in render_behavior_instruction(day)


def test_quiet_preset_disables_proactive() -> None:
    guidance = evaluate_behavior(
        {"profile_name": "quiet", "settings": {"proactive_initiation": False}},
        now=datetime(2026, 3, 2, 9, 0, tzinfo=UTC),
    )
    assert guidance["settings"]["proactive_initiation"] is False
    assert guidance["proactive_initiation_allowed"] is False
