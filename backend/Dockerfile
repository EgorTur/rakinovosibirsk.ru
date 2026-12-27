# syntax=docker/dockerfile:1

# --- build stage ---------------------------------------------------------
FROM golang:1.22-alpine AS build
WORKDIR /src

# keep the module cache layer valid while go.mod/go.sum do not change
COPY go.mod go.sum ./
RUN go mod download

# full sources: only what the build needs
COPY . .
RUN CGO_ENABLED=0 GOTOOLCHAIN=local GOOS=linux go build \
      -trimpath -ldflags="-s -w" \
      -o /out/server ./cmd/web

# --- runtime stage -------------------------------------------------------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
 && addgroup -S app \
 && adduser -S -G app -u 10001 app

COPY --from=build /out/server /server

USER app
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:8080/healthz" || exit 1

ENTRYPOINT ["/server"]
