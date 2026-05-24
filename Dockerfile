FROM golang:1.26.2-alpine AS build

ARG BUILD_VERSION=dev

RUN apk add --no-cache \
  build-base \
  sqlite-dev \
  sqlite-static

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 CC=gcc \
  go build \
    -tags "sqlite_omit_load_extension" \
    -trimpath \
    -ldflags="-s -w -linkmode external -extldflags '-static' -X main.Version=${BUILD_VERSION}" \
    -o /go-sdk-demo \
    ./cmd/go-sdk-demo

FROM scratch

COPY --from=build /go-sdk-demo /go-sdk-demo
COPY config /config

EXPOSE 8080

ENTRYPOINT ["/go-sdk-demo"]