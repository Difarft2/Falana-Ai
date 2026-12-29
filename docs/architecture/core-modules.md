# Batas Modul Core

`apps/core` menggunakan arsitektur Modular Monolith. Paket disusun agar modul domain dapat berkembang secara mandiri tanpa terlalu dini dipecah menjadi layanan terpisah.

## Struktur saat ini

```text
apps/core/
├── cmd/
│   ├── fala-core/       # Titik masuk server HTTP dan wiring dependensi
│   └── fala-migrate/    # Titik masuk pelaksana migrasi
├── internal/
│   ├── config/          # Konfigurasi berbasis variabel lingkungan
│   ├── logging/         # Logger JSON slog
│   ├── database/        # Pool pgx dan pelaksana migrasi golang-migrate
│   ├── httpapi/         # Router Chi, middleware, handler kesehatan/readiness
│   ├── idgen/           # Pembantu pembuatan ID
│   ├── app/             # Komposisi aplikasi, handler HTTP, alur chat
│   └── modules/         # auth, conversation, memory, personality, behavior, orchestration, tasks, audit
└── migrations/          # Berkas migrasi SQL yang disematkan
```

## Aturan dependensi

1. `cmd/*` menghubungkan konfigurasi, logging, basis data, dan lapisan HTTP. Hindari wiring di initializer paket.
2. Paket infrastruktur (`config`, `logging`, `database`, `httpapi`) tidak boleh mengimpor modul domain.
3. Modul domain berada di `internal/modules/<nama-modul>/`. Setiap modul dapat memiliki tipe domain, antarmuka service, dan adapter persistensinya sendiri.
4. Modul tidak boleh mengimpor implementasi internal modul lain. Koordinasi lintas modul dilakukan melalui antarmuka aplikasi atau kontrak bersama yang eksplisit.
5. Hanya Core yang memiliki akses PostgreSQL. Python AI Runtime tidak boleh mengimpor driver PostgreSQL; komunikasi dilakukan melalui HTTP/kontrak eksplisit.
6. Hindari membuat `pkg/` atau paket utilitas generik sebelum ada kebutuhan bersama yang nyata.

## Modul yang sudah tersedia

- `auth`: PIN pemilik Argon2id, lockout, masa berlaku, dan sesi.
- `conversation`: percakapan dan pesan.
- `memory`: mesin memori permanen, revisi, relasi, pengambilan konteks, dan kandidat.
- `personality`: identitas inti tetap dan profil adaptif berversi.
- `behavior`: profil, jam tenang, kebijakan proaktif, dan siklus hidup pemicu.
- `orchestration`: kebijakan penyedia, klien Runtime HTTP, serta pencatatan tugas dan percobaan AI.
- `tasks`: antrean tugas latar belakang persisten, handler, percobaan ulang, dan peristiwa.
- `audit`: catatan keamanan dan siklus hidup yang dapat dilihat pemilik.

Setiap modul menjaga antarmuka repository sendiri dengan adapter memori dan PostgreSQL. `internal/app` mengomposisikan modul serta memasang handler HTTP; modul tidak mengimpor implementasi internal modul lain.

## Endpoint kesehatan

- `GET /healthz` — pemeriksaan liveness. Mengembalikan `200` jika proses melayani permintaan dan tidak bergantung pada koneksi PostgreSQL.
- `GET /readyz` — pemeriksaan readiness. Memeriksa dependensi yang diperlukan oleh Core, termasuk konektivitas basis data jika dikonfigurasi. Status koneksi yang berhasil tidak dengan sendirinya membuktikan bahwa seluruh migrasi sudah diterapkan.

## Aturan perubahan skema

- Tambahkan pasangan migrasi bernomor baru di `migrations/`; jangan mengubah migrasi yang sudah diterapkan.
- Migrasi dijalankan melalui `go run ./cmd/fala-migrate` dengan `FALA_DATABASE_URL` tersedia di lingkungan proses.
- Pengujian integrasi menggunakan skema khusus per pengujian. Jangan menjalankannya terhadap basis data produksi.
