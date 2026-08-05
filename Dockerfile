FROM golang:1.24-alpine

RUN apk add --no-cache ffmpeg ca-certificates git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

CMD ["go", "run", "cmd/gateway/main.go"]
