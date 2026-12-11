import grpc

from course_service.courses.application.course_service import CourseService
from course_service.courses.application.group_service import GroupService
from course_service.courses.domain.course import Course
from course_service.courses.domain.group import Group
from course_service.generated.course.v1 import course_pb2 as pb
from course_service.generated.course.v1 import course_pb2_grpc as pb_grpc
from course_service.shared.auth import PROFESSOR_ROLE, identity_from
from course_service.shared.errors import permission_denied
from course_service.shared.grpc_errors import translate_errors


def course_to_pb(course: Course) -> pb.Course:
    return pb.Course(
        id=course.id,
        name=course.name,
        enrollment_code=course.enrollment_code,
        professor_id=course.professor_id,
        created_at=course.created_at.isoformat(),
        updated_at=course.updated_at.isoformat(),
    )


def group_to_pb(group: Group) -> pb.Group:
    return pb.Group(
        id=group.id,
        course_id=group.course_id,
        name=group.name,
        created_at=group.created_at.isoformat(),
        updated_at=group.updated_at.isoformat(),
    )


class CourseServicer(pb_grpc.CourseServiceServicer):
    def __init__(self, course_service: CourseService, group_service: GroupService) -> None:
        self._courses = course_service
        self._groups = group_service

    @translate_errors
    def CreateCourse(self, request, context: grpc.ServicerContext):
        course = self._courses.create(
            name=request.name,
            professor_id=request.professor_id,
        )
        return pb.CreateCourseResponse(course=course_to_pb(course))

    @translate_errors
    def GetCourse(self, request, context: grpc.ServicerContext):
        course = self._courses.get(course_id=request.id)
        return pb.GetCourseResponse(course=course_to_pb(course))

    @translate_errors
    def ListCourses(self, request, context: grpc.ServicerContext):
        caller = identity_from(context)
        requested_professor_id = request.professor_id.strip()

        if caller.role == PROFESSOR_ROLE:
            if requested_professor_id and requested_professor_id != caller.user_id:
                raise permission_denied("profesorul poate lista doar propriile cursuri")
            professor_filter: str | None = caller.user_id
        else:
            professor_filter = requested_professor_id or None

        courses, total = self._courses.list(
            page=request.page,
            page_size=request.page_size,
            professor_id=professor_filter,
        )
        return pb.ListCoursesResponse(
            courses=[course_to_pb(c) for c in courses],
            total=total,
        )

    @translate_errors
    def CreateGroup(self, request, context: grpc.ServicerContext):
        group = self._groups.create(
            course_id=request.course_id,
            name=request.name,
        )
        return pb.CreateGroupResponse(group=group_to_pb(group))

    @translate_errors
    def GetGroup(self, request, context: grpc.ServicerContext):
        group = self._groups.get(group_id=request.id)
        return pb.GetGroupResponse(group=group_to_pb(group))

    @translate_errors
    def ListCourseGroups(self, request, context: grpc.ServicerContext):
        groups, total = self._groups.list_by_course(
            course_id=request.course_id,
            page=request.page,
            page_size=request.page_size,
        )
        return pb.ListCourseGroupsResponse(
            groups=[group_to_pb(g) for g in groups],
            total=total,
        )
