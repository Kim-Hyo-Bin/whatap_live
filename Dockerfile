# Build Stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY whatap_go/main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -o cpu-monitor main.go

# Run Stage
FROM alpine:3.18
WORKDIR /root/
COPY --from=builder /app/cpu-monitor .
CMD ["./cpu-monitor"]