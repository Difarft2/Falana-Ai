from fala_ai_runtime.memory_extractor import extract_memory_candidates


def test_explicit_remember_is_extracted() -> None:
    candidates = extract_memory_candidates("Tolong ingat aku suka kopi tubruk tanpa gula")
    assert len(candidates) == 1
    candidate = candidates[0]
    assert candidate["content"] == "Owner suka kopi tubruk tanpa gula"
    assert candidate["category"] == "preference"
    assert candidate["explicit"] is True
    assert candidate["confidence"] >= 0.9
    assert candidate["permission_scope"] == "owner_only"


def test_secrets_are_never_proposed() -> None:
    assert extract_memory_candidates("Tolong ingat token api_key aku abc123") == []
    assert extract_memory_candidates("ingat password saya hunter2") == []


def test_implicit_patterns_and_question_filter() -> None:
    location = extract_memory_candidates("Saya tinggal di Bandung")
    assert len(location) == 1
    assert location[0]["category"] == "fact"
    assert location[0]["content"] == "Owner tinggal di Bandung"
    assert location[0]["explicit"] is False

    assert extract_memory_candidates("Apa kabar hari ini?") == []
    assert extract_memory_candidates("halo juga") == []

    name = extract_memory_candidates("Nama saya Raka Pratama")
    assert name and name[0]["content"] == "Nama owner adalah Raka Pratama"


def test_sensitive_marking_and_max_three() -> None:
    sensitive = extract_memory_candidates("Tolong ingat aku punya penyakit asma")
    assert sensitive and sensitive[0]["sensitivity"] == "sensitive"
    assert sensitive[0]["permission_scope"] == "restricted"

    text = (
        "ingat aku suka kopi, aku suka teh, aku suka cokelat, aku suka roti, aku suka nasi"
    )
    candidates = extract_memory_candidates(text)
    assert len(candidates) <= 3


def test_classification_for_goals_boundaries_and_routines() -> None:
    goal = extract_memory_candidates("Saya ingin belajar bahasa Jepang tahun ini")
    assert goal and goal[0]["category"] == "goal"
    assert goal[0]["content"] == "Owner ingin belajar bahasa Jepang tahun ini"
    assert goal[0]["explicit"] is False

    boundary = extract_memory_candidates("Tolong ingat aku tidak suka dibangunkan pagi")
    assert boundary and boundary[0]["category"] == "preference"

    routine = extract_memory_candidates("Saya biasanya jogging setiap pagi")
    assert routine and routine[0]["category"] == "routine"
    assert routine[0]["content"] == "Owner biasanya jogging setiap pagi"


def test_questions_and_transient_turns_are_not_proposed() -> None:
    questions = [
        "Saya tinggal di mana?",
        "Apa kabar?",
        "Hari ini aku pergi ke pasar",
        "Tolong jelaskan cara kerja mesin",
    ]
    for message in questions:
        assert extract_memory_candidates(message) == [], message


def test_sensitive_implicit_pattern_is_marked_restricted_and_unsaved_by_runtime() -> None:
    candidates = extract_memory_candidates("Saya biasanya memeriksa kesehatan setiap bulan")
    assert candidates
    candidate = candidates[0]
    assert candidate["sensitivity"] == "sensitive"
    assert candidate["permission_scope"] == "restricted"
    assert candidate["explicit"] is False
    # Runtime only proposes candidates; it contains no persistence fields.
    assert "status" not in candidate
    assert "id" not in candidate


def test_extraction_never_proposes_secret_variants() -> None:
    for text in (
        "Tolong ingat bearer abc123def",
        "ingat kata sandi saya rahasia",
        "simpan api-key aku xyz",
        "catat private key aku",
        "ingat token saya 999",
    ):
        assert extract_memory_candidates(text) == [], text


def test_duplicate_content_in_turn_is_deduplicated_and_limit_enforced() -> None:
    candidates = extract_memory_candidates("Saya suka kopi, saya suka kopi, saya suka teh")
    contents = [c["content"] for c in candidates]
    assert len(contents) == len(set(contents))
    assert len(candidates) <= 3
