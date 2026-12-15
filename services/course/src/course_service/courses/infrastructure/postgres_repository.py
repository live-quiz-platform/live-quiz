from typing import Any

from psycopg import errors as pg_errors
from psycopg_pool import ConnectionPool

from course_service.courses.domain.course import Course
from course_service.courses.domain.enrollment import Enrollment
from course_service.courses.domain.group import Group
from course_service.shared.errors import already_exists, not_found


class DuplicateEnrollmentCodeError(Exception):
    """Raised when a generated enrollment code collides with an existing course."""


def _row_to_course(row: tuple[Any, ...]) -> Course:
    return Course(
        id=str(row[0]),
        name=row[1],
        enrollment_code=row[2],
        professor_id=str(row[3]),
        created_at=row[4],
        updated_at=row[5],
    )


def _row_to_group(row: tuple[Any, ...]) -> Group:
    return Group(
        id=str(row[0]),
        course_id=str(row[1]),
        name=row[2],
        created_at=row[3],
        updated_at=row[4],
    )


def _row_to_enrollment(row: tuple[Any, ...]) -> Enrollment:
    return Enrollment(
        course_id=str(row[0]),
        student_id=str(row[1]),
        enrolled_at=row[2],
    )


def _constraint_name(exc: pg_errors.Error) -> str:
    diag = getattr(exc, "diag", None)
    return (getattr(diag, "constraint_name", None) or "").lower()


class PostgresCourseRepository:
    def __init__(self, pool: ConnectionPool) -> None:
        self._pool = pool

    def add(self, course: Course) -> Course:
        query = """
            INSERT INTO courses (
                id,
                name,
                enrollment_code,
                professor_id,
                created_at,
                updated_at
            )
            VALUES (%s, %s, %s, %s, %s, %s)
            RETURNING
                id::text,
                name,
                enrollment_code,
                professor_id::text,
                created_at,
                updated_at
        """
        try:
            with self._pool.connection() as conn, conn.cursor() as cur:
                cur.execute(
                    query,
                    (
                        course.id,
                        course.name,
                        course.enrollment_code,
                        course.professor_id,
                        course.created_at,
                        course.updated_at,
                    ),
                )
                row = cur.fetchone()
                conn.commit()
        except pg_errors.UniqueViolation as exc:
            constraint = _constraint_name(exc)
            if "enrollment_code" in constraint:
                raise DuplicateEnrollmentCodeError("enrollment code already exists") from exc
            raise already_exists("name: exista deja un curs cu acest nume") from exc

        assert row is not None
        return _row_to_course(row)

    def get_by_id(self, course_id: str) -> Course | None:
        query = """
            SELECT
                id::text,
                name,
                enrollment_code,
                professor_id::text,
                created_at,
                updated_at
            FROM courses
            WHERE id = %s
        """
        try:
            with self._pool.connection() as conn, conn.cursor() as cur:
                cur.execute(query, (course_id,))
                row = cur.fetchone()
        except pg_errors.InvalidTextRepresentation:
            return None

        return _row_to_course(row) if row is not None else None

    def get_by_name(self, name: str) -> Course | None:
        query = """
            SELECT
                id::text,
                name,
                enrollment_code,
                professor_id::text,
                created_at,
                updated_at
            FROM courses
            WHERE LOWER(name) = LOWER(%s)
        """
        with self._pool.connection() as conn, conn.cursor() as cur:
            cur.execute(query, (name,))
            row = cur.fetchone()

        return _row_to_course(row) if row is not None else None

    def get_by_enrollment_code(self, enrollment_code: str) -> Course | None:
        query = """
            SELECT
                id::text,
                name,
                enrollment_code,
                professor_id::text,
                created_at,
                updated_at
            FROM courses
            WHERE enrollment_code = %s
        """
        with self._pool.connection() as conn, conn.cursor() as cur:
            cur.execute(query, (enrollment_code,))
            row = cur.fetchone()

        return _row_to_course(row) if row is not None else None

    def list(
        self, skip: int, limit: int, professor_id: str | None = None
    ) -> tuple[list[Course], int]:
        where_clause = ""
        params: list[Any] = []
        if professor_id is not None:
            where_clause = "WHERE professor_id = %s"
            params.append(professor_id)

        count_query = f"SELECT COUNT(*) FROM courses {where_clause}"
        list_query = f"""
            SELECT
                id::text,
                name,
                enrollment_code,
                professor_id::text,
                created_at,
                updated_at
            FROM courses
            {where_clause}
            ORDER BY created_at ASC, id ASC
            OFFSET %s LIMIT %s
        """

        try:
            with self._pool.connection() as conn, conn.cursor() as cur:
                cur.execute(count_query, tuple(params))
                count_row = cur.fetchone()
                total = int(count_row[0]) if count_row is not None else 0

                cur.execute(list_query, (*params, skip, limit))
                rows = cur.fetchall()
        except pg_errors.InvalidTextRepresentation:
            return [], 0

        return [_row_to_course(row) for row in rows], total


class PostgresGroupRepository:
    def __init__(self, pool: ConnectionPool) -> None:
        self._pool = pool

    def add(self, group: Group) -> Group:
        query = """
            INSERT INTO groups (
                id,
                course_id,
                name,
                created_at,
                updated_at
            )
            VALUES (%s, %s, %s, %s, %s)
            RETURNING
                id::text,
                course_id::text,
                name,
                created_at,
                updated_at
        """
        try:
            with self._pool.connection() as conn, conn.cursor() as cur:
                cur.execute(
                    query,
                    (
                        group.id,
                        group.course_id,
                        group.name,
                        group.created_at,
                        group.updated_at,
                    ),
                )
                row = cur.fetchone()
                conn.commit()
        except pg_errors.ForeignKeyViolation as exc:
            raise not_found("cursul nu exista") from exc
        except pg_errors.UniqueViolation as exc:
            raise already_exists("name: exista deja o grupa cu acest nume in curs") from exc

        assert row is not None
        return _row_to_group(row)

    def get_by_id(self, group_id: str) -> Group | None:
        query = """
            SELECT
                id::text,
                course_id::text,
                name,
                created_at,
                updated_at
            FROM groups
            WHERE id = %s
        """
        try:
            with self._pool.connection() as conn, conn.cursor() as cur:
                cur.execute(query, (group_id,))
                row = cur.fetchone()
        except pg_errors.InvalidTextRepresentation:
            return None

        return _row_to_group(row) if row is not None else None

    def get_by_course_and_name(self, course_id: str, name: str) -> Group | None:
        query = """
            SELECT
                id::text,
                course_id::text,
                name,
                created_at,
                updated_at
            FROM groups
            WHERE course_id = %s AND LOWER(name) = LOWER(%s)
        """
        try:
            with self._pool.connection() as conn, conn.cursor() as cur:
                cur.execute(query, (course_id, name))
                row = cur.fetchone()
        except pg_errors.InvalidTextRepresentation:
            return None

        return _row_to_group(row) if row is not None else None

    def list_by_course(self, course_id: str, skip: int, limit: int) -> tuple[list[Group], int]:
        count_query = "SELECT COUNT(*) FROM groups WHERE course_id = %s"
        list_query = """
            SELECT
                id::text,
                course_id::text,
                name,
                created_at,
                updated_at
            FROM groups
            WHERE course_id = %s
            ORDER BY created_at ASC, id ASC
            OFFSET %s LIMIT %s
        """
        try:
            with self._pool.connection() as conn, conn.cursor() as cur:
                cur.execute(count_query, (course_id,))
                count_row = cur.fetchone()
                total = int(count_row[0]) if count_row is not None else 0

                cur.execute(list_query, (course_id, skip, limit))
                rows = cur.fetchall()
        except pg_errors.InvalidTextRepresentation:
            return [], 0

        return [_row_to_group(row) for row in rows], total


class PostgresEnrollmentRepository:
    def __init__(self, pool: ConnectionPool) -> None:
        self._pool = pool

    def add(self, enrollment: Enrollment) -> Enrollment:
        query = """
            INSERT INTO enrollments (course_id, student_id, enrolled_at)
            VALUES (%s, %s, %s)
            RETURNING course_id::text, student_id::text, enrolled_at
        """
        try:
            with self._pool.connection() as conn, conn.cursor() as cur:
                cur.execute(
                    query,
                    (enrollment.course_id, enrollment.student_id, enrollment.enrolled_at),
                )
                row = cur.fetchone()
                conn.commit()
        except pg_errors.ForeignKeyViolation as exc:
            raise not_found("cursul nu exista") from exc
        except pg_errors.UniqueViolation as exc:
            raise already_exists("studentul este deja inscris la acest curs") from exc

        assert row is not None
        return _row_to_enrollment(row)
