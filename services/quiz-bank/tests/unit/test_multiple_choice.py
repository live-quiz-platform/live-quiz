import pytest

from quiz_bank.questions.domain.question import (
    OptionInput,
    Question,
    QuestionType,
)
from quiz_bank.shared.errors import ValidationError

MIN_CORRECT_ERROR = "options: trebuie sa existe cel putin 2 raspunsuri corecte"
COUNT_ERROR = "options: trebuie sa existe intre 2 si 6 variante"


def opts(*pairs: tuple[str, bool]) -> list[OptionInput]:
    return [OptionInput(text=t, is_correct=c) for t, c in pairs]


def make_multiple(options=None, text="Care sunt numere prime?") -> Question:
    if options is None:
        options = opts(("2", True), ("3", True), ("4", False), ("5", True))
    return Question.create("u1", QuestionType.MULTIPLE_CHOICE, text, options)


def errors_of(**kwargs) -> list[str]:
    with pytest.raises(ValidationError) as exc:
        make_multiple(**kwargs)
    return exc.value.errors


def ids(question: Question, *texts: str) -> set[str]:
    return {o.id for o in question.options if o.text in texts}


# --- validare ---


def test_intrebare_cu_mai_multe_raspunsuri_corecte_se_creeaza():
    q = make_multiple()
    assert q.type == QuestionType.MULTIPLE_CHOICE
    assert [o.is_correct for o in q.options] == [True, True, False, True]
    assert all(o.id for o in q.options)


def test_exact_doua_raspunsuri_corecte_este_valid():
    q = make_multiple(opts(("a", True), ("b", True), ("c", False)))
    assert len(q.options) == 3


def test_toate_variantele_corecte_este_valid():
    q = make_multiple(opts(("a", True), ("b", True)))
    assert all(o.is_correct for o in q.options)


def test_un_singur_raspuns_corect_este_invalid():
    errs = errors_of(options=opts(("a", True), ("b", False), ("c", False)))
    assert MIN_CORRECT_ERROR in errs


def test_zero_raspunsuri_corecte_este_invalid():
    errs = errors_of(options=opts(("a", False), ("b", False)))
    assert MIN_CORRECT_ERROR in errs


def test_o_singura_varianta_este_invalida():
    errs = errors_of(options=opts(("a", True)))
    assert COUNT_ERROR in errs


def test_sapte_variante_este_invalid():
    options = opts(*[(str(i), i < 3) for i in range(7)])
    assert COUNT_ERROR in errors_of(options=options)


def test_sase_variante_este_valid():
    options = opts(*[(str(i), i < 3) for i in range(6)])
    assert len(make_multiple(options=options).options) == 6


def test_variante_duplicate_ignorand_majusculele_si_spatiile():
    errs = errors_of(options=opts(("Da", True), ("  da ", True), ("x", False)))
    assert "options: variantele trebuie sa fie distincte" in errs


def test_text_gol_este_invalid():
    assert "text: nu poate fi gol" in errors_of(text="  ")


def test_se_returneaza_toate_erorile():
    errs = errors_of(text="", options=opts(("a", True)))
    assert "text: nu poate fi gol" in errs
    assert COUNT_ERROR in errs
    assert MIN_CORRECT_ERROR in errs
    assert len(errs) == 3


def test_alegere_simpla_cu_doua_corecte_ramane_invalida():
    with pytest.raises(ValidationError) as exc:
        Question.create(
            "u1",
            QuestionType.SINGLE_CHOICE,
            "x",
            opts(("a", True), ("b", True)),
        )
    assert "options: trebuie sa existe exact un raspuns corect" in exc.value.errors


def test_update_din_alegere_simpla_in_alegere_multipla():
    q = Question.create(
        "u1", QuestionType.SINGLE_CHOICE, "x", opts(("a", True), ("b", False))
    )
    q.update(
        QuestionType.MULTIPLE_CHOICE,
        "y",
        opts(("a", True), ("b", True), ("c", False)),
    )
    assert q.type == QuestionType.MULTIPLE_CHOICE
    assert [o.is_correct for o in q.options] == [True, True, False]


# --- punctare partiala (3 corecte: 2, 3, 5; 1 gresita: 4) ---
# Regula: corecte bifate / total corecte; gresitele nu adauga si nu scad puncte.


def test_toate_corecte_si_nicio_gresita_da_scor_maxim():
    q = make_multiple()
    assert q.score(ids(q, "2", "3", "5")) == pytest.approx(1.0)


def test_nicio_varianta_bifata_da_zero():
    q = make_multiple()
    assert q.score(set()) == 0.0


def test_o_parte_din_corecte_da_scor_partial():
    q = make_multiple()
    assert q.score(ids(q, "2", "3")) == pytest.approx(2 / 3)


def test_mixt_corecte_si_gresite_gresita_nu_scade_punctajul():
    q = make_multiple()
    assert q.score(ids(q, "2", "3", "4")) == pytest.approx(2 / 3)


def test_doar_gresite_da_zero_nu_negativ():
    q = make_multiple()
    assert q.score(ids(q, "4")) == 0.0


def test_toate_bifate_cu_o_singura_gresita_da_scor_maxim():
    q = make_multiple()
    assert q.score(ids(q, "2", "3", "4", "5")) == pytest.approx(1.0)


def test_bifarea_tuturor_variantelor_da_scor_maxim_regula_din_issue():
    q = make_multiple(opts(("a", True), ("b", True), ("c", False), ("d", False), ("e", False)))
    assert q.score(ids(q, "a", "b", "c", "d", "e")) == pytest.approx(1.0)


def test_toate_variantele_corecte_bifate_da_scor_maxim():
    q = make_multiple(opts(("a", True), ("b", True)))
    assert q.score(ids(q, "a", "b")) == pytest.approx(1.0)


def test_id_necunoscut_este_invalid():
    q = make_multiple()
    with pytest.raises(ValidationError) as exc:
        q.score({"nu-exista"})
    assert "selected: contine variante necunoscute" in exc.value.errors


def test_scorul_la_alegere_simpla():
    q = Question.create(
        "u1", QuestionType.SINGLE_CHOICE, "x", opts(("a", True), ("b", False))
    )
    assert q.score(ids(q, "a")) == pytest.approx(1.0)
    assert q.score(ids(q, "b")) == 0.0