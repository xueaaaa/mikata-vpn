FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/backend ./cmd/backend

FROM gcr.io/distroless/static-debian12

COPY --from=builder /app/backend /backend

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/backend"]
