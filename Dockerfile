FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/prozemlya-bot .

FROM alpine:3.20
WORKDIR /app
RUN adduser -D -H -u 10001 botuser

COPY --from=builder /out/prozemlya-bot /app/prozemlya-bot

USER botuser
ENTRYPOINT ["/app/prozemlya-bot"]
