import uuid

from course_service.courses.application.ports import CourseRepository, IdentityClient
from course_service.courses.domain.course import (
    Course,
    generate_enrollment_code,
    is_valid_uuid,
)
from course_service.courses.infrastructure.postgres_repository import DuplicateEnrollmentCodeError
from course_service.shared.auth import PROFESSOR_ROLE
from course_service.shared.errors import (
    ValidationError,
    already_exists,
    conflict,
    failed_precondition,
    not_found,
)

DEFAULT_PAGE_SIZE = 20
MAX_PAGE_SIZE = 100
MAX_ENROLLMENT_CODE_ATTEMPTS = 5


class CourseService:
    def __init__(self, repository: CourseRepository, identity_client: IdentityClient) -> None:
        self._repo = repository
        self._identity = identity_client

    def create(self, name: str, professor_id: str) -> Course:
        course = Course.create(name=name, professor_id=professor_id)

        if self._repo.get_by_name(course.name) is not None:
            raise already_exists("name: exista deja un curs cu acest nume")

        professor = self._identity.get_user(course.professor_id)
        if professor is None:
            raise not_found("professor_id: profesorul nu exista")
        if not professor.is_active:
            raise failed_precondition("professor_id: contul profesorului este dezactivat")
        if professor.role.strip().lower() != PROFESSOR_ROLE:
            raise failed_precondition("professor_id: utilizatorul nu are rolul de profesor")

        for attempt in range(MAX_ENROLLMENT_CODE_ATTEMPTS):
            if attempt > 0:
                course.enrollment_code = generate_enrollment_code()
            try:
                return self._repo.add(course)
            except DuplicateEnrollmentCodeError:
                continue

        raise conflict("nu s-a putut genera un cod unic de inscriere")

    def get(self, course_id: str) -> Course:
        clean_id = course_id.strip()
        if not clean_id:
            raise ValidationError(["id: este obligatoriu"])
        if not is_valid_uuid(clean_id):
            raise ValidationError(["id: trebuie sa fie un UUID valid"])

        course = self._repo.get_by_id(str(uuid.UUID(clean_id)))
        if course is None:
            raise not_found("cursul nu exista")
        return course

    def list(
        self, page: int, page_size: int, professor_id: str | None = None
    ) -> tuple[list[Course], int]:
        page = max(page, 1)
        if page_size <= 0:
            page_size = DEFAULT_PAGE_SIZE
        page_size = min(page_size, MAX_PAGE_SIZE)

        normalized_professor_id: str | None = None
        if professor_id is not None and professor_id.strip():
            clean_prof_id = professor_id.strip()
            if not is_valid_uuid(clean_prof_id):
                raise ValidationError(["professor_id: trebuie sa fie un UUID valid"])
            normalized_professor_id = str(uuid.UUID(clean_prof_id))

        return self._repo.list((page - 1) * page_size, page_size, normalized_professor_id)
