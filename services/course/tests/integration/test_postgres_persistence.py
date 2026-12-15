import os
import uuid

import pytest

from course_service.config import build_database_url
from course_service.courses.domain.course import Course
from course_service.courses.domain.enrollment import Enrollment
from course_service.courses.domain.group import Group
from course_service.courses.infrastructure.postgres_repository import (
    DuplicateEnrollmentCodeError,
    PostgresCourseRepository,
    PostgresEnrollmentRepository,
    PostgresGroupRepository,
)
from course_service.infrastructure.postgres import create_pool
from course_service.shared.errors import DomainError, ErrorCode

DATABASE_CONFIGURED = bool(
    os.environ.get("COURSE_DATABASE_URL", "").strip() or os.environ.get("POSTGRES_HOST", "").strip()
)
DATABASE_URL = build_database_url()

pytestmark = pytest.mark.skipif(
    not DATABASE_CONFIGURED,
    reason="Course PostgreSQL connection is not configured",
)


@pytest.fixture
def pg_pool():
    pool = create_pool(DATABASE_URL)
    yield pool
    pool.close()


def test_postgres_course_and_group_persistence(pg_pool) -> None:
    course_repo = PostgresCourseRepository(pg_pool)
    enrollment_repo = PostgresEnrollmentRepository(pg_pool)
    group_repo = PostgresGroupRepository(pg_pool)

    prof_id = str(uuid.uuid4())
    student_id = str(uuid.uuid4())
    unique_suffix = uuid.uuid4().hex[:8]
    course = Course.create(name=f"Curs PG {unique_suffix}", professor_id=prof_id)

    try:
        saved_course = course_repo.add(course)
        assert saved_course.id == course.id
        assert course_repo.get_by_id(course.id) is not None

        with pytest.raises(DomainError) as exc_dup_name:
            course_repo.add(Course.create(name=course.name.lower(), professor_id=prof_id))
        assert exc_dup_name.value.code == ErrorCode.ALREADY_EXISTS

        with pytest.raises(DuplicateEnrollmentCodeError):
            course_repo.add(
                Course.create(
                    name=f"Alt Curs {unique_suffix}",
                    professor_id=prof_id,
                    enrollment_code=course.enrollment_code,
                )
            )

        enrollment = Enrollment.create(course.id, student_id)
        saved_enrollment = enrollment_repo.add(enrollment)
        assert saved_enrollment.course_id == course.id
        assert saved_enrollment.student_id == student_id

        with pytest.raises(DomainError) as exc_dup_enrollment:
            enrollment_repo.add(Enrollment.create(course.id, student_id))
        assert exc_dup_enrollment.value.code == ErrorCode.ALREADY_EXISTS

        group = Group.create(course_id=course.id, name="Grupa 1")
        saved_group = group_repo.add(group)
        assert saved_group.course_id == course.id

        with pytest.raises(DomainError) as exc_dup_group:
            group_repo.add(Group.create(course_id=course.id, name="grupa 1"))
        assert exc_dup_group.value.code == ErrorCode.ALREADY_EXISTS

        groups, total = group_repo.list_by_course(course.id, skip=0, limit=10)
        assert total == 1
        assert groups[0].id == group.id
    finally:
        with pg_pool.connection() as conn, conn.cursor() as cur:
            cur.execute("DELETE FROM courses WHERE id = %s", (course.id,))
            conn.commit()
