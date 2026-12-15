import uuid

from course_service.courses.application.ports import (
    CourseRepository,
    EnrollmentRepository,
    IdentityClient,
)
from course_service.courses.domain.course import (
    ENROLLMENT_CODE_ALPHABET,
    ENROLLMENT_CODE_LENGTH,
    is_valid_uuid,
)
from course_service.courses.domain.enrollment import Enrollment
from course_service.shared.auth import STUDENT_ROLE
from course_service.shared.errors import (
    ValidationError,
    failed_precondition,
    not_found,
)


class EnrollmentService:
    def __init__(
        self,
        enrollment_repository: EnrollmentRepository,
        course_repository: CourseRepository,
        identity_client: IdentityClient,
    ) -> None:
        self._enrollments = enrollment_repository
        self._courses = course_repository
        self._identity = identity_client

    def enroll(self, student_id: str, enrollment_code: str) -> Enrollment:
        clean_student_id = student_id.strip()
        if not clean_student_id:
            raise ValidationError(["student_id: este obligatoriu"])
        if not is_valid_uuid(clean_student_id):
            raise ValidationError(["student_id: trebuie sa fie un UUID valid"])
        clean_student_id = str(uuid.UUID(clean_student_id))

        code = enrollment_code.strip().upper()
        if not code:
            raise ValidationError(["enrollment_code: este obligatoriu"])
        if len(code) != ENROLLMENT_CODE_LENGTH or any(
            character not in ENROLLMENT_CODE_ALPHABET for character in code
        ):
            raise not_found("codul de inscriere este invalid")

        student = self._identity.get_user(clean_student_id)
        if student is None:
            raise not_found("studentul nu exista")
        if not student.is_active:
            raise failed_precondition("student_id: contul studentului este dezactivat")
        if student.role.strip().lower() != STUDENT_ROLE:
            raise failed_precondition("student_id: utilizatorul nu are rolul de student")

        course = self._courses.get_by_enrollment_code(code)
        if course is None:
            raise not_found("codul de inscriere este invalid")

        enrollment = Enrollment.create(course.id, student.user_id)
        return self._enrollments.add(enrollment)
