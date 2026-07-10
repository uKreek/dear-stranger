FROM golang:1.23-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY main.go .

RUN go mod init diary-backend && go get github.com/mattn/go-sqlite3

ENV CGO_ENABLED=1
RUN go build -o main .

FROM alpine:latest
RUN apk add --no-cache libc6-compat

WORKDIR /app

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]