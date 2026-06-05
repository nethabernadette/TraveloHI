#!/usr/bin/env bash
# Regenerate Go gRPC stubs and OpenAPI v2 (Swagger) docs from .proto files.
#
# - Each service gets its own copy of the pb packages under internal/pb so that
#   Docker builds remain self-contained (no cross-service module dependency).
# - One swagger.json per .proto is emitted into proto/gen/openapi/ for use with
#   Swagger UI or Postman import. These are documentation only — the wire
#   protocol is still gRPC/gRPC-Web through Envoy.
#
# Required plugins:
#   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
#   go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.20.0

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROTO_DIR="$ROOT/proto"
SERVICES_DIR="$ROOT/services"
OPENAPI_OUT="$ROOT/proto/gen/openapi"

# protos that every service needs to import (transitively common.proto + any
# protos for services it calls).
declare -A SERVICE_PROTOS
SERVICE_PROTOS[auth]="common.proto auth.proto email.proto user.proto wallet.proto"
SERVICE_PROTOS[email]="common.proto email.proto"
# user-service needs auth.proto stubs to call auth-service.ValidateToken from its AuthInterceptor.
SERVICE_PROTOS[user]="common.proto user.proto auth.proto"
SERVICE_PROTOS[wallet]="common.proto wallet.proto auth.proto"
SERVICE_PROTOS[flight]="common.proto flight.proto auth.proto"
# hotel-service calls user-service (GetPublicProfiles) to enrich reviews with
# the reviewer's real name + avatar, and booking-service (GetOrder) to verify a
# review is tied to the caller's paid + completed hotel booking.
SERVICE_PROTOS[hotel]="common.proto hotel.proto auth.proto user.proto booking.proto"
SERVICE_PROTOS[search]="common.proto search.proto auth.proto flight.proto hotel.proto"
SERVICE_PROTOS[booking]="common.proto booking.proto auth.proto wallet.proto flight.proto hotel.proto email.proto"
SERVICE_PROTOS[admin]="common.proto admin.proto auth.proto email.proto user.proto booking.proto flight.proto hotel.proto"
SERVICE_PROTOS[chat]="common.proto chat.proto auth.proto user.proto"
SERVICE_PROTOS[game]="common.proto game.proto auth.proto wallet.proto"

# Map a proto file name to its target Go import path inside a given service.
go_pkg_path () {
  local svc="$1"
  local proto="$2"
  case "$proto" in
    common.proto) echo "github.com/travelohi/services/$svc/internal/pb/common" ;;
    auth.proto)   echo "github.com/travelohi/services/$svc/internal/pb/auth" ;;
    email.proto)  echo "github.com/travelohi/services/$svc/internal/pb/email" ;;
    user.proto)   echo "github.com/travelohi/services/$svc/internal/pb/user" ;;
    wallet.proto) echo "github.com/travelohi/services/$svc/internal/pb/wallet" ;;
    flight.proto) echo "github.com/travelohi/services/$svc/internal/pb/flight" ;;
    hotel.proto)  echo "github.com/travelohi/services/$svc/internal/pb/hotel" ;;
    search.proto) echo "github.com/travelohi/services/$svc/internal/pb/search" ;;
    booking.proto) echo "github.com/travelohi/services/$svc/internal/pb/booking" ;;
    admin.proto)  echo "github.com/travelohi/services/$svc/internal/pb/admin" ;;
    chat.proto)   echo "github.com/travelohi/services/$svc/internal/pb/chat" ;;
    game.proto)   echo "github.com/travelohi/services/$svc/internal/pb/game" ;;
    *) echo "github.com/travelohi/services/$svc/internal/pb/$(basename "$proto" .proto)" ;;
  esac
}

echo "==> generating Go gRPC stubs"
for svc in "${!SERVICE_PROTOS[@]}"; do
  echo "    $svc-service"
  out="$SERVICES_DIR/$svc/internal/pb"
  mkdir -p "$out/common" "$out/auth" "$out/email" "$out/user" "$out/wallet" "$out/flight" "$out/hotel" "$out/search" "$out/booking" "$out/admin" "$out/chat" "$out/game"

  # Build M-flags so cross-proto imports resolve to this service's local copies.
  mflags=()
  for proto in common.proto auth.proto email.proto user.proto wallet.proto flight.proto hotel.proto search.proto booking.proto admin.proto chat.proto game.proto; do
    mflags+=("--go_opt=M$proto=$(go_pkg_path "$svc" "$proto")")
    mflags+=("--go-grpc_opt=M$proto=$(go_pkg_path "$svc" "$proto")")
  done

  for proto in ${SERVICE_PROTOS[$svc]}; do
    case "$proto" in
      common.proto) subdir="common" ;;
      auth.proto)   subdir="auth" ;;
      email.proto)  subdir="email" ;;
      user.proto)   subdir="user" ;;
      wallet.proto) subdir="wallet" ;;
      flight.proto) subdir="flight" ;;
      hotel.proto)  subdir="hotel" ;;
      search.proto) subdir="search" ;;
      booking.proto) subdir="booking" ;;
      admin.proto)  subdir="admin" ;;
      chat.proto)   subdir="chat" ;;
      game.proto)   subdir="game" ;;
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

echo "==> generating OpenAPI v2 (Swagger) docs"
mkdir -p "$OPENAPI_OUT"
# One swagger.json per service-defining proto. common.proto has no service, skip it.
for proto in auth.proto email.proto user.proto wallet.proto flight.proto hotel.proto search.proto booking.proto admin.proto chat.proto game.proto; do
  echo "    $proto"
  protoc \
    -I "$PROTO_DIR" \
    --openapiv2_out="$OPENAPI_OUT" \
    --openapiv2_opt=logtostderr=true \
    --openapiv2_opt=json_names_for_fields=true \
    --openapiv2_opt=disable_default_errors=true \
    --openapiv2_opt=generate_unbound_methods=true \
    "$proto"
done

echo "done."
echo "  Go stubs:  services/<svc>/internal/pb/"
echo "  Swagger:   proto/gen/openapi/*.swagger.json"
