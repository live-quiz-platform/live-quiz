import pytest

from course_service.courses.application.course_service import CourseService
from course_service.courses.application.enrollment_service import EnrollmentService
from course_service.shared.errors import DomainError, ErrorCode, ValidationError

PROF_1 = "11111111-1111-4111-8111-111111111111"
STUDENT_1 = "33333333-3333-4333-8333-333333333333"
STUDENT_2 = "55555555-5555-4555-8555-555555555555"


@pytest.fixture
def enrollment_context(course_repo, identity_client, enrollment_repo):
    identity_client.add_user(PROF_1, role="professor")
    identity_client.add_user(STUDENT_1, role="student")
    course = CourseService(course_repo, identity_client).create("MOPS", PROF_1)
    service = EnrollmentService(enrollment_repo, course_repo, identity_client)
    return service, course


def test_enroll_student_by_case_insensitive_code(enrollment_context) -> None:
    service, course = enrollment_context

    enrollment = service.enroll(STUDENT_1, f" {course.enrollment_code.lower()} ")

    assert enrollment.course_id == course.id
    assert enrollment.student_id == STUDENT_1
    assert enrollment.enrolled_at.tzinfo is not None


def test_enroll_rejects_invalid_code(enrollment_context) -> None:
    service, _ = enrollment_context

    with pytest.raises(DomainError) as exc:
        service.enroll(STUDENT_1, "NOTACODE")

    assert exc.value.code == ErrorCode.NOT_FOUND


def test_enroll_rejects_duplicate_membership(enrollment_context) -> None:
    service, course = enrollment_context
    service.enroll(STUDENT_1, course.enrollment_code)

    with pytest.raises(DomainError) as exc:
        service.enroll(STUDENT_1, course.enrollment_code)

    assert exc.value.code == ErrorCode.ALREADY_EXISTS


def test_enroll_requires_an_active_student(enrollment_context, identity_client) -> None:
    service, course = enrollment_context
    identity_client.add_user(STUDENT_2, role="professor")

    with pytest.raises(DomainError) as exc:
        service.enroll(STUDENT_2, course.enrollment_code)

    assert exc.value.code == ErrorCode.FAILED_PRECONDITION


def test_enroll_rejects_malformed_student_id(enrollment_context) -> None:
    service, course = enrollment_context

    with pytest.raises(ValidationError):
        service.enroll("not-a-uuid", course.enrollment_code)
