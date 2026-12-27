# Arsitektur FileMaster

## 1. Arsitektur sistem
```mermaid
flowchart LR
  UI[React + Vite] -->|REST /api/v1| API[Go + Gin]
  API -->|SSE status| UI
  API --> DB[(MySQL 8)]
  API -->|enqueue| R[(Redis)]
  R --> W[Go Worker]
  W --> DB
  W --> E[PDFcpu, qpdf, LibreOffice, FFmpeg, libvips]
  API --> S[(Storage sementara)]
  W --> S
```
Lapisan: handler (HTTP) → service (aturan bisnis) → repository (GORM). Worker memakai service dan repository yang sama. API dan worker dipisah prosesnya agar pekerjaan berat tidak mengganggu request.

## 2. Teknologi
| Komponen | Peran |
|---|---|
| Gin, GORM | REST API, akses MySQL (prepared statements) |
| Redis + asynq | antrean, retry, timeout job (asynq: library Go tambahan); juga rate limit dan refresh token |
| PDFcpu | merge, split, watermark |
| qpdf | rotate, urutkan/ekstrak/hapus halaman, optimasi PDF |
| libvips | konversi, resize, kompresi gambar; rasterisasi PDF (dukungan poppler) |
| LibreOffice | dokumen Office |
| FFmpeg | video dan audio |
| Go stdlib | ZIP; decode BMP via golang.org/x/image |
| React, TypeScript, Tailwind, shadcn/ui, TanStack Query, Axios | frontend |

## 3. Keterbatasan yang perlu diketahui
- **PDF → DOCX**: LibreOffice hanya mendekati tata letak asli (sering berupa text box); PDF hasil pindaian tidak di-OCR.
- **Kompres PDF**: qpdf/PDFcpu terbatas; PDF berisi teks bisa hampir tidak mengecil, dan tiga level belum tentu berbeda nyata. Ghostscript lebih efektif tetapi di luar stack (lisensi AGPL) dan butuh persetujuan.
- **Office → PDF**: tata letak bisa bergeser jika font asli tidak terpasang.
- **XLSX → CSV**: satu CSV per sheet, dikemas ZIP bila lebih dari satu.
- **WAV** tidak punya pengaturan bitrate; kompresinya berarti konversi ke MP3/AAC atau menurunkan sample rate.

## 4. Database `filemaster_db`
Skema resmi: `backend/migrations/` (SQL, bukan GORM AutoMigrate, agar perubahan terkontrol).
- `processing_jobs` adalah induk; `conversion_jobs`, `compression_jobs`, `pdf_jobs` menyimpan detail 1:1. Job arsip cukup di induk.
- `job_files` (tabel tambahan) mencatat banyak input berurutan dan banyak output per job.
- Tamu tanpa akun dikenali lewat `guest_id` (cookie bertanda tangan).
- ID internal BIGINT; yang keluar lewat API hanya UUID.

### ERD
```mermaid
erDiagram
  users ||--o| user_settings : has
  users |o--o{ files : owns
  users |o--o{ processing_jobs : creates
  processing_jobs ||--o{ job_files : uses
  files ||--o{ job_files : in
  processing_jobs ||--o| conversion_jobs : detail
  processing_jobs ||--o| compression_jobs : detail
  processing_jobs ||--o| pdf_jobs : detail
  files ||--o{ download_logs : logged
  users |o--o{ download_logs : makes
```

## 5. REST API (/api/v1)
| Method | Path | Akses |
|---|---|---|
| POST | /auth/register, /auth/login, /auth/refresh, /auth/logout | publik |
| GET, PATCH | /users/me, /users/me/settings | login |
| GET | /history | login |
| GET | /tools (format yang benar-benar didukung server) | publik |
| POST | /files/upload | tamu/login |
| GET, DELETE | /files/:id | pemilik |
| POST | /convert, /compress | tamu/login |
| POST | /pdf/merge, /pdf/split, /pdf/rotate, /pdf/organize, /pdf/extract, /pdf/delete-pages, /pdf/watermark | tamu/login |
| GET | /pdf/:id/info (jumlah halaman) | pemilik |
| POST | /images/compress, /images/convert, /images/resize | tamu/login |
| POST | /videos/compress, /videos/convert, /videos/resize | tamu/login |
| POST | /audio/convert, /audio/compress | tamu/login |
| POST | /archive/create, /archive/extract | tamu/login |
| GET | /jobs/:id, /jobs/:id/events (SSE) | pemilik |
| GET | /jobs/:id/download (?file=uuid; banyak hasil = ZIP) | pemilik |
| DELETE | /jobs/:id (batalkan/hapus) | pemilik |
| GET | /health | publik |

Respons: `{"success":true,"data":{},"meta":{}}` atau `{"success":false,"error":{"code":"FILE_TOO_LARGE","message":"..."}}`. Job dibuat dengan status 202. Dokumentasi OpenAPI dibuat bersama handler.

## 6. Alur pemrosesan
```mermaid
sequenceDiagram
  participant U as React
  participant A as API
  participant Q as Redis
  participant W as Worker
  U->>A: upload file
  A->>A: validasi ukuran, ekstensi, isi (magic bytes)
  A-->>U: file UUID
  U->>A: buat job + opsi
  A->>Q: simpan job pending, enqueue
  A-->>U: 202 job UUID
  Q->>W: ambil job
  W->>W: processing, jalankan engine, verifikasi hasil
  W-->>A: status/progress (MySQL + Redis pub/sub)
  A-->>U: SSE (cadangan: polling)
  U->>A: download
```

## 7. Keamanan
- Nama file di disk berupa UUID; nama asli hanya metadata.
- Validasi isi file, bukan hanya header klien (DOCX/XLSX/PPTX diperiksa struktur ZIP-nya).
- `exec.CommandContext` dengan argumen terpisah, tanpa shell; process group dimatikan saat timeout.
- Worker di container non-root tanpa akses internet, dengan batas CPU/memori; profil LibreOffice terpisah per job.
- FFmpeg dibatasi `-protocol_whitelist file`.
- Ekstrak ZIP: tolak path traversal dan symlink; batasi jumlah entri serta total ukuran (zip bomb).
- Argon2id, access token singkat, refresh token di cookie httpOnly, rate limit, cek kepemilikan di tiap endpoint.
- File kedaluwarsa dihapus berkala.
