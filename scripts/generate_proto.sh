#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROTO_DIR="$ROOT_DIR/proto"
GO_OUT="$ROOT_DIR/proto/go"
WEB_OUT="$ROOT_DIR/clients/web/src/proto"

mkdir -p "$GO_OUT" "$WEB_OUT"

protoc --go_out="$GO_OUT" --go_opt=module=retroterm/proto "$PROTO_DIR"/*.proto

pushd "$ROOT_DIR/clients/web" >/dev/null
npm install --silent
popd >/dev/null

npx --yes pbjs "$PROTO_DIR/envelope.proto" --es6 "$WEB_OUT/envelope.js"
npx --yes pbjs "$PROTO_DIR/control.proto" --es6 "$WEB_OUT/control.js"
npx --yes pbjs "$PROTO_DIR/envelope.proto" --ts "$WEB_OUT/envelope.d.ts"
npx --yes pbjs "$PROTO_DIR/control.proto" --ts "$WEB_OUT/control.d.ts"
