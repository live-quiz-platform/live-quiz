import pytest

from course_service.courses.application.course_service import CourseService
from course_service.courses.infrastructure.postgres_repository import DuplicateEnrollmentCodeError
from course_service.shared.errors import DomainError, ErrorCode, ValidationError

PROF_1 = "11111111-1111-4111-8111-111111111111"
PROF_2 = "22222222-2222-4222-8222-222222222222"
STUDENT_1 = "33333333-3333-4333-8333-333333333333"


@pytest.fixture
def service(course_repo, identity_client) -> CourseService:
    identity_client.add_user(PROF_1, role="professor", is_active=True)
    identity_client.add_user(PROF_2, role="professor", is_active=True)
    identity_client.add_user(STUDENT_1, role="student", is_active=True)
    return CourseService(course_repo, identity_client)


def test_create_course_succes_cu_cod_generat(service: CourseService) -> None:
    course = service.create(name="Programare Web", professor_id=PROF_1)

    assert course.id
    assert course.name == "Programare Web"
    assert len(course.enrollment_code) == 8
    assert course.professor_id == PROF_1
    assert service.get(course.id).name == "Programare Web"


def test_create_course_respinge_nume_duplicat_case_insensitive(service: CourseService) -> None:
    service.create(name="Retele de Calculatoare", professor_id=PROF_1)

    with pytest.raises(DomainError) as exc:
        service.create(name="  retele   de calculatoare ", professor_id=PROF_2)

    assert exc.value.code == ErrorCode.ALREADY_EXISTS


def test_create_course_respinge_profesor_inexistent(service: CourseService) -> None:
    missing_id = "99999999-9999-4999-8999-999999999999"

    with pytest.raises(DomainError) as exc:
        service.create(name="Sisteme Distribuite", professor_id=missing_id)

    assert exc.value.code == ErrorCode.NOT_FOUND


def test_create_course_respinge_utilizator_fara_rol_profesor(service: CourseService) -> None:
    with pytest.raises(DomainError) as exc:
        service.create(name="Sisteme Distribuite", professor_id=STUDENT_1)

    assert exc.value.code == ErrorCode.FAILED_PRECONDITION


def test_create_course_respinge_profesor_inactiv(course_repo, identity_client) -> None:
    identity_client.add_user(PROF_1, role="professor", is_active=False)
    service = CourseService(course_repo, identity_client)

    with pytest.raises(DomainError) as exc:
        service.create(name="Compilatoare", professor_id=PROF_1)

    assert exc.value.code == ErrorCode.FAILED_PRECONDITION


def test_create_course_propaga_eroarea_cand_identity_este_indisponibil(
    course_repo, identity_client
) -> None:
    identity_client.is_unavailable = True
    service = CourseService(course_repo, identity_client)

    with pytest.raises(DomainError) as exc:
        service.create(name="Compilatoare", professor_id=PROF_1)

    assert exc.value.code == ErrorCode.UNAVAILABLE


def test_create_course_reincearca_la_coliziune_cod_inscriere(identity_client) -> None:
    identity_client.add_user(PROF_1, role="professor", is_active=True)

    class CollidingRepo:
        def __init__(self) -> None:
            self.attempts = 0
            self.codes: list[str] = []

        def get_by_name(self, name: str):
            return None

        def add(self, course):
            self.attempts += 1
            self.codes.append(course.enrollment_code)
            if self.attempts < 3:
                raise DuplicateEnrollmentCodeError("collision")
            return course

        def get_by_id(self, course_id: str):
            return None

        def list(self, skip: int, limit: int, professor_id: str | None = None):
            return [], 0

    repo = CollidingRepo()
    service = CourseService(repo, identity_client)
    course = service.create(name="Microservicii", professor_id=PROF_1)

    assert repo.attempts == 3
    assert len(set(repo.codes)) >= 2
    assert course.enrollment_code == repo.codes[-1]


def test_create_course_esueaza_dupa_epuizarea_incercarilor_cod(identity_client) -> None:
    identity_client.add_user(PROF_1, role="professor", is_active=True)

    class AlwaysCollidingRepo:
        def get_by_name(self, name: str):
            return None

        def add(self, course):
            raise DuplicateEnrollmentCodeError("collision")

        def get_by_id(self, course_id: str):
            return None

        def list(self, skip: int, limit: int, professor_id: str | None = None):
            return [], 0

    service = CourseService(AlwaysCollidingRepo(), identity_client)
    with pytest.raises(DomainError) as exc:
        service.create(name="Microservicii", professor_id=PROF_1)
    assert exc.value.code == ErrorCode.CONFLICT


def test_get_course_cazuri_eroare(service: CourseService) -> None:
    with pytest.raises(ValidationError):
        service.get("   ")

    with pytest.raises(ValidationError):
        service.get("not-a-uuid")

    with pytest.raises(DomainError) as exc_missing:
        service.get("99999999-9999-4999-8999-999999999999")
    assert exc_missing.value.code == ErrorCode.NOT_FOUND


def test_list_courses_paginare_si_filtrare_profesor(service: CourseService) -> None:
    service.create(name="Curs 1", professor_id=PROF_1)
    service.create(name="Curs 2", professor_id=PROF_2)
    service.create(name="Curs 3", professor_id=PROF_1)

    all_items, total = service.list(page=0, page_size=0)
    assert total == 3
    assert len(all_items) == 3

    prof1_items, prof1_total = service.list(page=1, page_size=1, professor_id=PROF_1)
    assert prof1_total == 2
    assert len(prof1_items) == 1
    assert prof1_items[0].name == "Curs 1"

    prof1_page2, _ = service.list(page=2, page_size=1, professor_id=PROF_1)
    assert [c.name for c in prof1_page2] == ["Curs 3"]


def test_list_courses_respinge_professor_id_invalid(service: CourseService) -> None:
    with pytest.raises(ValidationError):
        service.list(page=1, page_size=10, professor_id="invalid")
