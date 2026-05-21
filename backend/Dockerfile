FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /synchrodev ./cmd/server

FROM alpine:3.20
RUN apk --no-cache add ca-certificates tzdata && mkdir -p /data
WORKDIR /app
COPY --from=builder /synchrodev /app/synchrodev
EXPOSE 6060
ENV DATABASE_PATH=/data/synchrodev.db
VOLUME ["/data"]
ENTRYPOINT ["/app/synchrodev"]
