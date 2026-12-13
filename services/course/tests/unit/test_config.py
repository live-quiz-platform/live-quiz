from course_service.config import build_database_url


def test_build_database_url_uses_compose_database_environment(monkeypatch) -> None:
    monkeypatch.setenv("POSTGRES_HOST", "postgres")
    monkeypatch.setenv("POSTGRES_DB_PORT", "5432")
    monkeypatch.setenv("POSTGRES_USER_COURSE", "course_app")
    monkeypatch.setenv("COURSE_DB_PASSWORD", "course_password")
    monkeypatch.setenv("POSTGRES_COURSE_DB", "course_db")
    monkeypatch.setenv("POSTGRES_SSL_MODE", "disable")
    monkeypatch.delenv("COURSE_DATABASE_URL", raising=False)

    assert (
        build_database_url()
        == "postgresql://course_app:course_password@postgres:5432/course_db?sslmode=disable"
    )


def test_course_database_url_overrides_compose_database_environment(monkeypatch) -> None:
    monkeypatch.setenv("COURSE_DATABASE_URL", "postgresql://test:test@db:5432/course_test")
    monkeypatch.setenv("POSTGRES_HOST", "postgres")

    assert build_database_url() == "postgresql://test:test@db:5432/course_test"
