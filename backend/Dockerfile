# 1. Этап сборки (билдер)
FROM golang:1.23-alpine AS builder

# Устанавливаем инструменты компиляции C (они обязательны для работы SQLite)
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Копируем только файл с кодом
COPY main.go .

# МАГИЯ: Автоматически создаем менеджер зависимостей и скачиваем драйвер SQLite
RUN go mod init diary-backend && go get github.com/mattn/go-sqlite3

# Включаем поддержку CGO и компилируем код в один бинарник "main"
ENV CGO_ENABLED=1
RUN go build -o main .

# 2. Финальный мини-образ для запуска
FROM alpine:latest
# Добавляем библиотеку совместимости для корректного запуска скомпилированного Go-кода
RUN apk add --no-cache libc6-compat

WORKDIR /app

# Забираем готовый скомпилированный файл из первого этапа
COPY --from=builder /app/main .

EXPOSE 8080

# Запускаем приложение
CMD ["./main"]