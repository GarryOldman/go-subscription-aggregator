FROM golang:1.22-bullseye AS builder
WORKDIR /app

# Модули
COPY go.mod .
RUN go mod download

# Остальной код
COPY . .

# Установим swag и сгенерируем доки
RUN go install github.com/swaggo/swag/cmd/swag@latest \
 && /go/bin/swag init -g cmd/server/main.go -d . -o docs

# Соберём бинарь
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /bin/app /app/app
COPY --from=builder /app /app
ENV APP_HOST=0.0.0.0 APP_PORT=8080
EXPOSE 8080
CMD ["/app/app"]