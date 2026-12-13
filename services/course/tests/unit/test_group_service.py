import pytest

from course_service.courses.application.course_service import CourseService
from course_service.courses.application.group_service import GroupService
from course_service.shared.errors import DomainError, ErrorCode, ValidationError

PROF_1 = "11111111-1111-4111-8111-111111111111"


@pytest.fixture
def course_service(course_repo, identity_client) -> CourseService:
    identity_client.add_user(PROF_1, role="professor", is_active=True)
    return CourseService(course_repo, identity_client)


@pytest.fixture
def group_service(group_repo, course_repo) -> GroupService:
    return GroupService(group_repo, course_repo)


def test_create_group_succes_si_interogare(
    course_service: CourseService, group_service: GroupService
) -> None:
    course = course_service.create(name="MOPS", professor_id=PROF_1)
    group = group_service.create(course_id=course.id, name="Grupa 1")

    assert group.id
    assert group.course_id == course.id
    assert group.name == "Grupa 1"
    assert group_service.get(group.id).name == "Grupa 1"


def test_create_group_respinge_curs_inexistent(group_service: GroupService) -> None:
    with pytest.raises(DomainError) as exc:
        group_service.create(
            course_id="99999999-9999-4999-8999-999999999999",
            name="Grupa 1",
        )
    assert exc.value.code == ErrorCode.NOT_FOUND


def test_create_group_respinge_duplicat_in_acelasi_curs(
    course_service: CourseService, group_service: GroupService
) -> None:
    course = course_service.create(name="MOPS", professor_id=PROF_1)
    group_service.create(course_id=course.id, name="Grupa A")

    with pytest.raises(DomainError) as exc:
        group_service.create(course_id=course.id, name="  grupa  a ")
    assert exc.value.code == ErrorCode.ALREADY_EXISTS


def test_acelasi_nume_grupa_permis_in_cursuri_diferite(
    course_service: CourseService, group_service: GroupService
) -> None:
    c1 = course_service.create(name="Curs A", professor_id=PROF_1)
    c2 = course_service.create(name="Curs B", professor_id=PROF_1)

    g1 = group_service.create(course_id=c1.id, name="Grupa 101")
    g2 = group_service.create(course_id=c2.id, name="Grupa 101")

    assert g1.course_id == c1.id
    assert g2.course_id == c2.id


def test_list_course_groups_paginare_si_curs_inexistent(
    course_service: CourseService, group_service: GroupService
) -> None:
    c1 = course_service.create(name="Curs A", professor_id=PROF_1)
    c2 = course_service.create(name="Curs B", professor_id=PROF_1)

    group_service.create(course_id=c1.id, name="G1")
    group_service.create(course_id=c1.id, name="G2")
    group_service.create(course_id=c2.id, name="G-alt")

    items, total = group_service.list_by_course(c1.id, page=1, page_size=1)
    assert total == 2
    assert [g.name for g in items] == ["G1"]

    items_p2, _ = group_service.list_by_course(c1.id, page=2, page_size=1)
    assert [g.name for g in items_p2] == ["G2"]

    with pytest.raises(DomainError) as exc:
        group_service.list_by_course("99999999-9999-4999-8999-999999999999", page=1, page_size=10)
    assert exc.value.code == ErrorCode.NOT_FOUND


def test_get_group_cazuri_eroare(group_service: GroupService) -> None:
    with pytest.raises(ValidationError):
        group_service.get(" ")

    with pytest.raises(ValidationError):
        group_service.get("invalid-uuid")

    with pytest.raises(DomainError) as exc_missing:
        group_service.get("99999999-9999-4999-8999-999999999999")
    assert exc_missing.value.code == ErrorCode.NOT_FOUND
