FROM golang:1.25.9-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/hcmosi ./cmd

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=builder /out/hcmosi /app/hcmosi
# Read at runtime relative to the working directory.
COPY --from=builder /src/config/casbin_model.conf /app/config/casbin_model.conf
COPY --from=builder /src/internal/template /app/internal/template

EXPOSE 9090
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/app/hcmosi", "healthcheck"]

ENTRYPOINT ["/app/hcmosi"]
