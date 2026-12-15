from dataclasses import dataclass
from typing import Protocol

from course_service.courses.domain.course import Course
from course_service.courses.domain.enrollment import Enrollment
from course_service.courses.domain.group import Group


@dataclass(frozen=True)
class IdentityUser:
    user_id: str
    email: str
    display_name: str
    role: str
    is_active: bool


class IdentityClient(Protocol):
    def get_user(self, user_id: str) -> IdentityUser | None: ...


class CourseRepository(Protocol):
    def add(self, course: Course) -> Course: ...

    def get_by_id(self, course_id: str) -> Course | None: ...

    def get_by_name(self, name: str) -> Course | None: ...

    def get_by_enrollment_code(self, enrollment_code: str) -> Course | None: ...

    def list(
        self, skip: int, limit: int, professor_id: str | None = None
    ) -> tuple[list[Course], int]: ...


class EnrollmentRepository(Protocol):
    def add(self, enrollment: Enrollment) -> Enrollment: ...


class GroupRepository(Protocol):
    def add(self, group: Group) -> Group: ...

    def get_by_id(self, group_id: str) -> Group | None: ...

    def get_by_course_and_name(self, course_id: str, name: str) -> Group | None: ...

    def list_by_course(self, course_id: str, skip: int, limit: int) -> tuple[list[Group], int]: ...
