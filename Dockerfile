FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY cmd/ cmd/
RUN go build -o repairbot-server ./cmd/server

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/repairbot-server .
EXPOSE 9000 9001 2222
CMD ["./repairbot-server"]
