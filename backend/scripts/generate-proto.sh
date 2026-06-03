#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROTO_DIR="$ROOT/proto"
SERVICES_DIR="$ROOT/services"
OPENAPI_OUT="$ROOT/proto/gen/openapi"

# bikin associative array
declare -A SERVICE_PROTOS
SERVICE_PROTOS[auth]="common.proto auth.proto email.proto user.proto wallet.proto"
SERVICE_PROTOS[email]="common.proto email.proto"
SERVICE_PROTOS[user]="common.proto user.proto auth.proto"
SERVICE_PROTOS[wallet]="common.proto wallet.proto auth.proto"
SERVICE_PROTOS[flight]="common.proto flight.proto auth.proto"
SERVICE_PROTOS[hotel]="common.proto hotel.proto auth.proto"
SERVICE_PROTOS[search]="common.proto search.proto auth.proto flight.proto hotel.proto"
SERVICE_PROTOS[booking]="common.proto booking.proto auth.proto wallet.proto flight.proto hotel.proto email.proto"
SERVICE_PROTOS[admin]="common.proto admin.proto auth.proto email.proto user.proto booking.proto flight.proto hotel.proto"
SERVICE_PROTOS[chat]="common.proto chat.proto auth.proto user.proto"
SERVICE_PROTOS[game]="common.proto game.proto auth.proto wallet.proto"

go_pkg_path () {
  local svc="$1"
  local proto="$2"
  case "$proto" in
    common.proto)   echo "github.com/travelohi/backend/services/$svc/internal/pb/common" ;;
    auth.proto)     echo "github.com/travelohi/backend/services/$svc/internal/pb/auth" ;;
    email.proto)    echo "github.com/travelohi/backend/services/$svc/internal/pb/email" ;;
    user.proto)    echo "github.com/travelohi/backend/services/$svc/internal/pb/user" ;;
    wallet.proto) echo "github.com/travelohi/backend/services/$svc/internal/pb/wallet" ;;
    flight.proto) echo "github.com/travelohi/backend/services/$svc/internal/pb/flight" ;;
    hotel.proto)  echo "github.com/travelohi/backend/services/$svc/internal/pb/hotel" ;;
    search.proto) echo "github.com/travelohi/backend/services/$svc/internal/pb/search" ;;
    booking.proto) echo "github.com/travelohi/backend/services/$svc/internal/pb/booking" ;;
    admin.proto)  echo "github.com/travelohi/backend/services/$svc/internal/pb/admin" ;;
    chat.proto)   echo "github.com/travelohi/backend/services/$svc/internal/pb/chat" ;;
    game.proto)   echo "github.com/travelohi/backend/services/$svc/internal/pb/game" ;;
    *)              echo "github.com/travelohi/backend/services/$svc/internal/pb/$(basename "$proto" .proto)" ;;
  esac
}

echo "==> generating Go gRPC stubs"
for svc in "${!SERVICE_PROTOS[@]}"; do
  echo "    $svc-service"
  out="$SERVICES_DIR/$svc/internal/pb"
  mkdir -p "$out/common" "$out/auth" "$out/email" "$out/user" "$out/wallet" "$out/flight" "$out/hotel" "$out/search" "$out/booking" "$out/admin" "$out/chat" "$out/game"

  mflags=()
  for proto in common.proto auth.proto email.proto user.proto wallet.proto flight.proto hotel.proto search.proto booking.proto admin.proto chat.proto game.proto; do
    mflags+=("--go_opt=M$proto=$(go_pkg_path "$svc" "$proto")")
    mflags+=("--go-grpc_opt=M$proto=$(go_pkg_path "$svc" "$proto")")
  done

  for proto in ${SERVICE_PROTOS[$svc]}; do
    case "$proto" in
        common.proto)  subdir="common" ;;
        auth.proto)    subdir="auth" ;;
        email.proto)   subdir="email" ;;
        user.proto)    subdir="user" ;;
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

echo "==> generating OpenAPI v2 docs"
mkdir -p "$OPENAPI_OUT"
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
# echo "  Go stubs:  services/<$svc>/internal/pb/"