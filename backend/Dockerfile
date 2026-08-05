FROM golang:alpine

RUN apk add --no-cache ca-certificates ffmpeg tzdata git

WORKDIR /app

ENV GOPROXY=https://proxy.golang.org,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8080 8443/udp 8081 8082 8083 8084

CMD ["go", "run", "cmd/gateway/main.go"]
