import uuid

import pytest

from course_service.courses.domain.group import MAX_GROUP_NAME_LENGTH, Group
from course_service.shared.errors import ValidationError

COURSE_ID = "22222222-2222-4222-8222-222222222222"


def test_create_group_valideaza_si_normalizeaza() -> None:
    group = Group.create(course_id=f" {COURSE_ID} ", name="  Grupa   101 ")

    assert uuid.UUID(group.id)
    assert group.course_id == COURSE_ID
    assert group.name == "Grupa 101"


def test_create_group_raporteaza_toate_erorile_impreuna() -> None:
    with pytest.raises(ValidationError) as exc:
        Group.create(course_id="bad", name="")

    assert len(exc.value.errors) == 2
    assert any(err.startswith("course_id:") for err in exc.value.errors)
    assert any(err.startswith("name:") for err in exc.value.errors)


def test_create_group_respinge_course_id_gol_si_nume_prea_lung() -> None:
    with pytest.raises(ValidationError) as exc:
        Group.create(course_id="   ", name="G" * (MAX_GROUP_NAME_LENGTH + 1))

    assert len(exc.value.errors) == 2
    assert exc.value.errors[0] == "course_id: este obligatoriu"
    assert exc.value.errors[1].startswith("name:")
