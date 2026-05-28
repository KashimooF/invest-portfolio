FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o main_app ./cmd/app/main.go
RUN CGO_ENABLED=0 go build -o migrate_tool ./cmd/migrate/migrate.go

FROM alpine:latest
RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /build/main_app .
COPY --from=builder /build/migrate_tool .
COPY --from=builder /build/migrations ./migrations
COPY --from=builder /build/web ./web

EXPOSE 8080

# Команда по умолчанию для app сервиса
CMD ["./main_app"]