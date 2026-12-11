# syntax=docker/dockerfile:1

FROM python:3.15-slim AS builder

ENV PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PYTHONDONTWRITEBYTECODE=1

WORKDIR /build

COPY services/course/pyproject.toml ./pyproject.toml
RUN python -m venv /opt/venv \
    && /opt/venv/bin/pip install --no-cache-dir \
        "grpcio>=1.66" "grpcio-tools>=1.66" "grpcio-health-checking>=1.66" \
        "protobuf>=5.27" "psycopg[binary]>=3.2" "psycopg-pool>=3.2"

COPY proto ./proto
COPY services/course/src ./src

RUN mkdir -p src/course_service/generated \
    && touch src/course_service/generated/__init__.py \
    && /opt/venv/bin/python -m grpc_tools.protoc \
        -I proto \
        --python_out=src/course_service/generated \
        --pyi_out=src/course_service/generated \
        --grpc_python_out=src/course_service/generated \
        proto/course/v1/course.proto \
        proto/identity/v1/identity.proto \
    && find src/course_service/generated -type d -exec touch {}/__init__.py \;

RUN python - <<'PY'
import pathlib
import re

for path in pathlib.Path("src/course_service/generated").rglob("*.py"):
    text = path.read_text()
    text = re.sub(
        r"^from (course|identity)\.v1 import",
        r"from course_service.generated.\1.v1 import",
        text,
        flags=re.MULTILINE,
    )
    path.write_text(text)
PY


FROM python:3.15-slim AS runtime

ENV PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    PATH="/opt/venv/bin:$PATH" \
    PYTHONPATH=/app/src

RUN useradd --system --uid 10001 --no-create-home app

WORKDIR /app

COPY --from=builder /opt/venv /opt/venv
COPY --from=builder /build/src ./src
COPY scripts/check_health.py ./scripts/check_health.py

USER app

EXPOSE 50053

HEALTHCHECK --interval=10s --timeout=5s --start-period=10s --retries=5 \
    CMD ["python", "scripts/check_health.py", "localhost:50053"]

CMD ["python", "-m", "course_service.main"]
