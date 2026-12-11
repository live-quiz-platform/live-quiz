#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="$ROOT/services/course/src/course_service/generated"
PYTHON="${PYTHON:-python3}"

mkdir -p "$OUT"
touch "$OUT/__init__.py"
find "$OUT" -mindepth 1 ! -name "__init__.py" -exec rm -rf {} +

"$PYTHON" -m grpc_tools.protoc \
  -I "$ROOT/proto" \
  --python_out="$OUT" \
  --pyi_out="$OUT" \
  --grpc_python_out="$OUT" \
  "$ROOT/proto/course/v1/course.proto" \
  "$ROOT/proto/identity/v1/identity.proto"

find "$OUT" -type d -exec sh -c 'touch "$1/__init__.py"' _ {} \;

# Rewrite generated imports to be package-relative to course_service.generated
find "$OUT" -name "*.py" -exec python3 -c '
import pathlib, re, sys
for p in sys.argv[1:]:
    path = pathlib.Path(p)
    text = path.read_text()
    text = re.sub(
        r"^from (course|identity)\.v1 import",
        r"from course_service.generated.\1.v1 import",
        text,
        flags=re.MULTILINE,
    )
    path.write_text(text)
' {} +

echo "Stub-uri generate in $OUT"
