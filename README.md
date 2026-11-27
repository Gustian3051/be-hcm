# HCMOSI Backend

REST API Human Capital Management multi-perusahaan: karyawan, struktur organisasi, role dan permission, shift, absensi, cuti, work plan, dan rekrutmen.

**Teknologi:** Go, Gin, GORM, PostgreSQL, Redis, object storage S3-compatible (RustFS), Firebase Authentication, Casbin RBAC, SMTP.

## Daftar isi

- [Mulai cepat](#mulai-cepat)
- [Menjalankan tanpa Docker](#menjalankan-tanpa-docker)
- [Konfigurasi](#konfigurasi)
- [Autentikasi dan otorisasi](#autentikasi-dan-otorisasi)
- [API](#api)
- [Aturan bisnis](#aturan-bisnis)
- [Tugas terjadwal](#tugas-terjadwal)
- [Pengembangan](#pengembangan)
- [Deployment](#deployment)
- [Pemecahan masalah](#pemecahan-masalah)
- [Keterbatasan](#keterbatasan)

## Mulai cepat

Stack lokal lengkap (aplikasi, PostgreSQL, Redis, RustFS) dengan Docker.

**Yang dibutuhkan**

- Docker dan Docker Compose
- File service account Firebase, disimpan sebagai `serviceAccountKey.json` di root proyek
- Akun SMTP (port 587) untuk mengirim OTP

**Langkah**

1. Salin konfigurasi:

   ```bash
   cp .env.example .env
   ```

2. Isi nilai yang kosong di `.env`: `JWT_SECRET`, `ENCRYPT_KEY`, `DB_PASSWORD`, `RUSTFS_ACCESS_KEY`, `RUSTFS_SECRET_KEY`, `SMTP_HOST`, `SMTP_USER`, dan `SMTP_PASS`. Buat secret dengan:

   ```bash
   openssl rand -base64 32
   ```

3. Jalankan:

   ```bash
   docker compose -f docker-compose.yml -f docker-compose.local.yml up --build -d
   docker compose -f docker-compose.yml -f docker-compose.local.yml ps
   ```

4. Periksa server:

   ```bash
   curl http://localhost:9090/health
   ```

| Layanan | Alamat |
|---|---|
| API | `http://localhost:9090` |
| Swagger | `http://localhost:9090/swagger/index.html` |
| Konsol RustFS | `http://localhost:9001` |

PostgreSQL dan Redis hanya bisa diakses dari dalam jaringan Docker. Skema database dibuat otomatis saat aplikasi start.

URL file yang diberikan API memakai host `rustfs.localhost`. Browser dan `curl` mengarahkannya ke komputer lokal; sebagian alat lain (misalnya Node.js di Windows) tidak mengenalinya.

Menghentikan stack (tambahkan `-v` untuk ikut menghapus data):

```bash
docker compose -f docker-compose.yml -f docker-compose.local.yml down
```

## Menjalankan tanpa Docker

Butuh Go 1.25.9 atau lebih baru, serta PostgreSQL, Redis, dan object storage S3-compatible yang sudah berjalan.

```bash
cp .env.example .env    # lengkapi nilai rahasia dan koneksi
go mod download
go run ./cmd
```

Jalankan dari **root proyek**: model Casbin (`config/`) dan template email (`internal/template/`) dibaca relatif terhadap folder kerja.

## Konfigurasi

Contoh lengkap beserta penjelasannya ada di [.env.example](.env.example). Variabel environment mengalahkan isi file. Bila `APP_ENV=production` diset sebagai variabel environment, file yang dibaca adalah `.env.prod`.

| Kelompok | Variabel | Catatan |
|---|---|---|
| Aplikasi | `APP_ENV`, `APP_PORT`, `TIMEZONE`, `CORS_ALLOWED_ORIGINS` | `production` mematikan Swagger |
| Proxy dan limit | `TRUSTED_PROXIES`, `PUBLIC_RATE_LIMIT_PER_MINUTE` | Lihat [Deployment](#deployment) |
| Secret | `JWT_SECRET`, `ENCRYPT_KEY` | JWT minimal 32 byte; kunci enkripsi 16, 24, atau 32 byte |
| Database | `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` | |
| Redis | `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD` | Wajib: sesi, OTP, dan limit disimpan di sini |
| Object storage | `RUSTFS_ENDPOINT`, `RUSTFS_ACCESS_KEY`, `RUSTFS_SECRET_KEY`, `RUSTFS_BUCKET_NAME`, `RUSTFS_PUBLIC_URL`, `RUSTFS_USE_SSL` | Endpoint harus bisa dijangkau browser |
| SMTP | `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `RESET_PASSWORD_BASE_URL` | STARTTLS; TLS implisit (465) tidak didukung |
| Firebase | `FIREBASE_PATH_FILE` | |

## Autentikasi dan otorisasi

### Login

1. `POST /api/login` (email dan password) atau `POST /api/oauth` (token Firebase). Server mengirim OTP ke email.
2. Pada respons langkah 1, `userInfo.id` adalah **ID sesi login**, bukan ID user. Sesi berlaku 15 menit.
3. `POST /api/verify-otp/{idSesi}` dengan `{"otp": "123456"}`. Respons berisi `accessToken` (24 jam), `refreshToken` (7 hari), dan ID user yang asli.
4. Kirim header `Authorization: Bearer <accessToken>`.

Pemilik perusahaan baru mendaftar lewat `/api/oauth` (akun dibuat otomatis), verifikasi OTP, lalu `POST /api/complete-profile/{userId}` untuk membuat perusahaan. Pembuatnya mendapat role `Admin`. Akun karyawan dibuat oleh perusahaan, bukan mendaftar sendiri.

`POST /api/refresh-token` dengan `{"refreshToken": "..."}` mengembalikan pasangan token baru; token lama tidak bisa dipakai lagi. Saat logout, kirim `refreshToken` di body agar ikut dicabut.

### Lupa password

1. `POST /api/forgot-password` dengan email. Field `userId` pada respons adalah **ID sesi reset** (acak).
2. `POST /api/verify-otp-forgot-password/{idSesi}` mengembalikan `resetToken`.
3. `POST /api/reset-password` dengan `token`, `newPassword`, dan `confirmPassword`. Semua sesi lama dicabut.

### Batas percobaan

| Aksi | Batas |
|---|---|
| Request POST tanpa login, per IP dan endpoint | 60 per menit (`PUBLIC_RATE_LIMIT_PER_MINUTE`) |
| Password salah, per email | 10 per 15 menit |
| Kirim OTP login, per akun | 5 per 15 menit |
| Tebak OTP login, per akun | 5 per jam |
| Kirim OTP reset, per email | 3 per 15 menit |
| Tebak OTP reset, per email | 5 per jam |

Melewati batas menghasilkan status `429`.

### Hak akses

Setiap role memiliki permission berbentuk `resource:action`, misalnya `employee-management:create`. Database adalah sumber kebenaran; aturan Casbin diturunkan darinya setelah setiap perubahan.

- Tidak ada yang bisa memberi atau mengubah akses melebihi miliknya sendiri.
- Role `Admin` tidak bisa diubah atau dihapus, dan administrator terakhir tidak bisa dihapus.
- Role yang masih dipakai karyawan tidak bisa dihapus.

## API

Semua endpoint diawali `/api`, kecuali `/health` dan `/swagger`.

| Prefix | Fungsi | Akses |
|---|---|---|
| `/login`, `/oauth`, `/verify-otp`, `/resend-otp`, `/refresh-token`, `/logout` | Autentikasi | Publik (logout butuh token) |
| `/forgot-password`, `/verify-otp-forgot-password`, `/resend-otp-forgot-password`, `/reset-password` | Lupa password | Publik |
| `/landing-page` | Daftar lowongan dan kirim lamaran | Publik |
| `/complete-profile` | Pendaftaran perusahaan | Token |
| `/employee-profile` | Profil sendiri | Token |
| `/company-profile` | Data dan dokumen perusahaan | `company-management` |
| `/department`, `/position` | Struktur organisasi | `department-management`, `position-management` |
| `/role-permission` | Role dan permission | `role-permission-management` |
| `/employee-management` | Karyawan, import dan export Excel | `employee-management` |
| `/shift`, `/attendance-rule` | Shift, penugasan, aturan absensi | `shift-management` |
| `/attendance` | Check-in, check-out, riwayat | `attendance`; `/attendance/data` butuh `attendance-management` |
| `/work-leave` | Pengajuan, pembatalan, saldo cuti sendiri | `work-leave` |
| `/work-leave-management` | Persetujuan cuti | `work-leave-management` |
| `/work-plan`, `/task` | Rencana kerja dan tugas | `work-plan` |
| `/job-vacancy` | Lowongan | `job-vacancy-management` |
| `/applicant-management` | Pelamar | `applicant-management` |

Daftar method dan path lengkap ada di `internal/routes/`. Dokumentasi Swagger di `docs/` belum mencakup perubahan terbaru (misalnya refresh token, pembatalan cuti, dan format hasil import).

### Konvensi

- **Pagination:** `?limit=20&offset=40` pada daftar karyawan, absensi, riwayat absensi, penugasan shift, dan pelamar (maksimal 200). Tanpa `limit`, semua data dikembalikan. Daftar lowongan publik dibatasi 50.
- **Upload:** hanya PDF, JPG, dan PNG (diperiksa dari isi file), maksimal 10 MB per file dan 25 MB per request.
- **Import karyawan:** maksimal 200 baris dan 5 MB. Respons `{count, data, errors}`; `errors` menjelaskan baris yang dilewati.
- **Status error:** `400` input tidak valid, `401` token atau kredensial salah, `403` di luar hak akses, `404` tidak ditemukan, `409` bentrok dengan keadaan sekarang, `429` terlalu sering. Sebagian endpoint lama masih membalas `500` untuk kesalahan input.

## Aturan bisnis

**Absensi**

- Check-in dan check-out wajib mengirim `latitude` dan `longitude`, dicek terhadap radius kantor bila koordinat kantor diisi.
- Check-in dibuka 2 jam sebelum shift sampai shift berakhir. Check-out diterima sampai 6 jam setelahnya.
- Shift yang jam selesainya tidak lebih besar dari jam mulai dianggap melewati tengah malam.
- Satu karyawan hanya punya satu shift aktif.

**Cuti**

- Karyawan baru mendapat 12 hari per tahun.
- Dihitung per hari kalender, termasuk akhir pekan. Satu pengajuan tidak boleh melewati pergantian tahun.
- Tanggal tidak boleh tumpang tindih; pengajuan yang masih menunggu ikut mengurangi kuota.
- Admin boleh menyetujui siapa pun kecuali dirinya. Selain Admin harus berposisi manajerial dengan level lebih tinggi.

**Rekrutmen**

- Lamaran hanya diterima untuk lowongan yang sedang dibuka.
- Menyetujui pelamar wajib menyertakan `roleId` (opsional `departmentId` dan `positionId`), lalu akun karyawan dibuat.
- Menghapus lowongan yang sudah punya pelamar hanya menutupnya.

## Tugas terjadwal

Berjalan di dalam proses aplikasi, memakai `TIMEZONE`.

| Jadwal | Tugas |
|---|---|
| Startup dan 00:00 | Buat saldo cuti tahun berjalan; riwayat tidak diubah |
| Startup dan 00:05 | Tandai cuti yang sudah lewat sebagai selesai |
| Startup dan tiap 5 menit | Sinkronkan aturan Casbin dari database |

## Pengembangan

```bash
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

Test memakai SQLite, Redis tiruan, serta server S3 dan SMTP tiruan, sehingga tidak butuh layanan luar. Test tersebut **tidak** menguji perilaku khusus PostgreSQL (foreign key, row lock, migrasi); uji perubahan database terhadap PostgreSQL asli.

CI (`.github/workflows/ci.yml`) menjalankan vet, test, dan build pada pull request serta push ke `main` dan `staging`.

### Struktur

```
cmd/                      titik masuk aplikasi dan penjadwal
config/                   konfigurasi dan model Casbin
database/                 koneksi, migrasi, dan index
deployments/              override Compose untuk staging dan production
docs/                     Swagger dan laporan audit
helpers/                  fungsi bantu umum
internal/
  dto/                    kontrak request dan response
  middleware/             autentikasi, otorisasi, limit
  models/                 model database
  pages/handlers/         HTTP handler
  pages/services/         logika bisnis
  routes/                 registrasi endpoint
  template/               template email
  utils/                  utilitas
```

### Menambah endpoint

Middleware route terproteksi harus selalu berurutan: JWT dan profil pada group, lalu metadata permission, Casbin, dan handler. Jangan menaruh handler sebelum middleware otorisasi.

```go
group.Use(middleware.JwtAuthMiddleware(), middleware.CheckProfileMiddleware(db))
group.GET("/data",
    WithPermission("department-management", "read"),
    middleware.CasbinMiddleware(enforcer),
    handler.Data,
)
```

## Deployment

`docker-compose.yml` hanya menjalankan aplikasi. PostgreSQL, Redis, dan object storage disediakan oleh environment; isi host-nya di `.env` (bukan `localhost`).

```bash
docker network create hcmosi-net    # sekali saja
docker compose up --build -d
```

Container berjalan sebagai user non-root (UID 65532) dengan filesystem read-only. `serviceAccountKey.json` harus ada dan bisa dibaca user tersebut.

**Sebelum production**

- [ ] Cadangkan database. Aplikasi menjalankan migrasi skema dan index saat start.
- [ ] Set `APP_ENV=production`.
- [ ] Bila di belakang reverse proxy, isi `TRUSTED_PROXIES` dengan IP atau CIDR proxy. Bila kosong, semua pengguna terhitung satu IP dan berbagi batas request.
- [ ] `RUSTFS_ENDPOINT` memakai alamat yang bisa diakses browser pengguna.
- [ ] Bila pindah dari MinIO, salin file lama ke RustFS dan ganti variabel `MINIO_*` menjadi `RUSTFS_*`.
- [ ] Setelah start, periksa log untuk pesan `[ERROR]`.

Workflow deploy di `.github/workflows/deploy.yml` saat ini dinonaktifkan (seluruhnya dikomentari).

## Pemecahan masalah

| Gejala | Penyebab dan solusi |
|---|---|
| `missing required configuration: ...` | Variabel yang disebut belum diisi. Nama lama `MINIO_*` tidak lagi dibaca. |
| `JWT_SECRET must contain at least 32 bytes` | Nilai yang berupa base64 valid di-decode dulu. Gunakan `openssl rand -base64 32`. |
| `read firebase credential` | `serviceAccountKey.json` tidak ada di lokasi `FIREBASE_PATH_FILE`. |
| `network hcmosi-net declared as external, but could not be found` | Jalankan `docker network create hcmosi-net`. |
| Log `index ... not created, remove duplicate rows` | Ada data ganda (misalnya absensi ganda atau dua shift aktif). Bersihkan lalu restart. |
| URL file tidak bisa dibuka | Host pada `RUSTFS_ENDPOINT` tidak terjangkau dari browser. |
| Semua pengguna mendapat `429` | `TRUSTED_PROXIES` belum diisi di belakang proxy. |

Log aplikasi: `docker compose logs -f hcmosi-backend`.

## Keterbatasan

- Jalankan **satu instance**. Aturan Casbin disimpan di memori dan belum disinkronkan antar instance.
- Aturan rolling shift bisa disimpan, tetapi rotasinya belum dijalankan otomatis.
- Cuti untuk tahun depan baru bisa diajukan setelah saldo tahun itu dibuat (1 Januari).
- Nilai `status` dan `priority` pada work plan dan task belum dibatasi.

Riwayat temuan audit dan statusnya ada di [docs/AUDIT_BACKEND.md](docs/AUDIT_BACKEND.md).
