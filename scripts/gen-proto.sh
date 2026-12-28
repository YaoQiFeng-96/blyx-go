#!/usr/bin/env bash
# 从 proto/src 下的 .proto 生成 Go 代码到 gen/pb
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROTOC="${PROTOC:-/home/yaoqifeng/tools/protoc/bin/protoc}"
PROTOC_GEN_GO="${PROTOC_GEN_GO:-/home/yaoqifeng/go/bin/protoc-gen-go}"
MODULE="github.com/YaoQiFeng-96/blyx-go"
OUT="$ROOT/gen/pb"

mkdir -p "$OUT"
rm -f "$OUT"/*.pb.go

cd "$ROOT/proto/src"
MFLAGS=()
for f in *.proto; do
  MFLAGS+=("--go_opt=M${f}=${MODULE}/gen/pb;pb")
done

"$PROTOC" -I . \
  --plugin=protoc-gen-go="$PROTOC_GEN_GO" \
  "${MFLAGS[@]}" \
  --go_out="$OUT" --go_opt=paths=source_relative \
  ./*.proto

echo "generated $(ls "$OUT"/*.pb.go | wc -l) files into $OUT"
