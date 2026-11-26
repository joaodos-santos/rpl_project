FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/rpl-server ./cmd/server

FROM alpine:3.20
WORKDIR /opt/app

RUN apk add --no-cache ca-certificates tzdata \
    && mkdir -p /opt/app/config/cindactas /opt/app/default-config /opt/app/detalhados /tmp/rpl-jobs

COPY --from=builder /app/rpl-server /opt/app/rpl-server
COPY config/cindactas /opt/app/default-config

ENV PORT=8080
ENV APP_ENV=production
ENV CONFIG_DIR=/opt/app/config/cindactas
ENV DEFAULT_CONFIG_DIR=/opt/app/default-config
ENV TEMP_JOBS_DIR=/tmp/rpl-jobs
ENV DETALHADOS_DIR=/opt/app/detalhados

EXPOSE 8080
ENTRYPOINT ["/opt/app/rpl-server"]
