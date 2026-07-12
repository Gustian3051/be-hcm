FROM golang:1.25.9-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/hcmosi ./main.go

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=builder /out/hcmosi /app/hcmosi
COPY --from=builder /src/config /app/config
COPY --from=builder /src/internal/template /app/internal/template

EXPOSE 9090
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/app/hcmosi", "healthcheck"]

ENTRYPOINT ["/app/hcmosi"]
