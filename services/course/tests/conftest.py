from dataclasses import replace

import pytest

from course_service.courses.application.ports import IdentityUser
from course_service.courses.domain.course import Course
from course_service.courses.domain.enrollment import Enrollment
from course_service.courses.domain.group import Group
from course_service.courses.infrastructure.postgres_repository import (
    DuplicateEnrollmentCodeError,
)
from course_service.shared.errors import already_exists, not_found, unavailable


class InMemoryCourseRepository:
    def __init__(self) -> None:
        self.items: dict[str, Course] = {}

    def add(self, course: Course) -> Course:
        for existing in self.items.values():
            if existing.name.lower() == course.name.lower():
                raise already_exists("name: exista deja un curs cu acest nume")
            if existing.enrollment_code == course.enrollment_code:
                raise DuplicateEnrollmentCodeError("enrollment code already exists")
        stored = replace(course)
        self.items[stored.id] = stored
        return replace(stored)

    def get_by_id(self, course_id: str) -> Course | None:
        course = self.items.get(course_id)
        return replace(course) if course else None

    def get_by_name(self, name: str) -> Course | None:
        target = name.lower()
        for course in self.items.values():
            if course.name.lower() == target:
                return replace(course)
        return None

    def get_by_enrollment_code(self, enrollment_code: str) -> Course | None:
        for course in self.items.values():
            if course.enrollment_code == enrollment_code:
                return replace(course)
        return None

    def list(
        self, skip: int, limit: int, professor_id: str | None = None
    ) -> tuple[list[Course], int]:
        filtered = [
            replace(c)
            for c in self.items.values()
            if professor_id is None or c.professor_id == professor_id
        ]
        filtered.sort(key=lambda c: (c.created_at, c.id))
        return filtered[skip : skip + limit], len(filtered)


class InMemoryGroupRepository:
    def __init__(self, course_repo: InMemoryCourseRepository) -> None:
        self._courses = course_repo
        self.items: dict[str, Group] = {}

    def add(self, group: Group) -> Group:
        if self._courses.get_by_id(group.course_id) is None:
            raise not_found("cursul nu exista")
        for existing in self.items.values():
            if (
                existing.course_id == group.course_id
                and existing.name.lower() == group.name.lower()
            ):
                raise already_exists("name: exista deja o grupa cu acest nume in curs")
        stored = replace(group)
        self.items[stored.id] = stored
        return replace(stored)

    def get_by_id(self, group_id: str) -> Group | None:
        group = self.items.get(group_id)
        return replace(group) if group else None

    def get_by_course_and_name(self, course_id: str, name: str) -> Group | None:
        target = name.lower()
        for group in self.items.values():
            if group.course_id == course_id and group.name.lower() == target:
                return replace(group)
        return None

    def list_by_course(self, course_id: str, skip: int, limit: int) -> tuple[list[Group], int]:
        filtered = [replace(g) for g in self.items.values() if g.course_id == course_id]
        filtered.sort(key=lambda g: (g.created_at, g.id))
        return filtered[skip : skip + limit], len(filtered)


class InMemoryEnrollmentRepository:
    def __init__(self) -> None:
        self.items: dict[tuple[str, str], Enrollment] = {}

    def add(self, enrollment: Enrollment) -> Enrollment:
        key = (enrollment.course_id, enrollment.student_id)
        if key in self.items:
            raise already_exists("studentul este deja inscris la acest curs")
        self.items[key] = enrollment
        return enrollment


class FakeIdentityClient:
    def __init__(self) -> None:
        self.users: dict[str, IdentityUser] = {}
        self.is_unavailable = False

    def add_user(
        self,
        user_id: str,
        role: str = "professor",
        is_active: bool = True,
        email: str = "user@example.com",
        display_name: str = "User",
    ) -> IdentityUser:
        user = IdentityUser(
            user_id=user_id,
            email=email,
            display_name=display_name,
            role=role,
            is_active=is_active,
        )
        self.users[user_id] = user
        return user

    def get_user(self, user_id: str) -> IdentityUser | None:
        if self.is_unavailable:
            raise unavailable("serviciul identity este indisponibil")
        return self.users.get(user_id)


@pytest.fixture
def course_repo() -> InMemoryCourseRepository:
    return InMemoryCourseRepository()


@pytest.fixture
def group_repo(course_repo: InMemoryCourseRepository) -> InMemoryGroupRepository:
    return InMemoryGroupRepository(course_repo)


@pytest.fixture
def enrollment_repo() -> InMemoryEnrollmentRepository:
    return InMemoryEnrollmentRepository()


@pytest.fixture
def identity_client() -> FakeIdentityClient:
    return FakeIdentityClient()
