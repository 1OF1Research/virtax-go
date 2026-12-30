#!/bin/sh
# Regenerate the Go stubs in gen/ from the vendored Virtax protocol files in
# proto/. The protocol files are the venue's v0.1.27 release files; see
# proto/PROVENANCE.md.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
PROTOC=${PROTOC:-protoc}
PLUGIN_GO=${PROTOC_GEN_GO:-protoc-gen-go}
PLUGIN_GRPC=${PROTOC_GEN_GO_GRPC:-protoc-gen-go-grpc}

rm -rf "$ROOT/gen"
mkdir -p "$ROOT/gen"

# Build one protoc invocation. Each .proto file gets an explicit Go import
# path because the venue's files deliberately carry no go_package option.
set -- -I "$ROOT/proto" --plugin=protoc-gen-go="$PLUGIN_GO" --plugin=protoc-gen-go-grpc="$PLUGIN_GRPC" --go_out="$ROOT/gen" --go_opt=paths=import --go-grpc_out="$ROOT/gen" --go-grpc_opt=paths=import

cd "$ROOT/proto"
# The guest-internal virtax.files service is not imported by the Control API.
# Its Read method and Read message have the same name in the same scope, which
# protoc rejects, so that one guest-only file is vendored for reference but is
# not part of the generated Control API surface.
FILES=$(find virtax -name '*.proto' ! -path 'virtax/files/files.proto' | sort)
for file in $FILES; do
  pkg=$(sed -n 's/^package[[:space:]][[:space:]]*\([^;]*\);/\1/p' "$file" | head -1)
  trimmed=${pkg#virtax}
  trimmed=${trimmed#.}
  if [ -z "$trimmed" ]; then
    name=virtaxpb
    path=virtax
  else
    name=$(printf '%s' "$trimmed" | tr -d '.')pb
    path=$(printf '%s' "$pkg" | tr '.' '/')
  fi
  set -- "$@" "--go_opt=M$file=github.com/1OF1Research/virtax-go/gen/$path;$name"
  set -- "$@" "--go-grpc_opt=M$file=github.com/1OF1Research/virtax-go/gen/$path;$name"
done
for file in $FILES; do
  set -- "$@" "$file"
done

"$PROTOC" "$@"

# With paths=import, protoc-gen-go writes under the full module path. Flatten
# gen/github.com/1OF1Research/virtax-go/gen/... into gen/... .
NESTED="$ROOT/gen/github.com/1OF1Research/virtax-go/gen"
if [ -d "$NESTED" ]; then
  cp -a "$NESTED/." "$ROOT/gen/"
  rm -rf "$ROOT/gen/github.com"
fi
