FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /stress-test ./cmd/stress-test

FROM alpine:3.19

RUN adduser -D appuser

WORKDIR /home/appuser

COPY --from=builder /stress-test /usr/local/bin/stress-test

USER appuser

ENTRYPOINT ["stress-test"]

