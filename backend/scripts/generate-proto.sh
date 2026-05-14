#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROTO_DIR="$ROOT/proto"
SERVICES_DIR="$ROOT/services"

# bikin associative array
declare -A SERVICE_PROTOS
SERVICE_PROTOS[auth]="common.proto auth.proto email.proto user.proto"
SERVICE_PROTOS[email]="common.proto email.proto"
SERVICE_PROTOS[user]="common.proto user.proto auth.proto"

go_pkg_path () {
  local svc="$1"
  local proto="$2"
  case "$proto" in
    common.proto)   echo "github.com/travelohi/backend/services/$svc/internal/pb/common" ;;
    auth.proto)     echo "github.com/travelohi/backend/services/$svc/internal/pb/auth" ;;
    email.proto)    echo "github.com/travelohi/backend/services/$svc/internal/pb/email" ;;
    user.proto)    echo "github.com/travelohi/backend/services/$svc/internal/pb/user" ;;
    *)              echo "github.com/travelohi/backend/services/$svc/internal/pb/$(basename "$proto" .proto)" ;;
  esac
}

echo "==> generating Go gRPC stubs"
for svc in "${!SERVICE_PROTOS[@]}"; do
  echo "    $svc-service"
  out="$SERVICES_DIR/$svc/internal/pb"
  mkdir -p "$out/common" "$out/auth" "$out/email" "$out/user"

  mflags=()
  for proto in common.proto auth.proto email.proto user.proto; do
    mflags+=("--go_opt=M$proto=$(go_pkg_path "$svc" "$proto")")
    mflags+=("--go-grpc_opt=M$proto=$(go_pkg_path "$svc" "$proto")")
  done

  for proto in ${SERVICE_PROTOS[$svc]}; do
    case "$proto" in
        common.proto)  subdir="common" ;;
        auth.proto)    subdir="auth" ;;
        email.proto)   subdir="email" ;;
        user.proto)    subdir="user" ;;
    esac

    protoc \
     -I "$PROTO_DIR" \
     --go_out="$out/$subdir" \
     --go_opt=paths=source_relative \
     --go-grpc_out="$out/$subdir" \
     --go-grpc_opt=paths=source_relative \
      "${mflags[@]}" \
      "$proto"
  done
done

echo "done."
# echo "  Go stubs:  services/<$svc>/internal/pb/"