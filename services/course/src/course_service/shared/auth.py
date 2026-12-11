from collections.abc import Callable
from dataclasses import dataclass
from typing import Any

import grpc

USER_ID_KEY = "x-user-id"
USER_ROLE_KEY = "x-user-role"
LEGACY_USER_ID_KEY = "user_id"
LEGACY_USER_ROLE_KEY = "role"

ADMIN_ROLE = "administrator"
PROFESSOR_ROLE = "professor"
STUDENT_ROLE = "student"

HEALTH_PREFIX = "/grpc.health.v1."
WRITE_METHODS = frozenset(
    {
        "/course.v1.CourseService/CreateCourse",
        "/course.v1.CourseService/CreateGroup",
    }
)


@dataclass(frozen=True)
class Identity:
    user_id: str
    role: str


def normalize_role(raw_role: str) -> str:
    role = raw_role.strip().lower()
    if role == "teacher":
        return PROFESSOR_ROLE
    if role == "admin":
        return ADMIN_ROLE
    return role


def _metadata_dict(metadata: Any) -> dict[str, str]:
    return {item.key.lower(): item.value for item in (metadata or [])}


def identity_from(context: grpc.ServicerContext) -> Identity:
    md = _metadata_dict(context.invocation_metadata())
    user_id = (md.get(USER_ID_KEY) or md.get(LEGACY_USER_ID_KEY) or "").strip()
    role = normalize_role(md.get(USER_ROLE_KEY) or md.get(LEGACY_USER_ROLE_KEY) or "")
    return Identity(user_id=user_id, role=role)


def _abort_handler(code: grpc.StatusCode, message: str) -> grpc.RpcMethodHandler:
    def behavior(request: Any, context: grpc.ServicerContext) -> None:
        context.abort(code, message)

    return grpc.unary_unary_rpc_method_handler(behavior)


class AuthInterceptor(grpc.ServerInterceptor):
    def intercept_service(
        self,
        continuation: Callable[[grpc.HandlerCallDetails], grpc.RpcMethodHandler | None],
        handler_call_details: grpc.HandlerCallDetails,
    ) -> grpc.RpcMethodHandler | None:
        if handler_call_details.method.startswith(HEALTH_PREFIX):
            return continuation(handler_call_details)

        md = _metadata_dict(handler_call_details.invocation_metadata)
        user_id = (md.get(USER_ID_KEY) or md.get(LEGACY_USER_ID_KEY) or "").strip()
        role = normalize_role(md.get(USER_ROLE_KEY) or md.get(LEGACY_USER_ROLE_KEY) or "")

        if not user_id or not role:
            return _abort_handler(
                grpc.StatusCode.UNAUTHENTICATED,
                "lipsesc x-user-id sau x-user-role",
            )

        if handler_call_details.method in WRITE_METHODS and role != ADMIN_ROLE:
            return _abort_handler(
                grpc.StatusCode.PERMISSION_DENIED,
                "acces permis doar administratorilor",
            )

        return continuation(handler_call_details)
