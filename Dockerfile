# syntax=docker/dockerfile:1
# iam-server: the API, a static binary. Context: the repository root.
#   docker build -t iam-server .

FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY i18n ./i18n
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/iam ./cmd/iam

FROM alpine:3.22
ARG VERSION=dev
LABEL org.opencontainers.image.title="iam-server" \
	org.opencontainers.image.version="${VERSION}" \
	org.opencontainers.image.source="https://github.com/a1i6ek/iam"
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 iam
WORKDIR /app
COPY --from=build /out/iam ./iam
USER 10001:10001
ENV GIN_MODE=release IAM_AUTH_ADDR=:8080 IAM_MY_ADDR=:8081 IAM_ADMIN_ADDR=:8082
# The auth, my and admin APIs: never published, each reached by its app alone.
EXPOSE 8080 8081 8082 9464
ENTRYPOINT ["/app/iam"]
