FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum* ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/api \
    ./cmd/api

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/worker \
    ./cmd/worker


FROM gcr.io/distroless/static-debian12

WORKDIR /app

COPY --from=builder /app/api /app/api
COPY --from=builder /app/worker /app/worker

EXPOSE 8080

ENTRYPOINT ["/app/api"]
