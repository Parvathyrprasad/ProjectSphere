# Stage 1: build
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

# Stage 2: runtime
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget
RUN adduser -D -u 10001 app

WORKDIR /app
COPY --from=builder /server /server
RUN chown app:app /server

USER app
EXPOSE 8080
ENTRYPOINT ["/server"]
