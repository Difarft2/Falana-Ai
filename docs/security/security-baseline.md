# Baseline Keamanan FALA

Dokumen ini menetapkan batas keamanan minimum selama pengembangan. Dokumen ini bukan pengganti pemeriksaan kode dan pengujian.

## Rahasia dan konfigurasi

- Jangan commit kredensial, kunci API, token, private key, kata sandi basis data, PIN/hash PIN, materi sesi, atau data pribadi.
- Simpan konfigurasi lokal di berkas `.env` yang diabaikan Git. Commit hanya `.env.example` dengan nilai contoh.
- Go Core membaca `FALA_*` dari environment proses dan tidak memuat `.env` otomatis. Ekspor dengan `set -a && . ./.env && set +a` atau atur variabel langsung.
- Python Runtime membaca `FALA_AI_RUNTIME_*` dan dapat memuat `.env` lokal melalui `pydantic-settings`; environment proses lebih utama.
- Jangan mencatat URL koneksi basis data lengkap atau menggemakan string koneksi pada error.
- Gunakan `\\password` di `psql` untuk mengatur kata sandi secara interaktif.
- Jika rahasia bocor, anggap dikompromikan dan segera cabut/rotasi.

## Basis data

- PostgreSQL native disediakan pengembang; repositori tidak memasang atau mengubah konfigurasi server.
- Hanya `apps/core` memiliki koneksi PostgreSQL dan menjalankan migrasi. Runtime tidak memiliki driver PostgreSQL.
- Gunakan role aplikasi non-superuser khusus. `fala_app` dan `fala` adalah nama contoh, bukan jaminan objek sudah dibuat.
- Migrasi berupa pasangan SQL up/down. Tambahkan migrasi bernomor baru; jangan mengubah migrasi yang telah diterapkan.
- Tes integrasi harus menggunakan basis data pengembangan/pengujian terpisah dan skema tes terisolasi.

## Penyedia model dan memori

- Kebijakan penyedia hanya menyimpan metadata non-rahasia. Nilai kunci literal seperti `api_key` ditolak oleh validasi Core dan Python.
- `api_key_env` harus sesuai `^FALA_PROVIDER_[A-Z0-9_]{1,48}$`, agar tidak menunjuk rahasia lain seperti token internal atau URL basis data.
- `base_url` harus URL HTTP(S) tanpa kredensial tertanam, query, atau fragment.
- Penyedia nonaktif tidak boleh dipilih untuk perutean.
- Error/log penyedia harus disanitasi; body upstream, kunci API, header otorisasi, dan URL koneksi tidak boleh terekspos.
- Kandidat memori berisi rahasia harus ditolak.
- Ekstraksi sensitif/terbatas implisit memerlukan persetujuan pemilik dan tidak tersedia sebelum disetujui.
- Memori terbatas hanya dapat dicari dengan cakupan izin yang sesuai.
- Penghapusan lunak menyembunyikan memori dari pencarian aktif sambil mempertahankan riwayat revisi.

## Jaringan dan autentikasi

- Core dan Runtime bind ke `127.0.0.1` secara default.
- Reverse proxy publik dan terminasi TLS belum disiapkan. Jangan mengekspos layanan pengembangan langsung ke internet.
- Rute pemilik `/api/v1`, kecuali endpoint autentikasi/bootstrap yang ditentukan, memerlukan cookie sesi HttpOnly SameSite=Lax atau Bearer token.
- Endpoint internal Core dan Runtime `/v1/*` memerlukan `X-Internal-Service-Token` dan gagal tertutup jika token kosong/tidak valid.
- PIN di-hash dengan Argon2id. Kebijakan implementasi mencakup lockout setelah lima kegagalan selama 30 menit dan masa berlaku PIN satu tahun.
- `/healthz` dan `/readyz` tidak memerlukan autentikasi dan tidak boleh mengembalikan rincian koneksi/kredensial.

## Logging dan error

- Go memakai log JSON `log/slog`; Python memakai formatter JSON.
- Redaksi Python mencakup kunci sensitif seperti authorization, token, secret, password, pin, api_key, cookie, dan credential termasuk pada struktur bersarang.
- Hindari body permintaan, kredensial, token, dan URL koneksi lengkap di log.
- Error readiness hanya menyampaikan status generik; jangan sertakan `FALA_DATABASE_URL`.

## Dependensi dan perilaku otomatis

- Gunakan pnpm untuk JavaScript/TypeScript serta uv dan lockfile untuk Python.
- Pertahankan `pnpm-lock.yaml`, `uv.lock`, dan `go.sum`; tinjau perubahan dependensi.
- CI/CD, deployment otomatis, dan pemindaian rahasia otomatis belum menjadi bagian fondasi ini.
- Interaksi proaktif wajib mengikuti izin, jam tenang, cooldown, dan batas frekuensi.
- Jangan menambahkan pemantauan tersembunyi, pengumpulan data tanpa izin, atau eksekusi otonom tanpa batas.
- Handler tugas harus terdaftar, memiliki timeout, mendukung pembatalan, dan tidak dapat memperluas izin sendiri.
