# syntax=docker/dockerfile:1
FROM golang:1.21-alpine as builder
WORKDIR /app
COPY go.mod .
COPY go.sum .
RUN go mod download
COPY . .
RUN go build -o giftstore-mvp ./app/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/giftstore-mvp .
EXPOSE 8080
CMD ["./giftstore-mvp"]
