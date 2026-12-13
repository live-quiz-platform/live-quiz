import uuid

from course_service.courses.application.ports import CourseRepository, GroupRepository
from course_service.courses.domain.course import is_valid_uuid
from course_service.courses.domain.group import Group
from course_service.shared.errors import ValidationError, already_exists, not_found

DEFAULT_PAGE_SIZE = 20
MAX_PAGE_SIZE = 100


class GroupService:
    def __init__(self, group_repo: GroupRepository, course_repo: CourseRepository) -> None:
        self._groups = group_repo
        self._courses = course_repo

    def create(self, course_id: str, name: str) -> Group:
        group = Group.create(course_id=course_id, name=name)

        if self._courses.get_by_id(group.course_id) is None:
            raise not_found("cursul nu exista")

        if self._groups.get_by_course_and_name(group.course_id, group.name) is not None:
            raise already_exists("name: exista deja o grupa cu acest nume in curs")

        return self._groups.add(group)

    def get(self, group_id: str) -> Group:
        clean_id = group_id.strip()
        if not clean_id:
            raise ValidationError(["id: este obligatoriu"])
        if not is_valid_uuid(clean_id):
            raise ValidationError(["id: trebuie sa fie un UUID valid"])

        group = self._groups.get_by_id(str(uuid.UUID(clean_id)))
        if group is None:
            raise not_found("grupa nu exista")
        return group

    def list_by_course(self, course_id: str, page: int, page_size: int) -> tuple[list[Group], int]:
        clean_course_id = course_id.strip()
        if not clean_course_id:
            raise ValidationError(["course_id: este obligatoriu"])
        if not is_valid_uuid(clean_course_id):
            raise not_found("cursul nu exista")

        normalized_course_id = str(uuid.UUID(clean_course_id))
        if self._courses.get_by_id(normalized_course_id) is None:
            raise not_found("cursul nu exista")

        page = max(page, 1)
        if page_size <= 0:
            page_size = DEFAULT_PAGE_SIZE
        page_size = min(page_size, MAX_PAGE_SIZE)

        return self._groups.list_by_course(
            normalized_course_id,
            (page - 1) * page_size,
            page_size,
        )
