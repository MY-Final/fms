FROM golang:1.27-alpine AS build

WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/fms ./cmd/api

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 fms
WORKDIR /app
COPY --from=build /out/fms /app/fms
COPY migrations /app/migrations

ENV APP_ENV=prod TZ=Asia/Shanghai PORT=8080 MIGRATIONS_DIR=/app/migrations
EXPOSE 8080
USER 10001
ENTRYPOINT ["/app/fms"]
