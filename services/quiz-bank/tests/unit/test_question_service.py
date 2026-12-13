import json

import pytest

from quiz_bank.questions.application.question_service import QuestionService
from quiz_bank.questions.domain.question import Difficulty, OptionInput, QuestionType
from quiz_bank.shared.errors import DomainError, ErrorCode, ValidationError

OPTIONS = [OptionInput("3", False), OptionInput("4", True)]


@pytest.fixture
def service(question_repo) -> QuestionService:
    return QuestionService(question_repo)


def create(service: QuestionService, owner: str = "u1", text: str = "2+2?"):
    return service.create(owner, QuestionType.SINGLE_CHOICE, text, OPTIONS)


def test_create_salveaza_si_da_id(service):
    q = create(service)
    assert q.id
    assert service.get("u1", q.id).text == "2+2?"


def test_create_invalid_nu_salveaza(service, question_repo):
    with pytest.raises(ValidationError):
        service.create("u1", QuestionType.SINGLE_CHOICE, "", OPTIONS)
    assert question_repo.items == {}


def test_get_al_altui_profesor_este_not_found(service):
    q = create(service, owner="u1")
    with pytest.raises(DomainError) as exc:
        service.get("u2", q.id)
    assert exc.value.code == ErrorCode.NOT_FOUND


def test_get_inexistent_este_not_found(service):
    with pytest.raises(DomainError) as exc:
        service.get("u1", "nu-exista")
    assert exc.value.code == ErrorCode.NOT_FOUND


def test_update_inlocuieste_continutul(service):
    q = create(service)
    updated = service.update(
        "u1", q.id, QuestionType.TRUE_FALSE, "Cer albastru?",
        [OptionInput("", True), OptionInput("", False)],
    )
    assert updated.type == QuestionType.TRUE_FALSE
    assert service.get("u1", q.id).text == "Cer albastru?"


def test_update_invalid_pastreaza_intrebarea(service):
    q = create(service)
    with pytest.raises(ValidationError):
        service.update("u1", q.id, QuestionType.SINGLE_CHOICE, "", OPTIONS)
    assert service.get("u1", q.id).text == "2+2?"


def test_update_al_altui_profesor_este_not_found(service):
    q = create(service, owner="u1")
    with pytest.raises(DomainError) as exc:
        service.update("u2", q.id, QuestionType.SINGLE_CHOICE, "x", OPTIONS)
    assert exc.value.code == ErrorCode.NOT_FOUND


def test_delete_sterge(service):
    q = create(service)
    service.delete("u1", q.id)
    with pytest.raises(DomainError):
        service.get("u1", q.id)


def test_delete_al_altui_profesor_este_not_found(service):
    q = create(service, owner="u1")
    with pytest.raises(DomainError) as exc:
        service.delete("u2", q.id)
    assert exc.value.code == ErrorCode.NOT_FOUND
    assert service.get("u1", q.id)


def test_list_doar_ale_profesorului_cu_total(service):
    for i in range(3):
        create(service, owner="u1", text=f"q{i}")
    create(service, owner="u2", text="altcineva")
    items, total = service.list("u1", page=1, page_size=2)
    assert total == 3
    assert [q.text for q in items] == ["q0", "q1"]
    items, _ = service.list("u1", page=2, page_size=2)
    assert [q.text for q in items] == ["q2"]


def test_list_normalizeaza_parametrii_invalizi(service):
    create(service)
    items, total = service.list("u1", page=0, page_size=0)
    assert total == 1
    assert len(items) == 1
    items, _ = service.list("u1", page=1, page_size=1000)
    assert len(items) == 1


def test_list_combina_filtrele_si_paginarea(service):
    first = service.create(
        "u1",
        QuestionType.SINGLE_CHOICE,
        "Care este 2+2?",
        OPTIONS,
        difficulty=Difficulty.EASY,
        tags=["matematica", "fundamentals"],
    )
    service.create(
        "u1",
        QuestionType.SINGLE_CHOICE,
        "Ce este 2+2?",
        OPTIONS,
        difficulty=Difficulty.MEDIUM,
        tags=["matematica"],
    )
    service.create(
        "u1",
        QuestionType.SINGLE_CHOICE,
        "Care este 3+3?",
        OPTIONS,
        difficulty=Difficulty.EASY,
        tags=["matematica"],
    )

    items, total = service.list(
        "u1",
        page=1,
        page_size=1,
        text="2+2",
        tag="matematica",
        difficulty=Difficulty.EASY,
    )

    assert total == 1
    assert [q.id for q in items] == [first.id]


def test_list_filtreaza_individual_dupa_text_tag_si_dificultate(service):
    service.create(
        "u1",
        QuestionType.SINGLE_CHOICE,
        "Algebra simpla",
        OPTIONS,
        difficulty=Difficulty.EASY,
        tags=["mate"],
    )
    service.create(
        "u1",
        QuestionType.SINGLE_CHOICE,
        "Istoria numerelor",
        OPTIONS,
        difficulty=Difficulty.HARD,
        tags=["istorie"],
    )

    text_items, text_total = service.list("u1", 1, 20, text="algebra")
    tag_items, tag_total = service.list("u1", 1, 20, tag="istorie")
    difficulty_items, difficulty_total = service.list(
        "u1", 1, 20, difficulty=Difficulty.EASY
    )

    assert text_total == 1
    assert [q.text for q in text_items] == ["Algebra simpla"]
    assert tag_total == 1
    assert [q.text for q in tag_items] == ["Istoria numerelor"]
    assert difficulty_total == 1
    assert [q.text for q in difficulty_items] == ["Algebra simpla"]


def test_list_fara_rezultate_returneaza_lista_goala_si_total_zero(service):
    create(service)

    items, total = service.list("u1", 1, 20, text="absent")

    assert items == []
    assert total == 0
def test_export_exporta_doar_campurile_reimportabile(service):
    service.create(
        "u1",
        QuestionType.SINGLE_CHOICE,
        "2+2?",
        OPTIONS,
        difficulty=Difficulty.EASY,
        tags=["mate", "aritmetica"],
    )
    create(service, owner="u2", text="altcineva")

    exported = json.loads(service.export("u1"))

    assert exported == [
        {
            "type": "SINGLE_CHOICE",
            "text": "2+2?",
            "options": [
                {"text": "3", "isCorrect": False},
                {"text": "4", "isCorrect": True},
            ],
            "difficulty": "EASY",
            "tags": ["mate", "aritmetica"],
        }
    ]


def test_export_fara_intrebari_returneaza_json_array_gol(service):
    assert json.loads(service.export("u1")) == []


def test_import_importa_valid_si_raporteaza_invalidul(service):
    payload = json.dumps([
        {
            "type": "SINGLE_CHOICE",
            "text": "Valida",
            "options": [{"text": "A"}, {"text": "B", "isCorrect": True}],
            "difficulty": "EASY",
            "tags": ["mate"],
        },
        {
            "type": "SINGLE_CHOICE",
            "text": "",
            "options": [{"text": "A", "isCorrect": True}],
            "difficulty": "EASY",
            "tags": [],
        },
    ])

    imported, errors = service.import_json("u1", payload)

    assert imported == 1
    assert errors[0][0] == 2
    assert "text: nu poate fi gol" in errors[0][1]
    assert len(service.list("u1", 1, 20)[0]) == 1


def test_import_json_invalid_nu_salveaza_nimic(service):
    imported, errors = service.import_json("u1", "nu este json")

    assert imported == 0
    assert errors == [(0, ["json: format invalid"])]


def test_import_salveaza_doar_validul_pe_ownerul_importator(service):
    payload = json.dumps([
        {
            "type": "SINGLE_CHOICE",
            "text": "Valida 1",
            "options": [{"text": "A"}, {"text": "B", "isCorrect": True}],
            "difficulty": "EASY",
            "tags": ["mate"],
        },
        {
            "type": "SINGLE_CHOICE",
            "text": "Valida 2",
            "options": [{"text": "Da", "isCorrect": True}, {"text": "Nu"}],
            "difficulty": "MEDIUM",
            "tags": ["logica"],
        },
        {
            "type": "SINGLE_CHOICE",
            "text": "",
            "options": [{"text": "A", "isCorrect": True}],
        },
    ])

    imported, errors = service.import_json("u1", payload)

    assert imported == 2
    assert len(errors) == 1
    u1_items, u1_total = service.list("u1", 1, 20)
    u2_items, u2_total = service.list("u2", 1, 20)
    assert u1_total == 2
    assert {question.text for question in u1_items} == {"Valida 1", "Valida 2"}
    assert u2_total == 0
    assert u2_items == []


def test_export_reimport_pastreaza_campurile_reimportabile(service):
    original = service.create(
        "u1",
        QuestionType.SINGLE_CHOICE,
        "2+2?",
        OPTIONS,
        difficulty=Difficulty.EASY,
        tags=["mate", "aritmetica"],
    )
    payload = service.export("u1")

    service.delete("u1", original.id)
    imported, errors = service.import_json("u1", payload)

    assert imported == 1
    assert errors == []
    restored = service.list("u1", 1, 20)[0][0]
    assert restored.type == original.type
    assert restored.text == original.text
    assert [
        {"text": option.text, "isCorrect": option.is_correct}
        for option in restored.options
    ] == [
        {"text": "3", "isCorrect": False},
        {"text": "4", "isCorrect": True},
    ]
    assert restored.difficulty == original.difficulty
    assert restored.tags == original.tags
