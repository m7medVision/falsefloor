FROM golang:1.27.5-alpine AS modules

COPY go.mod go.sum /modules/

WORKDIR /modules

RUN go mod download

FROM golang:1.27.5-alpine AS builder

COPY --from=modules /go/pkg /go/pkg
COPY . /src

WORKDIR /src

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/app ./cmd/app \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/migrate ./cmd/migrate \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/seed ./cmd/seed

FROM alpine:3.23

RUN addgroup -S app \
    && adduser -S -G app -u 10001 app \
    && apk add --no-cache ca-certificates wget \
    && mkdir -p /data \
    && chown app:app /data

COPY --from=builder /out/app /app
COPY --from=builder /out/migrate /migrate
COPY --from=builder /out/seed /seed
COPY --from=builder /src/internal/app/migrations /internal/app/migrations

WORKDIR /

USER app

EXPOSE 8080

CMD ["/app"]
