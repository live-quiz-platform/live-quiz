from pathlib import Path

import grpc

from course_service.courses.application.ports import IdentityUser
from course_service.generated.identity.v1 import identity_pb2, identity_pb2_grpc
from course_service.shared.errors import unavailable


class GrpcIdentityClient:
    def __init__(
        self,
        target: str,
        tls_ca_file: str | None = None,
        tls_server_name: str = "identity",
        timeout_seconds: float = 5.0,
    ) -> None:
        self._timeout = timeout_seconds
        if tls_ca_file:
            root_certs = Path(tls_ca_file).read_bytes()
            credentials = grpc.ssl_channel_credentials(root_certificates=root_certs)
            options = [
                ("grpc.ssl_target_name_override", tls_server_name),
                ("grpc.default_authority", tls_server_name),
            ]
            self._channel = grpc.secure_channel(target, credentials, options=options)
        else:
            self._channel = grpc.insecure_channel(target)

        self._stub = identity_pb2_grpc.IdentityServiceStub(self._channel)

    def get_user(self, user_id: str) -> IdentityUser | None:
        try:
            response = self._stub.GetUser(
                identity_pb2.GetUserRequest(user_id=user_id),
                timeout=self._timeout,
            )
        except grpc.RpcError as exc:
            code = exc.code()
            if code in (grpc.StatusCode.NOT_FOUND, grpc.StatusCode.INVALID_ARGUMENT):
                return None
            raise unavailable("serviciul identity este indisponibil") from exc

        return IdentityUser(
            user_id=response.user_id,
            email=response.email,
            display_name=response.display_name,
            role=response.role,
            is_active=response.is_active,
        )

    def close(self) -> None:
        self._channel.close()
