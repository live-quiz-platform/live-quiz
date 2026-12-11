import logging
import signal
from collections.abc import Callable
from concurrent.futures import ThreadPoolExecutor

import grpc
from grpc_health.v1 import health, health_pb2, health_pb2_grpc

from course_service.composition import register_services
from course_service.config import load_config
from course_service.courses.infrastructure.identity_client import GrpcIdentityClient
from course_service.infrastructure.postgres import create_pool
from course_service.shared.auth import AuthInterceptor

logger = logging.getLogger("course_service")


def build_server(
    port: int,
    max_workers: int = 10,
    register: Callable[[grpc.Server], None] | None = None,
) -> tuple[grpc.Server, int]:
    """Creeaza serverul gRPC. Intoarce (server, portul efectiv legat)."""
    server = grpc.server(
        ThreadPoolExecutor(max_workers=max_workers),
        interceptors=[AuthInterceptor()],
    )

    health_servicer = health.HealthServicer()
    health_pb2_grpc.add_HealthServicer_to_server(health_servicer, server)
    health_servicer.set("", health_pb2.HealthCheckResponse.SERVING)
    health_servicer.set("course.v1.CourseService", health_pb2.HealthCheckResponse.SERVING)

    if register is not None:
        register(server)

    bound_port = server.add_insecure_port(f"0.0.0.0:{port}")
    return server, bound_port


def serve() -> None:
    logging.basicConfig(level=logging.INFO)
    config = load_config()

    pool = create_pool(config.database_url)
    identity_client = GrpcIdentityClient(
        target=config.identity_grpc_url,
        tls_ca_file=config.identity_tls_ca_file,
        tls_server_name=config.identity_tls_server_name,
    )

    server, port = build_server(
        config.grpc_port,
        register=register_services(pool, identity_client),
    )
    server.start()
    logger.info("course service asculta pe portul %s", port)

    def _stop(*_: object) -> None:
        server.stop(grace=5)

    signal.signal(signal.SIGTERM, _stop)
    try:
        server.wait_for_termination()
    except KeyboardInterrupt:
        server.stop(grace=5).wait()
    finally:
        identity_client.close()
        pool.close()


if __name__ == "__main__":
    serve()
