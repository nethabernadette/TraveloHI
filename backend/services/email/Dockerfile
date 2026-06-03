# syntax=docker/dockerfile:1

FROM golang:1.26.2-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/service ./cmd

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/service /service
COPY --from=builder /src/templates /templates
ENV EMAIL_TEMPLATES_DIR=/templates
EXPOSE 9010
ENTRYPOINT ["/service"]
