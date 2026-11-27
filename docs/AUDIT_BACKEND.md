# Laporan Audit Backend `be-hcm`

- **Tanggal:** 27 November 2026
- **Commit:** `a69fac0` (branch `main`)
- **Cakupan:** seluruh kode Go (config, database, route, middleware, handler, service, utils, model) dan file deployment. Dependensi tidak dipindai kerentanannya (`govulncheck` tidak terpasang).
- **Metode:** pembacaan kode, `go build`, `go vet`, `go test` (semua lolos), registrasi route (92 route, tidak panic), dan pengecekan keberadaan file. Server **tidak** dijalankan terhadap database, Redis, atau MinIO, jadi perilaku runtime disimpulkan dari kode.

**Tanda:** `✔` = dicek ulang langsung pada kode oleh auditor utama. `?` = dugaan, perlu dibuktikan. Tanpa tanda = ditemukan lewat pembacaan kode pada audit per modul, belum dicek ulang.

Path disingkat: `services/` = `internal/pages/services/`, `handlers/` = `internal/pages/handlers/`.

## Ringkasan

1. **Server tidak bisa start** dari checkout bersih karena nama file model Casbin salah (K-01).
2. **Akun bisa diambil alih** lewat reset password: OTP tidak dibatasi percobaannya (K-02).
3. **Karyawan bisa mengubah gajinya sendiri** (K-03).
4. **Karyawan selain pendiri selalu mendapat 403** di semua endpoint ber-permission (T-01).
5. **File upload saling menimpa**, dan CV pelamar bisa dibaca orang luar (K-04).
6. Absensi (geofence, shift malam), saldo cuti, dan approval pelamar tidak berfungsi sesuai tujuannya.

> **Peringatan urutan:** jangan memperbaiki T-01 sendirian. Begitu karyawan mendapat akses Casbin, celah eskalasi di T-02 dan T-03 menjadi bisa dipakai.

---

## KRITIS

| ID | Lokasi | Masalah dan dampak | Perbaikan |
|---|---|---|---|
| K-01 ✔ **SELESAI** | `config/casbin.go:21` | Memuat `config/casbinModel.conf`, file yang ada `config/casbin_model.conf`. `InitCasbin` gagal dan server berhenti, termasuk di Docker. | **Diperbaiki:** path disamakan, ditambah test `config/casbin_test.go`. Belum di-commit. |
| K-02 ✔ **SELESAI** | `utils/send_email_util.go` (`VerifyResetPasswordOTP`), `services/forgot_password_service.go` | `/forgot-password` mengembalikan `userId`, lalu verifikasi OTP reset **tanpa batas percobaan** dan tanpa rate limit. OTP 6 digit bisa ditebak berulang selama 10 menit dan diminta ulang tanpa batas, berujung ambil alih akun. | **Diperbaiki:** OTP reset dibatasi 5 percobaan per jam dan 3 kirim per 15 menit per email (429); `userId` kini berisi ID sesi reset acak. Limit per IP tetap di T-10. Belum di-commit. |
| K-03 ✔ **SELESAI** | `services/employee_profile_service.go:174-176`, `handlers/employee_profile_handler.go:184-186` | `PUT /employee-profile/update` tanpa Casbin menerima `basicSalary`, `allowances`, `totalIncome`. | **Diperbaiki:** field payroll dihapus dari endpoint self-service. **Sisa:** belum ada endpoint HR untuk mengubah gaji; `fullName` masih bisa diubah sendiri. Belum di-commit. |
| K-04 ✔ **SELESAI** | `services/applicant_service.go:153,167`, `services/company_profile_service.go:424`, `utils/minio_util.go` | Nama "folder" dipakai sebagai nama objek. Semua CV satu perusahaan saling menimpa, begitu juga sertifikat dan dokumen perusahaan. Pelamar anonim menerima presigned URL 24 jam yang nanti menunjuk CV pelamar berikutnya. Hapus satu dokumen menghapus semuanya. | **Diperbaiki:** nama objek unik di `applicant-files/` dan `company-documents/`; objek lama yang dipakai bersama tidak dihapus selama masih direferensikan. **Sisa:** file lama yang sudah tertimpa tidak bisa dipulihkan. Belum di-commit. |
| K-05 ✔ **SELESAI** | `main.go` (`refreshLeaveBalances`) | Cron `0 0 1 * *` berjalan **tiap bulan**, men-set `used=0` dan menimpa `year` semua baris. Kuota tahunan penuh lagi tiap bulan, riwayat hilang. `?` Bila satu karyawan punya baris beberapa tahun, update melanggar unique index dan gagal total. | **Diperbaiki:** rollover harian idempoten (juga saat startup) hanya menambah baris tahun baru, baris lama tidak diubah. **Sisa:** data yang sudah ter-reset perlu dihitung ulang. Belum di-commit. |

## TINGGI

### Autentikasi, otorisasi, dan RBAC

| ID | Lokasi | Masalah dan dampak | Perbaikan |
|---|---|---|---|
| T-01 ✔ **SELESAI** | `services/complete_profile_service.go:127` | Satu-satunya `AddGroupingPolicy` di seluruh repo. Karyawan yang dibuat, diimpor, atau diterima tidak punya relasi role: selalu 403. Ganti role atau hapus karyawan juga tidak mengubah policy. | **Diperbaiki:** aturan Casbin diturunkan dari database setelah tiap perubahan, saat startup (backfill), dan tiap 5 menit. Approval pelamar masih menunggu T-19. |
| T-02 ✔ **SELESAI** | `services/role_permission_management_service.go:124-137,218-243` | Permission yang diberikan tidak dibatasi pada milik pelaku; `all:all` ikut ditawarkan. | **Diperbaiki:** hanya permission yang dimiliki pelaku yang bisa diberikan. |
| T-03 ✔ **SELESAI** | `services/employee_management_service.go:219-273` | Pemegang `employee-management:update` bisa mengganti email Admin lalu reset password, atau memberi role Admin ke siapa pun. | **Diperbaiki:** akun atau role yang lebih berprivilege tidak bisa diubah, dihapus, atau diberikan; admin terakhir dilindungi. Verifikasi email baru belum ada. |
| T-04 ✔ **SELESAI** | `services/role_permission_management_service.go:207,250-264` | `roleKey` dibentuk dari nama role. Rename meninggalkan policy dan grouping di key lama; nama duplikat bisa menimpa policy Admin. | **Diperbaiki:** subject memakai ID role; nama duplikat dan "Admin" ditolak. |
| T-05 ✔ **SELESAI** | `services/role_permission_management_service.go:302-345` | Role Admin atau role yang masih dipakai bisa dihapus (lockout). | **Diperbaiki:** role Admin dan role yang terpakai tidak bisa dihapus. |
| T-06 ✔ **SELESAI** | `role_permission_management_service.go`, `complete_profile_service.go:124-160` | Policy ditulis di luar transaksi DB. `SavePolicy()` men-truncate tabel lalu menulis ulang; gagal di tengah bisa menghapus policy semua tenant. | **Diperbaiki:** policy diterapkan setelah commit; `SavePolicy` dihapus. |
| T-07 ✔ **SELESAI** | `config/casbin.go:21` | `NewEnforcer` tidak thread-safe; ubah policy bersamaan dengan `Enforce` bisa mematikan proses. | **Diperbaiki:** `SyncedEnforcer`. Belum ada watcher untuk multi-instance (sinkron tiap 5 menit). |
| T-08 ✔ **SELESAI** | `services/employee_management_service.go:377-441` | Karyawan terhapus tetap punya grouping, JWT, dan cache profil. | **Diperbaiki:** grouping dihapus, token dicabut, cache profil dibersihkan. |
| T-09 ✔ **SELESAI** | `services/authenticate_service.go` (`ResendOTP`, `VerifyOTP`) | **Login tanpa password:** `/resend-otp/:user_id` publik membuat OTP baru untuk user mana pun dan mereset hitungan percobaan (3 kali per menit), lalu `/verify-otp` mengeluarkan token. | **Diperbaiki:** OTP terikat ke sesi login acak (`userInfo.id` sebelum OTP); percobaan dibatasi 5 per jam. |
| T-10 ✔ **SELESAI** | `routes/authenticate_route.go`, `services/authenticate_service.go` | Tidak ada rate limit pada login, kirim OTP, forgot password, dan endpoint publik lain. Brute force password dan spam email. | **Diperbaiki:** limit password, OTP, dan per IP (`PUBLIC_RATE_LIMIT_PER_MINUTE`). Wajib isi `TRUSTED_PROXIES` bila di belakang proxy. |

### Isolasi tenant dan data

| ID | Lokasi | Masalah dan dampak | Perbaikan |
|---|---|---|---|
| T-11 ✔ **SELESAI** | `services/employee_management_service.go:79-92,249-297` | Role, department, position dicari hanya dengan `id`. Admin perusahaan A bisa memasang milik perusahaan B. | **Diperbaiki:** role, position, department difilter per perusahaan. Belum dicek position milik department. |
| T-12 ✔ **SELESAI** | `internal/models/department.go`, `internal/models/employee.go:25-35` | Unique index nama department, KTP, NPWP, ID card berlaku **global**. Perusahaan B tidak bisa membuat "HR" bila A sudah punya. ID card kosong disimpan `""` sehingga baris kedua gagal. | **Diperbaiki:** index komposit per perusahaan, index lama dihapus, string kosong menjadi NULL (`database/indexes.go`). |
| T-13 ✔ **SELESAI** | `services/applicant_service.go:138-198` | Lamaran publik tidak mencocokkan `company_profile_id` dengan lowongan, tidak cek tanggal buka dan tutup. | **Diperbaiki:** lowongan harus terbuka dan milik perusahaan di path; detail publik ikut difilter. |
| T-14 ✔ **SELESAI** | `services/applicant_service.go:150-176`, `services/employee_profile_service.go:90-100`, `services/work_leave_service.go:65-94`, `services/company_profile_service.go` | Upload tanpa batas ukuran dan tipe, `Content-Type` dari klien dipercaya (HTML/SVG berskrip bisa tersimpan), objek tertinggal saat transaksi gagal. | **Diperbaiki:** hanya PDF, JPG, PNG (dicek dari isi file), maks 10 MB per file dan 25 MB per request; file dihapus bila penyimpanan gagal (lamaran, dokumen, cuti). |

### Fitur yang rusak

| ID | Lokasi | Masalah dan dampak | Perbaikan |
|---|---|---|---|
| T-15 ✔ **SELESAI** | `services/employee_management_service.go:204-310` | Relasi lama di-preload lalu `tx.Save`; GORM menimpa FK baru dengan ID relasi lama. Update department, position, role tampak berhasil tetapi tidak tersimpan. | **Diperbaiki:** `Omit(clause.Associations)` saat menyimpan. |
| T-16 ✔ **SELESAI** | `services/employee_management_service.go:1213-1227` | Export Excel mengirim pointer ke `SetCellValue`; KTP, rekening, gaji keluar sebagai `0xc000...` atau `<nil>`. | **Diperbaiki:** nilai pointer di-dereference. |
| T-17 ✔ **SELESAI** | `services/employee_management_service.go:749,776`, `helpers/helpers.go:180` | Template meminta `dd/mm/yyyy`, import hanya menerima serial Excel atau `yyyy-mm-dd`. | **Diperbaiki:** menerima `dd/mm/yyyy`. |
| T-18 ✔ **SELESAI** | `services/applicant_management_service.go:110-114` | `approver.Position.IsManagerial` tanpa cek nil; pendiri tidak punya position sehingga selalu panic (500). | **Diperbaiki:** Admin boleh memproses; selain itu harus manajerial. |
| T-19 ✔ **SELESAI** | `services/applicant_management_service.go:128-182` | Approve pelamar tidak akan berhasil: `employees` tidak punya kolom `email` (transaksi jadi aborted), `RoleID` tidak diisi, dan karyawan baru diberi `PositionID` milik approver. | **Diperbaiki:** approval wajib `roleId` (opsional `departmentId`, `positionId`), cek email di `users`, email dikirim setelah commit. |
| T-20 ✔ **SELESAI** | `services/complete_profile_service.go:90` | Saldo cuti hanya dibuat untuk owner. Karyawan lain tidak bisa mengajukan cuti. | **Diperbaiki:** saldo 12 hari dibuat saat karyawan dibuat atau diterima; data lama di-backfill saat startup. |
| T-21 ✔ **SELESAI** | `services/work_leave_management_service.go:116-182` | Status lama tidak dicek: approve dua kali memotong saldo dua kali, approved lalu rejected tidak mengembalikan saldo. Tanpa row lock. | **Diperbaiki:** hanya dari Pending, dengan lock dan update bersyarat. |
| T-22 ✔ **SELESAI** | `services/work_leave_management_service.go:145` | `Position` nil menimbulkan panic yang ditelan `recover()`, respons 200 `null` tanpa tersimpan. | **Diperbaiki:** tanpa `recover`, posisi nil ditangani; Admin boleh menyetujui selain dirinya. |
| T-23 ✔ **SELESAI** | `services/work_leave_service.go:48-116` | Tidak cek tanggal tumpang tindih; cuti pending tidak dihitung dalam kuota. | **Diperbaiki:** tanggal tumpang tindih ditolak, cuti pending ikut dihitung. |
| T-24 ✔ **SELESAI** | `services/attendance_service.go:108-347` | **Geofence tidak jalan:** `AttendanceRuleMiddleware` dan `IsWithinRadius` tidak dipakai di mana pun; koordinat opsional. | **Diperbaiki:** koordinat wajib dan dicek terhadap radius kantor pada check-in dan check-out (bila koordinat kantor diisi). |
| T-25 ✔ **SELESAI** | `services/attendance_service.go:156-164,260-283` | Shift malam rusak: check-out pagi ditolak, jam akhir memakai tanggal hari ini, `IsNightShift` diabaikan. | **Diperbaiki:** jendela shift melewati tengah malam dihitung dari tanggal kerja. |
| T-26 ✔ **SELESAI** | `services/attendance_service.go:39,112,229` | `Truncate(24h)` memotong pada UTC, yaitu 07:00 WIB. Sebelum jam itu tanggal dianggap kemarin. | **Diperbaiki:** perbandingan memakai tanggal lokal. |
| T-27 ✔ **SELESAI** | `services/attendance_service.go:119-184` | Tidak cek jam, hari kerja, atau shift aktif. Double check-in bisa terjadi (tanpa unique index). | **Diperbaiki:** cek hari kerja, shift aktif, jendela waktu (buka 2 jam sebelum), unique index per hari. `MaxLateCheckIn`/`MaxLateCheckOut` belum dipakai. |
| T-28 ✔ **SELESAI** | `services/assign_shift_service.go:80-93,216-228` | Karyawan bisa punya beberapa assignment aktif; `employees.shift_id` tidak diisi saat assign. | **Diperbaiki:** satu assignment aktif per karyawan, `shift_id` disinkronkan, partial unique index. |
| T-29 ✔ **SELESAI** | `services/assign_shift_service.go:312-340` | Remove mengabaikan `ShiftID`; shift yang terlepas bisa shift lain. | **Diperbaiki:** remove memfilter `shift_id`. |
| T-30 ✔ **SELESAI** | `services/work_plan_and_work_task_service.go:505-557,729-733,784-912` | Task bisa dibaca, dibuat, dihapus tanpa cek akses ke plan. Update tanpa `assignedTo` menghapus semua assignee. | **Diperbaiki:** semua operasi task mengikuti akses plan; assignee hanya dikosongkan bila dikirim `[]`. |

## SEDANG

| ID | Lokasi | Masalah | Perbaikan |
|---|---|---|---|
| S-01 ✔ **SELESAI** | `handlers/authenticate_handler.go`, handler employee | `err.Error()` internal dikirim ke klien; password salah dibalas 500. | detail internal disembunyikan (publicDetail); password salah 401. |
| S-02 ✔ **SELESAI** | `utils/redis_util.go`, `services/authenticate_service.go` | Cek percobaan OTP tidak atomik; request paralel melewati batas 5. | percobaan dihitung atomik sebelum dibandingkan. |
| S-03 ✔ **SELESAI** | `utils/jwt_util.go`, `services/forgot_password_service.go` | Reset password tidak mencabut token lama; access token 24 jam; refresh token 7 hari diterbitkan tetapi tidak ada endpoint refresh dan tidak dicabut saat logout. | reset password mencabut sesi; endpoint POST /api/refresh-token dengan rotasi; logout menerima refreshToken. Perubahan role tidak mencabut token (Casbin sudah membaca data terbaru). |
| S-04 ✔ **SELESAI** | `routes/authenticate_route.go` (`/reset-password/:token`) | Reset token ada di path sehingga tercatat di access log Gin. | token boleh dikirim di body POST /api/reset-password; path lama disensor di log. |
| S-05 ✔ **SELESAI** | `handlers/work_leave_management_handler.go:147-175` | Handler memetakan sentinel error yang tidak pernah dikembalikan service; kasus biasa jadi 500. | sentinel error disatukan. |
| S-06 ✔ **SELESAI** | `utils/send_email_util.go:203` | Memuat `companyNotification.html`, file yang ada `company_notification.html`. Fungsi belum dipanggil. | nama template disamakan. |
| S-07 ✔ **SELESAI** | `services/work_leave_service.go:38-45` | Total hari saat pengajuan dan approval dihitung berbeda; cuti lintas tahun dibebankan ke tahun awal. | dihitung per tanggal; cuti lintas tahun ditolak. |
| S-08 ✔ **SELESAI** | `services/work_leave_management_service.go:37-78,124` | `AutoCompleteFinishedLeaves` tidak pernah dipanggil; approver dicari tanpa filter company. | penyelesaian cuti dijadwalkan harian; approver difilter per perusahaan. |
| S-09 **SEBAGIAN** | `internal/dto/shiftDTO.go`, `workPlanAndWorkTaskDTO.go` | Tag `validate:` diabaikan Gin: nama kosong dan tanggal terbalik diterima. | tag binding pada shift; nama dan urutan tanggal work plan divalidasi. Enum status dan priority belum. |
| S-10 ✔ **SELESAI** | `services/shift_management_service.go:117-127,312-345,409-446` | Department, shift pattern, dan work day lintas perusahaan diterima. | department, shift, dan work day dicek kepemilikannya. |
| S-11 ✔ **SELESAI** | `internal/models/shift.go:25`, `services/shift_management_service.go:182-189` | `isActive:false` tersimpan `true`; `?` hapus shift yang punya absensi gagal karena FK. | isActive false tersimpan; shift yang punya riwayat dinonaktifkan, bukan dihapus. |
| S-12 ✔ **SELESAI** | `services/attendance_service.go:236-256` | Perubahan assignment di tengah hari memblokir check-out. | check-out berdasarkan record absensi. |
| S-13 **BELUM** | `services/shift_management_service.go:290-490` | Rolling shift hanya CRUD, tidak ada logika rotasi. | logika rotasi adalah fitur baru yang butuh spesifikasi. Hanya validasi CRUD yang ditambah. |
| S-14 ✔ **SELESAI** | `internal/middleware/attendance_rules_middleware.go` | Kode mati yang merujuk tabel `employee_shifts` yang tidak ada. | middleware mati dihapus. |
| S-15 ✔ **SELESAI** | `services/employee_management_service.go:798-956` | Import tanpa batas ukuran dan baris; baris gagal disembunyikan (respons 200 `null`). | maks 5 MB dan 200 baris; respons berisi data dan errors. Email belum diantrekan. |
| S-16 ✔ **SELESAI** | `services/employee_management_service.go:400-425` | Error hapus relasi diabaikan; `?` work plan ikut ter-cascade. | error dikembalikan; work plan dan task dialihkan sebelum karyawan dihapus. |
| S-17 ✔ **SELESAI** | `services/complete_profile_service.go:61-66` | Request paralel bisa membuat dua perusahaan untuk satu user. | baris user di-lock (belum diuji, butuh PostgreSQL). |
| S-18 ✔ **SELESAI** | `services/employee_profile_service.go:268-437`, `employee_management_service.go:627,641` | `emp.User` nil menimbulkan panic. | relasi user kosong ditangani. |
| S-19 ✔ **SELESAI** | `services/employee_management_service.go:96,219-227` | Email tidak dinormalisasi; update dengan huruf besar membuat user tidak bisa login. | email dinormalisasi saat create dan update. Data lama berhuruf besar belum diubah. |
| S-20 ✔ **SELESAI** | `services/position_management_service.go:37-43` | Validasi level dan nama dikomentari pada create, padahal dipakai untuk otorisasi approval. | validasi create diaktifkan. |
| S-21 ✔ **SELESAI** | `services/job_vacancy_management_service.go:316` | Hapus lowongan menghapus semua pelamar; file tertinggal di MinIO. | lowongan dengan pelamar ditutup, bukan dihapus. |
| S-22 ✔ **SELESAI** | `services/company_profile_service.go:108,129-156,496` | File lama dihapus sebelum commit; nama perusahaan duplikat lolos saat update. | file lama dihapus setelah commit; nama duplikat ditolak. |
| S-23 ✔ **SELESAI** | `services/applicant_management_service.go:186-202` | Nama pelamar masuk email HTML tanpa escape. | template email melakukan escape. |

## RENDAH

| ID | Lokasi | Masalah | Perbaikan |
|---|---|---|---|
| R-01 ✔ **SELESAI** | `utils/geolocation_util.go:105` | `X-Forwarded-For` dipercaya mentah (IP audit bisa dipalsukan). Nilai lebih dari 50 karakter membuat insert log gagal. | memakai ClientIP. |
| R-02 ✔ **SELESAI** | `services/authenticate_service.go`, `forgot_password_service.go` | Pesan dan status berbeda membocorkan email terdaftar. | pesan login seragam; forgot password menjawab sama untuk email tak terdaftar. Perbedaan waktu respons masih ada. |
| R-03 ✔ **SELESAI** | `services/authenticate_service.go` (`HandleOAuth`) | Error DB saat mencari user masuk ke cabang "buat user baru". | error DB dicek lebih dulu. |
| R-04 ✔ **SELESAI** | `utils/send_email_util.go`, `ResendOTP` | SMTP tanpa timeout, dipanggil saat transaksi memegang row lock; error Redis pada limit diabaikan. | SMTP memakai timeout 15 detik. |
| R-05 ✔ **SELESAI** | `routes/authenticate_route.go` | User yang profilnya belum lengkap tidak bisa logout. | logout tidak lagi butuh profil lengkap. |
| R-06 ✔ **SELESAI** | `routes/routes.go` | Swagger terbuka di production. | Swagger dimatikan di production. |
| R-07 ✔ **SELESAI** | `internal/models/company_profile.go` | `OnDelete:CASCADE` pada `CurrentPackage`: hapus paket bisa menghapus perusahaan. | RESTRICT, constraint lama diganti saat startup (belum diuji di PostgreSQL). |
| R-08 **SEBAGIAN** | `.github/workflows/deploy.yml` | Seluruh CI/CD dikomentari; test otomatis sangat minim (tidak ada test service dan handler). | workflow ci.yml (vet, test, build) ditambahkan. Deploy tetap nonaktif. |
| R-09 **SEBAGIAN** | Berbagai service list | Tanpa pagination dan ada N+1; `limit` publik tanpa batas atas. | query limit dan offset opsional pada daftar karyawan, absensi, assignment, pelamar; limit lowongan publik maks 50. Daftar lain dan N+1 belum. |
| R-10 ✔ **SELESAI** | `services/applicant_service.go:95-99` | Detail publik menampilkan lowongan yang belum terbit atau sudah tutup. | detail publik difilter tanggal. |
| R-11 ✔ **SELESAI** | `services/job_vacancy_management_service.go:70-105` | Tanggal diparse UTC, tidak cek tutup setelah terbit. | tanggal memakai waktu lokal dan urutannya dicek. |
| R-12 ✔ **SELESAI** | DTO attendance rule | Toleransi 0 ditolak; radius negatif dan koordinat tidak valid diterima. | nilai 0 diterima, rentang koordinat dan radius divalidasi. |
| R-13 ✔ **SELESAI** | `services/shift_management_service.go:296,364-374`, `attendance_rule_service.go:64` | Cek duplikat rawan race; respons berisi ID pattern yang tidak ada di DB. | respons dari data tersimpan, error cek duplikat ditangani. Belum ada unique index untuk rolling rule. |
| R-14 ✔ **SELESAI** | `handlers/employee_profile_handler.go:27-145` | Input angka atau tanggal salah diabaikan diam-diam (`1,000,000` terbaca 1). | tanggal dan JSON salah dibalas 400. |
| R-15 ✔ **SELESAI** | `utils/get_or_create_util.go`, `services/company_profile_service.go:55-80` | `phoneNumber` saat registrasi tidak disimpan; `packageName` di login kosong. | phoneNumber disimpan, packageName terisi. |
| R-16 ✔ **SELESAI** | `services/work_plan_and_work_task_service.go`, `routes/work_leave_route.go` | ID department invalid diabaikan; tidak ada endpoint batal cuti. | department tidak valid ditolak; endpoint batal cuti ditambahkan. |
| R-17 ✔ **SELESAI** | `internal/models/casbinRule.go` | Kolom 100 karakter; nama role panjang bisa gagal disimpan (terselesaikan bila memakai role ID, T-04). | terselesaikan oleh T-04. |

---

## Urutan perbaikan yang disarankan

| Fase | Isi | Alasan |
|---|---|---|
| 0 | K-01 | Tanpa ini aplikasi tidak bisa dijalankan atau diuji. |
| 1 | K-02, K-03, K-04, T-09, T-10, T-13, T-14 | Celah yang bisa dipakai orang luar atau karyawan biasa saat ini. |
| 2 | Satu paket: T-02 sampai T-08, T-11, lalu T-01 | Perbaikan RBAC; T-01 terakhir agar tidak membuka eskalasi. |
| 3 | K-05, T-20 sampai T-23 | Data cuti rusak makin lama dibiarkan. Cek data `leave_balances` yang sudah ter-reset. |
| 4 | T-12, T-15 sampai T-19 | Data karyawan dan rekrutmen. T-12 butuh migrasi index. |
| 5 | T-24 sampai T-30 | Absensi, shift, work plan. |
| 6 | Sedang dan Rendah | |

**Perlu keputusan kebijakan** sebelum diperbaiki: apakah cuti dihitung per hari kalender atau hari kerja; apakah tanggal lampau boleh diajukan; siapa yang boleh menyetujui cuti pendiri atau level tertinggi; apakah manajer dibatasi per department.
