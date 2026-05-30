FROM golang:alpine AS builder

WORKDIR /go/src/app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ./bin/app ./cmd/notificationprocessor

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /go/src/app/bin/app .
COPY --from=builder /go/src/app/migrations/sql ./migrations/sql
COPY .env ./
ENTRYPOINT ["./app"]
