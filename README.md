# HCMOSI Backend

REST API Human Capital Management berbasis Go, Gin, PostgreSQL, Redis, MinIO, Firebase Authentication, dan Casbin RBAC.

## Persyaratan

- Go 1.25.9
- PostgreSQL
- Redis
- MinIO
- Firebase service-account JSON

## Menjalankan secara lokal

```bash
cp .env.example .env
# Lengkapi nilai rahasia dan koneksi pada .env
go mod download
go run .
```

Server default berjalan pada `http://localhost:9090`. Pemeriksaan kesehatan tersedia pada `GET /health` dan dokumentasi Swagger pada `/swagger/index.html`.

## Menjalankan dengan Docker

```bash
docker compose up --build -d
docker compose ps
```

Network eksternal `hcmosi-net` harus tersedia:

```bash
docker network create hcmosi-net
```

## Struktur utama

- `config/`: konfigurasi aplikasi dan Casbin.
- `database/`: koneksi PostgreSQL, Redis, Firebase, MinIO, dan migrasi.
- `internal/dto/`: kontrak request/response.
- `internal/middleware/`: autentikasi, pemeriksaan profil, dan otorisasi.
- `internal/models/`: model database.
- `internal/pages/handlers/`: HTTP handler.
- `internal/pages/services/`: logika bisnis.
- `internal/routes/`: registrasi endpoint.
- `internal/utils/`: utilitas aplikasi.

## Aturan pengembangan

```bash
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

Middleware route terproteksi harus selalu berurutan: JWT dan profil pada group, lalu metadata permission, Casbin, dan handler. Jangan menaruh handler sebelum middleware otorisasi.
