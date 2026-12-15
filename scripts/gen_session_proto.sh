#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "$ROOT/proto"
buf generate --template buf.session.gen.yaml

echo "Stub-uri generate pentru session in $ROOT/services/session/api"
