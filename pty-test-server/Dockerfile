FROM golang:1.24

WORKDIR /app

COPY . .

RUN go install github.com/go-delve/delve/cmd/dlv@latest

RUN go build -gcflags "all=-N -l" -o ./app

EXPOSE 8080 40000

CMD ["dlv", "exec", "./app", "--headless", "--listen=:40000", "--api-version=2", "--accept-multiclient", "--log", "--", "0.0.0.0:8080"]
