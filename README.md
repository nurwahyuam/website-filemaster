# FileMaster
All Your Files. One Powerful Platform.

Status: **Phase 1** (arsitektur, struktur, setup infrastruktur, skema database). Belum ada server atau UI yang bisa dijalankan.

## Menyiapkan database
    cp .env.example .env                  # isi kedua password
    cp backend/.env.example backend/.env  # DB_PASSWORD harus sama
    docker compose up -d --wait
    docker compose exec -T mysql sh -c 'mysql -ufilemaster -p"$MYSQL_PASSWORD" filemaster_db' < backend/migrations/000001_init.up.sql

Rancangan lengkap: docs/ARCHITECTURE.md
