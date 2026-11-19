# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .

# Development target with automatic rebuild/restart; runtime remains the default.
FROM source AS dev
RUN apk add --no-cache ca-certificates tzdata
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install github.com/air-verse/air@v1.63.0
ENV TZ=Asia/Jakarta HTTP_ADDR=0.0.0.0:8080
CMD ["air", "-c", ".air.toml"]

FROM source AS test
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go vet ./... && go test -count=1 ./...

FROM test AS build
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/app && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/db ./cmd/db

FROM alpine:3.22 AS runtime
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/app /out/db /usr/local/bin/
ENV TZ=Asia/Jakarta HTTP_ADDR=0.0.0.0:8080
USER app
EXPOSE 8080
CMD ["app"]
