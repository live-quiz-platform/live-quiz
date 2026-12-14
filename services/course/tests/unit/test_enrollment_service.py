import pytest

from course_service.courses.application.course_service import CourseService
from course_service.courses.application.enrollment_service import EnrollmentService
from course_service.courses.application.group_service import GroupService
from course_service.shared.errors import DomainError, ErrorCode, ValidationError

PROF_1 = "11111111-1111-4111-8111-111111111111"
STUDENT_1 = "33333333-3333-4333-8333-333333333333"
STUDENT_2 = "55555555-5555-4555-8555-555555555555"


@pytest.fixture
def course_service(course_repo, identity_client) -> CourseService:
    identity_client.add_user(PROF_1, role="professor", is_active=True)
    identity_client.add_user(STUDENT_1, role="student", is_active=True)
    identity_client.add_user(STUDENT_2, role="student", is_active=True)
    return CourseService(course_repo, identity_client)


@pytest.fixture
def enrollment_service(enrollment_repo, course_repo, identity_client) -> EnrollmentService:
    return EnrollmentService(enrollment_repo, course_repo, identity_client)


def test_enroll_student_cu_cod_valid(
    course_service: CourseService, enrollment_service: EnrollmentService
) -> None:
    course = course_service.create(name="Baze de Date", professor_id=PROF_1)

    enrollment = enrollment_service.enroll(
        student_id=STUDENT_1,
        enrollment_code=course.enrollment_code,
    )

    assert enrollment.student_id == STUDENT_1
    assert enrollment.course_id == course.id
    assert enrollment.course_name == "Baze de Date"


def test_enroll_cod_invalid_intoarce_not_found(enrollment_service: EnrollmentService) -> None:
    with pytest.raises(DomainError) as exc:
        enrollment_service.enroll(student_id=STUDENT_1, enrollment_code="ZZZZZZZZ")

    assert exc.value.code == ErrorCode.NOT_FOUND
    assert "cod" in exc.value.message.lower()


def test_enroll_cod_gol_este_invalid(enrollment_service: EnrollmentService) -> None:
    with pytest.raises(ValidationError) as exc:
        enrollment_service.enroll(student_id=STUDENT_1, enrollment_code="   ")

    assert any(item.startswith("enrollment_code:") for item in exc.value.errors)


def test_enroll_duplicat_intoarce_already_exists(
    course_service: CourseService, enrollment_service: EnrollmentService
) -> None:
    course = course_service.create(name="Algoritmi", professor_id=PROF_1)
    enrollment_service.enroll(student_id=STUDENT_1, enrollment_code=course.enrollment_code)

    with pytest.raises(DomainError) as exc:
        enrollment_service.enroll(student_id=STUDENT_1, enrollment_code=course.enrollment_code)

    assert exc.value.code == ErrorCode.ALREADY_EXISTS
    assert "inscris" in exc.value.message.lower()


def test_enroll_respinge_utilizator_care_nu_e_student(
    course_service: CourseService, enrollment_service: EnrollmentService
) -> None:
    course = course_service.create(name="Retele", professor_id=PROF_1)

    with pytest.raises(DomainError) as exc:
        enrollment_service.enroll(student_id=PROF_1, enrollment_code=course.enrollment_code)

    assert exc.value.code == ErrorCode.FAILED_PRECONDITION


def test_student_vede_cursurile_si_grupele_la_care_e_inscris(
    course_service: CourseService,
    enrollment_service: EnrollmentService,
    group_repo,
    course_repo,
) -> None:
    course_a = course_service.create(name="Sisteme Distribuite", professor_id=PROF_1)
    course_b = course_service.create(name="Grafica", professor_id=PROF_1)
    group_service = GroupService(group_repo, course_repo)
    group_service.create(course_id=course_a.id, name="Grupa 101")
    group_service.create(course_id=course_a.id, name="Grupa 102")
    group_service.create(course_id=course_b.id, name="Grupa 201")

    enrollment_service.enroll(student_id=STUDENT_1, enrollment_code=course_a.enrollment_code)

    courses, total = enrollment_service.list_student_courses(
        student_id=STUDENT_1, page=1, page_size=20
    )
    groups, group_total = enrollment_service.list_student_groups(
        student_id=STUDENT_1, page=1, page_size=20
    )

    assert total == 1
    assert courses[0].id == course_a.id
    assert group_total == 2
    assert {group.name for group in groups} == {"Grupa 101", "Grupa 102"}


def test_student_fara_inscrieri_primeste_liste_goale(
    enrollment_service: EnrollmentService,
) -> None:
    courses, total = enrollment_service.list_student_courses(
        student_id=STUDENT_2, page=1, page_size=20
    )
    groups, group_total = enrollment_service.list_student_groups(
        student_id=STUDENT_2, page=1, page_size=20
    )

    assert courses == []
    assert total == 0
    assert groups == []
    assert group_total == 0
