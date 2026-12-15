from contextlib import contextmanager
from datetime import UTC, datetime

import pytest
from psycopg import errors as pg_errors

from course_service.courses.domain.course import Course
from course_service.courses.domain.enrollment import Enrollment
from course_service.courses.domain.group import Group
from course_service.courses.infrastructure.postgres_repository import (
    DuplicateEnrollmentCodeError,
    PostgresCourseRepository,
    PostgresEnrollmentRepository,
    PostgresGroupRepository,
)
from course_service.shared.errors import DomainError, ErrorCode

PROF_ID = "11111111-1111-4111-8111-111111111111"
COURSE_ID = "22222222-2222-4222-8222-222222222222"


class FakeCursor:
    def __init__(self, handler) -> None:
        self._handler = handler
        self._result = None
        self._results: list = []

    def execute(self, query: str, params=()) -> None:
        self._result, self._results = self._handler(query, params)

    def fetchone(self):
        return self._result

    def fetchall(self):
        return self._results

    def __enter__(self):
        return self

    def __exit__(self, *args) -> None:
        return None


class FakeConnection:
    def __init__(self, handler) -> None:
        self._handler = handler
        self.committed = False

    def cursor(self) -> FakeCursor:
        return FakeCursor(self._handler)

    def commit(self) -> None:
        self.committed = True

    def __enter__(self):
        return self

    def __exit__(self, *args) -> None:
        return None


class FakePool:
    def __init__(self, handler) -> None:
        self._handler = handler
        self.last_conn: FakeConnection | None = None

    @contextmanager
    def connection(self):
        conn = FakeConnection(self._handler)
        self.last_conn = conn
        yield conn


def _make_pg_error(exc_cls, constraint_name: str):
    exc = exc_cls("constraint violation")
    diag = type("Diag", (), {"constraint_name": constraint_name})()
    exc._diag = diag  # noqa: SLF001
    # Ensure getattr(exc, "diag") returns our fake diag in unit tests
    type(exc).diag = property(lambda self: self._diag)  # type: ignore[assignment]
    return exc


def test_postgres_course_repository_add_si_get() -> None:
    now = datetime.now(UTC)
    course = Course.create(name="Algoritmi", professor_id=PROF_ID)
    captured: list[tuple[str, tuple]] = []

    row = (course.id, course.name, course.enrollment_code, course.professor_id, now, now)

    def handler(query: str, params: tuple):
        captured.append((query, params))
        if "INSERT INTO courses" in query or "WHERE id = %s" in query:
            return row, []
        return None, []

    pool = FakePool(handler)
    repo = PostgresCourseRepository(pool)  # type: ignore[arg-type]

    saved = repo.add(course)
    assert saved.id == course.id
    assert saved.enrollment_code == course.enrollment_code
    assert pool.last_conn is not None and pool.last_conn.committed

    fetched = repo.get_by_id(course.id)
    assert fetched is not None
    assert fetched.name == "Algoritmi"


def test_postgres_course_repository_mapeaza_unique_violation() -> None:
    course = Course.create(name="Algoritmi", professor_id=PROF_ID)

    def name_violation(query: str, params: tuple):
        raise _make_pg_error(pg_errors.UniqueViolation, "courses_name_lower_uq")

    repo_name = PostgresCourseRepository(FakePool(name_violation))  # type: ignore[arg-type]
    with pytest.raises(DomainError) as exc_name:
        repo_name.add(course)
    assert exc_name.value.code == ErrorCode.ALREADY_EXISTS

    def code_violation(query: str, params: tuple):
        raise _make_pg_error(pg_errors.UniqueViolation, "courses_enrollment_code_key")

    repo_code = PostgresCourseRepository(FakePool(code_violation))  # type: ignore[arg-type]
    with pytest.raises(DuplicateEnrollmentCodeError):
        repo_code.add(course)


def test_postgres_course_repository_list_cu_si_fara_filtru() -> None:
    now = datetime.now(UTC)

    def handler(query: str, params: tuple):
        if "SELECT COUNT(*)" in query:
            return (1,), []
        return None, [(COURSE_ID, "Algoritmi", "ABCD2345", PROF_ID, now, now)]

    repo = PostgresCourseRepository(FakePool(handler))  # type: ignore[arg-type]
    items, total = repo.list(skip=0, limit=20, professor_id=PROF_ID)

    assert total == 1
    assert len(items) == 1
    assert items[0].professor_id == PROF_ID


def test_postgres_enrollment_repository_persista_si_mapeaza_duplicat() -> None:
    enrollment = Enrollment.create(COURSE_ID, PROF_ID)

    def ok_handler(query: str, params: tuple):
        assert "INSERT INTO enrollments" in query
        assert params == (
            enrollment.course_id,
            enrollment.student_id,
            enrollment.enrolled_at,
        )
        return (
            enrollment.course_id,
            enrollment.student_id,
            enrollment.enrolled_at,
        ), []

    pool = FakePool(ok_handler)
    repo = PostgresEnrollmentRepository(pool)  # type: ignore[arg-type]
    saved = repo.add(enrollment)
    assert saved == enrollment
    assert pool.last_conn is not None and pool.last_conn.committed

    def unique_violation(query: str, params: tuple):
        raise _make_pg_error(pg_errors.UniqueViolation, "enrollments_pkey")

    repo_duplicate = PostgresEnrollmentRepository(FakePool(unique_violation))  # type: ignore[arg-type]
    with pytest.raises(DomainError) as exc:
        repo_duplicate.add(enrollment)
    assert exc.value.code == ErrorCode.ALREADY_EXISTS


def test_postgres_group_repository_add_list_si_erori() -> None:
    now = datetime.now(UTC)
    group = Group.create(course_id=COURSE_ID, name="Grupa 1")

    def ok_handler(query: str, params: tuple):
        if "INSERT INTO groups" in query:
            return (group.id, group.course_id, group.name, now, now), []
        if "SELECT COUNT(*)" in query:
            return (1,), []
        return None, [(group.id, group.course_id, group.name, now, now)]

    repo = PostgresGroupRepository(FakePool(ok_handler))  # type: ignore[arg-type]
    saved = repo.add(group)
    assert saved.name == "Grupa 1"

    groups, total = repo.list_by_course(COURSE_ID, skip=0, limit=10)
    assert total == 1
    assert groups[0].id == group.id

    def fk_violation(query: str, params: tuple):
        raise _make_pg_error(pg_errors.ForeignKeyViolation, "groups_course_id_fkey")

    repo_fk = PostgresGroupRepository(FakePool(fk_violation))  # type: ignore[arg-type]
    with pytest.raises(DomainError) as exc_fk:
        repo_fk.add(group)
    assert exc_fk.value.code == ErrorCode.NOT_FOUND

    def uq_violation(query: str, params: tuple):
        raise _make_pg_error(pg_errors.UniqueViolation, "groups_course_id_name_lower_uq")

    repo_uq = PostgresGroupRepository(FakePool(uq_violation))  # type: ignore[arg-type]
    with pytest.raises(DomainError) as exc_uq:
        repo_uq.add(group)
    assert exc_uq.value.code == ErrorCode.ALREADY_EXISTS
