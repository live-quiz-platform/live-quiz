import os
from dataclasses import dataclass

DEFAULT_GRPC_PORT = 50053
DEFAULT_DATABASE_URL = (
    "postgresql://course_app:change_me_course@localhost:5432/course_db?sslmode=disable"
)
DEFAULT_IDENTITY_GRPC_URL = "localhost:50051"
DEFAULT_IDENTITY_TLS_SERVER_NAME = "identity"


@dataclass(frozen=True)
class Config:
    grpc_port: int
    database_url: str
    identity_grpc_url: str
    identity_tls_ca_file: str | None
    identity_tls_server_name: str


def build_database_url() -> str:
    explicit_url = os.environ.get("COURSE_DATABASE_URL", "").strip()
    if explicit_url:
        return explicit_url

    host = os.environ.get("POSTGRES_HOST", "").strip()
    if host:
        port = os.environ.get("POSTGRES_DB_PORT", "5432").strip()
        user = os.environ.get("POSTGRES_USER_COURSE", "course_app").strip()
        password = os.environ.get("COURSE_DB_PASSWORD", "change_me_course")
        dbname = os.environ.get("POSTGRES_COURSE_DB", "course_db").strip()
        sslmode = os.environ.get("POSTGRES_SSL_MODE", "disable").strip()
        return f"postgresql://{user}:{password}@{host}:{port}/{dbname}?sslmode={sslmode}"

    return DEFAULT_DATABASE_URL


def load_config() -> Config:
    tls_ca = os.environ.get("IDENTITY_TLS_CA_FILE", "").strip() or None
    port_raw = os.environ.get("COURSE_GRPC_PORT", os.environ.get("GRPC_PORT", DEFAULT_GRPC_PORT))
    return Config(
        grpc_port=int(port_raw),
        database_url=build_database_url(),
        identity_grpc_url=os.environ.get("IDENTITY_GRPC_URL", DEFAULT_IDENTITY_GRPC_URL).strip(),
        identity_tls_ca_file=tls_ca,
        identity_tls_server_name=os.environ.get(
            "IDENTITY_TLS_SERVER_NAME", DEFAULT_IDENTITY_TLS_SERVER_NAME
        ).strip(),
    )
