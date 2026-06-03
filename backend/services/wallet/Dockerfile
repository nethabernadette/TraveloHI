FROM golang:1.26.2-alpine AS builder

WORKDIR /src

COPY go.mod ./
COPY go.sum* ./
RUN go mod download || true

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/service ./cmd

FROM alpine:3.19

RUN apk add --no-cache ca-certificates && adduser -D -u 10001 appuser

COPY --from=builder /out/service /service

USER appuser

EXPOSE 9006

ENTRYPOINT ["/service"]
