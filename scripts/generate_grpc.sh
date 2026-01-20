#!/usr/bin/env bash
set -euo pipefail

# Generate Go protobuf messages from proto files
protoc \
  --go_out=proto --go_opt=paths=source_relative \
  --experimental_allow_proto3_optional \
  -I=proto $(find proto -name '*.proto')