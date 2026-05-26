FROM golang:1.22-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/top-req-service ./cmd/top-req-service

FROM alpine:3.20

RUN addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/top-req-service /app/top-req-service

USER app

EXPOSE 8080

ENTRYPOINT ["/app/top-req-service"]
