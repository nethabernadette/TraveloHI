#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROTO_DIR="$ROOT/proto"
SERVICES_DIR="$ROOT/services"
OPENAPI_OUT="$ROOT/proto/gen/openapi"

# bikin associative array
declare -A SERVICE_PROTOS
SERVICE_PROTOS[auth]="common.proto auth.proto email.proto user.proto wallet.proto"

go_pkg_path () {
  local svc="$1"
  local proto="$2"
  case "$proto" in
    common.proto) echo "github.com/travelohi/services/$svc/internal/pb/common" ;;
    auth.proto)   echo "github.com/travelohi/services/$svc/internal/pb/auth" ;;
    *) echo "github.com/travelohi/services/$svc/internal/pb/$(basename "$proto" .proto)" ;;
  esac
}