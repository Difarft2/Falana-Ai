"""Stateless companion behavior guidance for the AI runtime.

Core owns behavior policy, permissions and persistent state. This module only
derives advisory response-style hints from the profile/continuity payload.
"""

from __future__ import annotations

from datetime import datetime
from typing import Any
from zoneinfo import ZoneInfo, ZoneInfoNotFoundError

PRESETS: dict[str, dict[str, bool]] = {
    "default": {
        "proactive_initiation": True,
        "activity_companionship": True,
        "expressive_reactions": True,
        "context_awareness": True,
        "contextual_suggestions": True,
        "project_followup": True,
        "background_awareness": True,
        "interaction_continuity": True,
    },
    "friendly": {
        "proactive_initiation": True,
        "activity_companionship": True,
        "expressive_reactions": True,
        "context_awareness": True,
        "contextual_suggestions": True,
        "project_followup": True,
        "background_awareness": True,
        "interaction_continuity": True,
    },
    "quiet": {
        "proactive_initiation": False,
        "activity_companionship": False,
        "expressive_reactions": True,
        "context_awareness": True,
        "contextual_suggestions": False,
        "project_followup": False,
        "background_awareness": False,
        "interaction_continuity": True,
    },
}

_BEHAVIOR_KEYS = tuple(PRESETS["default"].keys())


def _quiet_hours_active(quiet_hours: Any, now: datetime) -> bool:
    if not isinstance(quiet_hours, dict) or not quiet_hours.get("enabled"):
        return False
    tz_name = str(quiet_hours.get("timezone", "UTC"))
    try:
        local_now = now.astimezone(ZoneInfo(tz_name))
    except (ZoneInfoNotFoundError, ValueError):
        # Fail safe: unknown timezone suppresses proactive behavior.
        return True
    try:
        start_h, start_m = (int(part) for part in str(quiet_hours.get("start", "")).split(":"))
        end_h, end_m = (int(part) for part in str(quiet_hours.get("end", "")).split(":"))
    except ValueError:
        return True
    if not (0 <= start_h <= 23 and 0 <= start_m <= 59 and 0 <= end_h <= 23 and 0 <= end_m <= 59):
        return True
    now_minutes = local_now.hour * 60 + local_now.minute
    start = start_h * 60 + start_m
    end = end_h * 60 + end_m
    if start == end:
        return False
    if start < end:
        return start <= now_minutes < end
    return now_minutes >= start or now_minutes < end


def resolve_settings(profile_payload: Any) -> tuple[str, int, dict[str, bool]]:
    """Extract profile name, version and validated settings from a payload."""
    if not isinstance(profile_payload, dict):
        return "default", 0, dict(PRESETS["default"])
    name = str(profile_payload.get("profile_name") or "default")
    version = profile_payload.get("profile_version")
    version = version if isinstance(version, int) and not isinstance(version, bool) else 0
    raw_settings = profile_payload.get("settings")
    base = dict(PRESETS.get(name, PRESETS["default"]))
    if isinstance(raw_settings, dict):
        for key in _BEHAVIOR_KEYS:
            if isinstance(raw_settings.get(key), bool):
                base[key] = raw_settings[key]
    return name, version, base


def evaluate_behavior(
    profile_payload: Any,
    now: datetime | None = None,
) -> dict[str, Any]:
    """Return advisory behavior guidance. Core remains the policy authority."""
    current = now or datetime.now().astimezone()
    if current.tzinfo is None:
        current = current.replace(tzinfo=ZoneInfo("UTC"))
    name, version, settings = resolve_settings(profile_payload)
    quiet_hours = {}
    cooldown_seconds = 1800
    max_daily = 3
    continuity: dict[str, Any] = {}
    if isinstance(profile_payload, dict):
        if isinstance(profile_payload.get("quiet_hours"), dict):
            quiet_hours = profile_payload["quiet_hours"]
        if isinstance(profile_payload.get("cooldown_seconds"), int):
            cooldown_seconds = max(0, profile_payload["cooldown_seconds"])
        if isinstance(profile_payload.get("max_proactive_per_day"), int):
            max_daily = max(0, profile_payload["max_proactive_per_day"])
        if isinstance(profile_payload.get("continuity"), dict):
            continuity = profile_payload["continuity"]
    quiet = _quiet_hours_active(quiet_hours, current)
    returning = bool(continuity.get("is_returning")) if continuity else False
    hours_since = continuity.get("hours_since_last_interaction") if continuity else None
    proactive_allowed = bool(settings["proactive_initiation"]) and not quiet
    if returning:
        greeting_hint = "sambut hangat karena owner kembali setelah lama tidak mengobrol"
    else:
        greeting_hint = "sapa dengan ringan tanpa berlebihan"
    style_parts = ["balas sebagai teman yang hangat"]
    if not settings["expressive_reactions"]:
        style_parts.append("jaga ekspresi tetap tenang")
    if settings["contextual_suggestions"]:
        style_parts.append("boleh beri saran singkat bila relevan")
    return {
        "advisory_only": True,
        "policy_authority": "core",
        "profile_name": name,
        "profile_version": version,
        "settings": settings,
        "quiet_hours_active": quiet,
        "proactive_initiation_allowed": proactive_allowed,
        "cooldown_seconds": cooldown_seconds,
        "max_proactive_per_day": max_daily,
        "returning": returning,
        "hours_since_last_interaction": hours_since,
        "greeting_hint": greeting_hint,
        "response_style": "; ".join(style_parts),
    }


def render_behavior_instruction(guidance: dict[str, Any]) -> str:
    """Render compact behavior guidance for the system prompt."""
    parts = [
        f"Profil perilaku: {guidance['profile_name']} (v{guidance['profile_version']}).",
        f"Gaya respons: {guidance['response_style']}.",
        f"Penyapaan: {guidance['greeting_hint']}.",
    ]
    if guidance.get("returning"):
        parts.append("Ini pertemuan kembali setelah jeda; akui secara natural.")
    if guidance.get("quiet_hours_active"):
        parts.append("Sedang jam tenang: jangan memulai topik proaktif.")
    return " ".join(parts)
