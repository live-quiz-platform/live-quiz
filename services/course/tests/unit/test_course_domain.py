import uuid

import pytest

from course_service.courses.domain.course import (
    ENROLLMENT_CODE_ALPHABET,
    ENROLLMENT_CODE_LENGTH,
    MAX_COURSE_NAME_LENGTH,
    Course,
    generate_enrollment_code,
)
from course_service.shared.errors import ValidationError

PROF_ID = "11111111-1111-4111-8111-111111111111"


def test_create_course_valideaza_si_genereaza_id_si_cod() -> None:
    course = Course.create(name="  Algoritmi   si Structuri  ", professor_id=PROF_ID)

    assert uuid.UUID(course.id)
    assert course.name == "Algoritmi si Structuri"
    assert course.professor_id == PROF_ID
    assert len(course.enrollment_code) == ENROLLMENT_CODE_LENGTH
    assert set(course.enrollment_code).issubset(set(ENROLLMENT_CODE_ALPHABET))
    assert course.created_at == course.updated_at


def test_generate_enrollment_code_produce_coduri_distincte() -> None:
    codes = {generate_enrollment_code() for _ in range(50)}
    assert len(codes) == 50


def test_create_course_respinge_nume_gol_sau_prea_scurt() -> None:
    with pytest.raises(ValidationError) as exc_empty:
        Course.create(name="   ", professor_id=PROF_ID)
    assert exc_empty.value.errors == ["name: este obligatoriu"]

    with pytest.raises(ValidationError) as exc_short:
        Course.create(name="A", professor_id=PROF_ID)
    assert len(exc_short.value.errors) == 1
    assert exc_short.value.errors[0].startswith("name:")


def test_create_course_respinge_nume_prea_lung() -> None:
    with pytest.raises(ValidationError) as exc:
        Course.create(name="X" * (MAX_COURSE_NAME_LENGTH + 1), professor_id=PROF_ID)
    assert exc.value.errors[0].startswith("name:")


def test_create_course_raporteaza_toate_erorile_impreuna() -> None:
    with pytest.raises(ValidationError) as exc:
        Course.create(name="", professor_id="invalid-uuid")
    assert len(exc.value.errors) == 2
    assert any(err.startswith("name:") for err in exc.value.errors)
    assert any(err.startswith("professor_id:") for err in exc.value.errors)


def test_create_course_respinge_professor_id_lipsa() -> None:
    with pytest.raises(ValidationError) as exc:
        Course.create(name="Baze de date", professor_id="   ")
    assert exc.value.errors == ["professor_id: este obligatoriu"]
