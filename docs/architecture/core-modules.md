# Batas Modul Go Core

## Tujuan

`apps/core` adalah modular monolith. Modul domain memiliki tanggung jawab yang jelas agar dapat dikembangkan secara terpisah tanpa memecah aplikasi menjadi banyak layanan terlalu dini.

## Susunan direktori

```text
apps/core/
├── cmd/
│   ├── fala-core/       # Entry point server HTTP dan perakitan dependensi
│   └── fala-migrate/    # Runner migrasi
├── internal/
│   ├── config/          # Konfigurasi environment
│   ├── logging/         # Logger JSON berbasis slog
│   ├── database/        # Pool pgx dan golang-migrate
│   ├── httpapi/         # Router Chi, middleware, health/readiness
│   ├── idgen/           # Pembuat ID
│   ├── app/             # Perakitan aplikasi, handler, alur chat
│   └── modules/         # Modul domain
└── migrations/          # Migrasi SQL yang ditanam ke binary
```

## Modul domain

- `auth`: PIN Argon2id, masa berlaku, lockout, sesi, otorisasi.
- `conversation`: siklus hidup percakapan dan pesan.
- `memory`: memori permanen, revisi, relasi, pencarian, kandidat, persetujuan.
- `personality`: identitas inti dan profil adaptif berversi.
- `behavior`: profil perilaku, jam tenang, kebijakan proaktif, pemicu.
- `orchestration`: kebijakan penyedia, klien Runtime, tugas AI, percobaan.
- `tasks`: antrean tugas, handler, retry, pembatalan, peristiwa.
- `audit`: catatan keamanan dan perubahan penting bagi pemilik.

## Aturan dependensi

1. `cmd/*` merakit konfigurasi, logger, basis data, dan lapisan HTTP; jangan tempatkan logika domain di sana.
2. Paket infrastruktur (`config`, `logging`, `database`, `httpapi`) tidak boleh bergantung pada modul domain.
3. Modul domain berada di `internal/modules/<nama-modul>/` dan mengelola tipe, antarmuka layanan, serta adaptor persistensinya.
4. Modul tidak boleh mengimpor implementasi internal modul lain. Koordinasi lintas modul dilakukan melalui antarmuka aplikasi atau kontrak eksplisit.
5. Hanya Core yang memiliki koneksi PostgreSQL. Runtime Python berkomunikasi melalui HTTP/kontrak.
6. Jangan membuat paket utilitas generik atau `pkg/` sebelum ada kebutuhan bersama yang nyata.

## Persistensi dan migrasi

Setiap modul menggunakan antarmuka repositori dengan adaptor PostgreSQL dan/atau in-memory sesuai kebutuhan. `internal/app` menggabungkan layanan dan memasang handler HTTP.

Migrasi berada di `apps/core/migrations/` dengan pasangan `NNNNNN_nama.up.sql` dan `NNNNNN_nama.down.sql`. Migrasi yang sudah diterapkan tidak boleh diedit; tambahkan migrasi baru.

## Endpoint kesehatan

- `GET /healthz`: liveness, mengembalikan 200 saat proses melayani permintaan dan tidak bergantung pada PostgreSQL.
- `GET /readyz`: readiness. Mengembalikan 503 dengan `database: "not_configured"` jika `FALA_DATABASE_URL` kosong; 503 dengan `database: "unavailable"` jika basis data tidak dapat dihubungi; dan 200 dengan `database: "ok"` jika sehat.

Kegagalan ping saat startup tidak harus menghentikan server; readiness dapat pulih saat dependensi tersedia kembali.
