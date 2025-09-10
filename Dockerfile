# Start from the official Go image for building
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o api

FROM alpine:latest
COPY --from=builder /app/api /api
COPY --from=builder /app/loc.BIN /loc.BIN

EXPOSE 8080
CMD ["/api"]
