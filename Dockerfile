# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS build
WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/dfc-ui .

FROM cgr.dev/chainguard/static:latest
WORKDIR /
COPY --from=build /out/dfc-ui /dfc-ui

ENV PORT=8080 \
    LISTEN_ADDR=:8080 \
    DFC_ORG=ORG \
    HOME=/tmp/dfc-ui/home \
    XDG_CONFIG_HOME=/tmp/dfc-ui/config \
    XDG_CACHE_HOME=/tmp/dfc-ui/cache

EXPOSE 8080
USER 65532
ENTRYPOINT ["/dfc-ui"]
