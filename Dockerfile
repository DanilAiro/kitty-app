ARG SERVICE_NAME=kitty-app
ARG BUILD_DATE=$(date +%Y%m%d)

# ---------- build ----------
FROM golang:1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o server

# ---------- runtime ----------
FROM alpine:3.20

LABEL org.opencontainers.image.source="https://github.com/DanilAiro/kitty-app"
LABEL org.opencontainers.image.title="kitty-app"
LABEL app.service="kitty-app"

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/server .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

EXPOSE 3000

CMD ["./server"]
