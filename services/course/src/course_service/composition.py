from collections.abc import Callable

import grpc
from psycopg_pool import ConnectionPool

from course_service.courses.application.course_service import CourseService
from course_service.courses.application.enrollment_service import EnrollmentService
from course_service.courses.application.group_service import GroupService
from course_service.courses.application.ports import IdentityClient
from course_service.courses.grpc.course_servicer import CourseServicer
from course_service.courses.infrastructure.postgres_repository import (
    PostgresCourseRepository,
    PostgresEnrollmentRepository,
    PostgresGroupRepository,
)
from course_service.generated.course.v1 import course_pb2_grpc


def register_services(
    pool: ConnectionPool,
    identity_client: IdentityClient,
) -> Callable[[grpc.Server], None]:
    course_repo = PostgresCourseRepository(pool)
    enrollment_repo = PostgresEnrollmentRepository(pool)
    group_repo = PostgresGroupRepository(pool)

    course_service = CourseService(course_repo, identity_client)
    enrollment_service = EnrollmentService(enrollment_repo, course_repo, identity_client)
    group_service = GroupService(group_repo, course_repo)

    def register(server: grpc.Server) -> None:
        course_pb2_grpc.add_CourseServiceServicer_to_server(
            CourseServicer(course_service, group_service, enrollment_service),
            server,
        )

    return register
