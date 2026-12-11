import grpc
import pytest
from grpc_health.v1 import health_pb2, health_pb2_grpc

from course_service.main import build_server

CREATE_COURSE_METHOD = "/course.v1.CourseService/CreateCourse"
CREATE_GROUP_METHOD = "/course.v1.CourseService/CreateGroup"
GET_COURSE_METHOD = "/course.v1.CourseService/GetCourse"


@pytest.fixture
def channel():
    server, port = build_server(0)
    server.start()
    with grpc.insecure_channel(f"localhost:{port}") as ch:
        yield ch
    server.stop(grace=None)


def _call(
    channel: grpc.Channel, method: str, metadata: tuple[tuple[str, str], ...]
) -> grpc.RpcError:
    with pytest.raises(grpc.RpcError) as exc:
        channel.unary_unary(method)(b"", metadata=metadata)
    return exc.value


def test_health_check_trece_fara_metadata(channel: grpc.Channel) -> None:
    stub = health_pb2_grpc.HealthStub(channel)
    response = stub.Check(health_pb2.HealthCheckRequest(service="course.v1.CourseService"))
    assert response.status == health_pb2.HealthCheckResponse.SERVING


def test_fara_metadata_da_unauthenticated(channel: grpc.Channel) -> None:
    error = _call(channel, GET_COURSE_METHOD, ())
    assert error.code() == grpc.StatusCode.UNAUTHENTICATED


def test_rol_non_admin_pe_create_course_da_permission_denied(channel: grpc.Channel) -> None:
    error = _call(
        channel,
        CREATE_COURSE_METHOD,
        (("x-user-id", "u1"), ("x-user-role", "professor")),
    )
    assert error.code() == grpc.StatusCode.PERMISSION_DENIED


def test_rol_non_admin_pe_create_group_da_permission_denied(channel: grpc.Channel) -> None:
    error = _call(
        channel,
        CREATE_GROUP_METHOD,
        (("x-user-id", "u1"), ("x-user-role", "student")),
    )
    assert error.code() == grpc.StatusCode.PERMISSION_DENIED
