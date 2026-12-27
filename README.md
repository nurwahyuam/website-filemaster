# FileMaster
All Your Files. One Powerful Platform.

Status: **Phase 2** (API dasar, MySQL, GORM, migrasi, Redis). Belum ada autentikasi, upload, pemrosesan file, atau UI.

## Menjalankan (butuh Go 1.26+ dan Docker)
    cp .env.example .env                  # isi kedua password
    cp backend/.env.example backend/.env  # DB_PASSWORD harus sama
    docker compose up -d --wait
    cd backend
    go mod tidy                           # mengunduh modul dan membuat go.sum
    go run ./cmd/migrate up
    go run ./cmd/server                   # http://localhost:8080/api/v1/health

Jika SQL Phase 1 sudah diterapkan manual, kosongkan database itu dulu (`migrate` akan gagal karena tabel sudah ada). `migrate down` menghapus tabel beserta datanya.

## Memakai XAMPP (tanpa Docker untuk database)
1. Start MySQL di XAMPP, lalu di phpMyAdmin buat database `filemaster_db` (utf8mb4_general_ci).
2. Di `backend/.env` isi `DB_USER=root` dan biarkan `DB_PASSWORD=` kosong.
3. Redis tidak ada di XAMPP dan harus dijalankan terpisah (Docker, WSL, atau Memurai).
4. `go mod tidy`, `go run ./cmd/migrate up`, `go run ./cmd/server`.

XAMPP memakai MariaDB, bukan MySQL. Password kosong hanya untuk komputer sendiri.

## Test
    TEST_DB_PASSWORD=... TEST_REDIS_ADDR=127.0.0.1:6379 go test ./...

Rancangan lengkap: docs/ARCHITECTURE.md
