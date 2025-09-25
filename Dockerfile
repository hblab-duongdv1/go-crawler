FROM golang:1.24.7-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o ./out/app ./cmd/api/main.go

EXPOSE 8080

CMD ["./out/app"]
