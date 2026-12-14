import grpc
import pytest

from course_service.generated.course.v1 import course_pb2
from tests.integration.test_courses_grpc import (
    ADMIN_META,
    PROF_1,
    STUDENT_1,
    course_stub,
)

STUDENT_META = (("x-user-id", STUDENT_1), ("x-user-role", "student"))


def test_student_se_inscrie_cu_cod_si_isi_vede_cursurile(course_stub) -> None:
    created = course_stub.CreateCourse(
        course_pb2.CreateCourseRequest(name="Sisteme Distribuite", professor_id=PROF_1),
        metadata=ADMIN_META,
    )
    course_stub.CreateGroup(
        course_pb2.CreateGroupRequest(course_id=created.course.id, name="Grupa 101"),
        metadata=ADMIN_META,
    )

    enrolled = course_stub.EnrollInCourse(
        course_pb2.EnrollInCourseRequest(enrollment_code=created.course.enrollment_code),
        metadata=STUDENT_META,
    )
    assert enrolled.enrollment.course_id == created.course.id
    assert enrolled.enrollment.student_id == STUDENT_1

    courses = course_stub.ListStudentCourses(
        course_pb2.ListStudentCoursesRequest(page=1, page_size=20),
        metadata=STUDENT_META,
    )
    groups = course_stub.ListStudentGroups(
        course_pb2.ListStudentGroupsRequest(page=1, page_size=20),
        metadata=STUDENT_META,
    )
    assert courses.total == 1
    assert courses.courses[0].id == created.course.id
    assert groups.total == 1
    assert groups.groups[0].name == "Grupa 101"


def test_cod_invalid_si_inscriere_duplicata(course_stub) -> None:
    created = course_stub.CreateCourse(
        course_pb2.CreateCourseRequest(name="Algoritmi", professor_id=PROF_1),
        metadata=ADMIN_META,
    )

    with pytest.raises(grpc.RpcError) as bad_code:
        course_stub.EnrollInCourse(
            course_pb2.EnrollInCourseRequest(enrollment_code="ZZZZZZZZ"),
            metadata=STUDENT_META,
        )
    assert bad_code.value.code() == grpc.StatusCode.NOT_FOUND
    assert "cod" in (bad_code.value.details() or "").lower()

    course_stub.EnrollInCourse(
        course_pb2.EnrollInCourseRequest(enrollment_code=created.course.enrollment_code),
        metadata=STUDENT_META,
    )
    with pytest.raises(grpc.RpcError) as duplicate:
        course_stub.EnrollInCourse(
            course_pb2.EnrollInCourseRequest(enrollment_code=created.course.enrollment_code),
            metadata=STUDENT_META,
        )
    assert duplicate.value.code() == grpc.StatusCode.ALREADY_EXISTS
    assert "inscris" in (duplicate.value.details() or "").lower()
