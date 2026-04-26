FROM golang:1.25.0 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /RealtimeChat ./cmd/server
FROM alpine:latest
WORKDIR /
COPY --from=builder /RealtimeChat /RealtimeChat
EXPOSE 3030
CMD ["/RealtimeChat"]