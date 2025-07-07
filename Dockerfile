# Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Копируем зависимости сначала для кэширования
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o /auth-service ./cmd/auth

# Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Копируем бинарник
COPY --from=builder /auth-service .

# Копируем конфиги
COPY config ./config

# # Копируем миграции если есть
# COPY migrations ./migrations

# Создаем непривилегированного пользователя
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
RUN chown -R appuser:appgroup /app
USER appuser

EXPOSE 50051 9090

CMD ["./auth-service", "--config_path=./config/config.yaml"]