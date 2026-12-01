FROM golang:1.27.3-alpine AS builder

ARG GOOSE_VERSION=3.30.2
RUN CGO_ENABLED=0 go install github.com/pressly/goose/v3/cmd/goose@v${GOOSE_VERSION}

FROM alpine:latest

RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app
COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY --chown=app:app migrations/ ./migrations/

USER app
ENTRYPOINT ["goose"]
