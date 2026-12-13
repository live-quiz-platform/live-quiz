from concurrent.futures import ThreadPoolExecutor

import grpc
import pytest

from course_service.courses.application.course_service import CourseService
from course_service.courses.application.enrollment_service import EnrollmentService
from course_service.courses.application.group_service import GroupService
from course_service.courses.grpc.course_servicer import CourseServicer
from course_service.courses.infrastructure.identity_client import GrpcIdentityClient
from course_service.generated.course.v1 import course_pb2, course_pb2_grpc
from course_service.generated.identity.v1 import identity_pb2, identity_pb2_grpc
from course_service.main import build_server
from tests.conftest import (
    InMemoryCourseRepository,
    InMemoryEnrollmentRepository,
    InMemoryGroupRepository,
)

ADMIN_META = (("x-user-id", "admin-1"), ("x-user-role", "administrator"))
PROF_1 = "11111111-1111-4111-8111-111111111111"
PROF_2 = "22222222-2222-4222-8222-222222222222"
STUDENT_1 = "33333333-3333-4333-8333-333333333333"
STUDENT_2 = "55555555-5555-4555-8555-555555555555"
INACTIVE_PROF = "44444444-4444-4444-8444-444444444444"


class FakeIdentityServicer(identity_pb2_grpc.IdentityServiceServicer):
    def __init__(self) -> None:
        self.users = {
            PROF_1: identity_pb2.GetUserResponse(
                user_id=PROF_1,
                email="prof1@example.com",
                display_name="Prof One",
                role="professor",
                is_active=True,
            ),
            PROF_2: identity_pb2.GetUserResponse(
                user_id=PROF_2,
                email="prof2@example.com",
                display_name="Prof Two",
                role="professor",
                is_active=True,
            ),
            STUDENT_1: identity_pb2.GetUserResponse(
                user_id=STUDENT_1,
                email="stud1@example.com",
                display_name="Student One",
                role="student",
                is_active=True,
            ),
            INACTIVE_PROF: identity_pb2.GetUserResponse(
                user_id=INACTIVE_PROF,
                email="inactive@example.com",
                display_name="Inactive Prof",
                role="professor",
                is_active=False,
            ),
        }

    def GetUser(self, request, context: grpc.ServicerContext):
        user = self.users.get(request.user_id)
        if user is None:
            context.abort(grpc.StatusCode.NOT_FOUND, "user not found")
        return user


@pytest.fixture
def course_stub():
    identity_server = grpc.server(ThreadPoolExecutor(max_workers=4))
    identity_pb2_grpc.add_IdentityServiceServicer_to_server(FakeIdentityServicer(), identity_server)
    identity_port = identity_server.add_insecure_port("127.0.0.1:0")
    identity_server.start()

    identity_client = GrpcIdentityClient(target=f"127.0.0.1:{identity_port}")
    course_repo = InMemoryCourseRepository()
    enrollment_repo = InMemoryEnrollmentRepository()
    group_repo = InMemoryGroupRepository(course_repo)
    course_svc = CourseService(course_repo, identity_client)
    enrollment_svc = EnrollmentService(enrollment_repo, course_repo, identity_client)
    group_svc = GroupService(group_repo, course_repo)

    def register(server: grpc.Server) -> None:
        course_pb2_grpc.add_CourseServiceServicer_to_server(
            CourseServicer(course_svc, group_svc, enrollment_svc), server
        )

    course_server, course_port = build_server(0, register=register)
    course_server.start()

    with grpc.insecure_channel(f"127.0.0.1:{course_port}") as channel:
        yield course_pb2_grpc.CourseServiceStub(channel)

    course_server.stop(grace=None)
    identity_client.close()
    identity_server.stop(grace=None)


def test_flux_complet_cursuri_si_grupe_prin_grpc(
    course_stub: course_pb2_grpc.CourseServiceStub,
) -> None:
    created = course_stub.CreateCourse(
        course_pb2.CreateCourseRequest(name="Sisteme Distribuite", professor_id=PROF_1),
        metadata=ADMIN_META,
    )
    assert created.course.id
    assert created.course.name == "Sisteme Distribuite"
    assert len(created.course.enrollment_code) == 8
    assert created.course.professor_id == PROF_1

    fetched = course_stub.GetCourse(
        course_pb2.GetCourseRequest(id=created.course.id),
        metadata=ADMIN_META,
    )
    assert fetched.course.enrollment_code == created.course.enrollment_code

    group_resp = course_stub.CreateGroup(
        course_pb2.CreateGroupRequest(course_id=created.course.id, name="Grupa 101"),
        metadata=ADMIN_META,
    )
    assert group_resp.group.course_id == created.course.id
    assert group_resp.group.name == "Grupa 101"

    groups_resp = course_stub.ListCourseGroups(
        course_pb2.ListCourseGroupsRequest(course_id=created.course.id, page=1, page_size=10),
        metadata=ADMIN_META,
    )
    assert groups_resp.total == 1
    assert groups_resp.groups[0].name == "Grupa 101"


def test_list_courses_filtrare_profesor_si_restrictie_rol(
    course_stub: course_pb2_grpc.CourseServiceStub,
) -> None:
    course_stub.CreateCourse(
        course_pb2.CreateCourseRequest(name="Curs Prof 1", professor_id=PROF_1),
        metadata=ADMIN_META,
    )
    course_stub.CreateCourse(
        course_pb2.CreateCourseRequest(name="Curs Prof 2", professor_id=PROF_2),
        metadata=ADMIN_META,
    )

    prof1_meta = (("x-user-id", PROF_1), ("x-user-role", "professor"))
    prof_courses = course_stub.ListCourses(
        course_pb2.ListCoursesRequest(page=1, page_size=20),
        metadata=prof1_meta,
    )
    assert prof_courses.total == 1
    assert prof_courses.courses[0].name == "Curs Prof 1"

    with pytest.raises(grpc.RpcError) as exc_forbidden:
        course_stub.ListCourses(
            course_pb2.ListCoursesRequest(page=1, page_size=20, professor_id=PROF_2),
            metadata=prof1_meta,
        )
    assert exc_forbidden.value.code() == grpc.StatusCode.PERMISSION_DENIED


def test_erori_grpc_mapate_corect(course_stub: course_pb2_grpc.CourseServiceStub) -> None:
    with pytest.raises(grpc.RpcError) as exc_invalid:
        course_stub.CreateCourse(
            course_pb2.CreateCourseRequest(name="", professor_id="bad"),
            metadata=ADMIN_META,
        )
    assert exc_invalid.value.code() == grpc.StatusCode.INVALID_ARGUMENT

    with pytest.raises(grpc.RpcError) as exc_bad_course_id:
        course_stub.GetCourse(
            course_pb2.GetCourseRequest(id="bad"),
            metadata=ADMIN_META,
        )
    assert exc_bad_course_id.value.code() == grpc.StatusCode.INVALID_ARGUMENT

    with pytest.raises(grpc.RpcError) as exc_bad_group_id:
        course_stub.GetGroup(
            course_pb2.GetGroupRequest(id="bad"),
            metadata=ADMIN_META,
        )
    assert exc_bad_group_id.value.code() == grpc.StatusCode.INVALID_ARGUMENT

    with pytest.raises(grpc.RpcError) as exc_not_found:
        course_stub.CreateCourse(
            course_pb2.CreateCourseRequest(
                name="Curs Fara Prof",
                professor_id="99999999-9999-4999-8999-999999999999",
            ),
            metadata=ADMIN_META,
        )
    assert exc_not_found.value.code() == grpc.StatusCode.NOT_FOUND

    with pytest.raises(grpc.RpcError) as exc_student:
        course_stub.CreateCourse(
            course_pb2.CreateCourseRequest(name="Curs Student", professor_id=STUDENT_1),
            metadata=ADMIN_META,
        )
    assert exc_student.value.code() == grpc.StatusCode.FAILED_PRECONDITION

    with pytest.raises(grpc.RpcError) as exc_inactive:
        course_stub.CreateCourse(
            course_pb2.CreateCourseRequest(name="Curs Inactiv", professor_id=INACTIVE_PROF),
            metadata=ADMIN_META,
        )
    assert exc_inactive.value.code() == grpc.StatusCode.FAILED_PRECONDITION

    course_stub.CreateCourse(
        course_pb2.CreateCourseRequest(name="Algoritmi", professor_id=PROF_1),
        metadata=ADMIN_META,
    )
    with pytest.raises(grpc.RpcError) as exc_dup:
        course_stub.CreateCourse(
            course_pb2.CreateCourseRequest(name="algoritmi", professor_id=PROF_2),
            metadata=ADMIN_META,
        )
    assert exc_dup.value.code() == grpc.StatusCode.ALREADY_EXISTS

    with pytest.raises(grpc.RpcError) as exc_group_no_course:
        course_stub.CreateGroup(
            course_pb2.CreateGroupRequest(
                course_id="99999999-9999-4999-8999-999999999999",
                name="Grupa X",
            ),
            metadata=ADMIN_META,
        )
    assert exc_group_no_course.value.code() == grpc.StatusCode.NOT_FOUND


def test_inscriere_student_prin_cod_si_erori_grpc(
    course_stub: course_pb2_grpc.CourseServiceStub,
) -> None:
    created = course_stub.CreateCourse(
        course_pb2.CreateCourseRequest(name="MOPS", professor_id=PROF_1),
        metadata=ADMIN_META,
    )
    student_meta = (("x-user-id", STUDENT_1), ("x-user-role", "student"))

    enrolled = course_stub.EnrollCourse(
        course_pb2.EnrollCourseRequest(
            student_id=STUDENT_1,
            enrollment_code=created.course.enrollment_code.lower(),
        ),
        metadata=student_meta,
    )
    assert enrolled.enrollment.course_id == created.course.id
    assert enrolled.enrollment.student_id == STUDENT_1
    assert enrolled.enrollment.enrolled_at

    with pytest.raises(grpc.RpcError) as exc_duplicate:
        course_stub.EnrollCourse(
            course_pb2.EnrollCourseRequest(
                student_id=STUDENT_1,
                enrollment_code=created.course.enrollment_code,
            ),
            metadata=student_meta,
        )
    assert exc_duplicate.value.code() == grpc.StatusCode.ALREADY_EXISTS

    with pytest.raises(grpc.RpcError) as exc_invalid_code:
        course_stub.EnrollCourse(
            course_pb2.EnrollCourseRequest(
                student_id=STUDENT_1,
                enrollment_code="ABCDEFGH",
            ),
            metadata=student_meta,
        )
    assert exc_invalid_code.value.code() == grpc.StatusCode.NOT_FOUND

    with pytest.raises(grpc.RpcError) as exc_wrong_role:
        course_stub.EnrollCourse(
            course_pb2.EnrollCourseRequest(
                student_id=STUDENT_1,
                enrollment_code=created.course.enrollment_code,
            ),
            metadata=ADMIN_META,
        )
    assert exc_wrong_role.value.code() == grpc.StatusCode.PERMISSION_DENIED

    with pytest.raises(grpc.RpcError) as exc_mismatched_student:
        course_stub.EnrollCourse(
            course_pb2.EnrollCourseRequest(
                student_id=STUDENT_2,
                enrollment_code=created.course.enrollment_code,
            ),
            metadata=student_meta,
        )
    assert exc_mismatched_student.value.code() == grpc.StatusCode.PERMISSION_DENIED
