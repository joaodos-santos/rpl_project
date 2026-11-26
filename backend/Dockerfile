FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/rpl-server ./cmd/server

FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/rpl-server /app/rpl-server
COPY config ./config

ENV PORT=8080
ENV CONFIG_DIR=/app/config/cindactas
ENV UPLOADS_DIR=/app/uploads

EXPOSE 8080
ENTRYPOINT ["/app/rpl-server"]
