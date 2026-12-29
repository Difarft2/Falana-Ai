# Dasar Keamanan

## Rahasia dan konfigurasi lingkungan

- Jangan pernah melakukan commit terhadap kredensial asli, kunci API, token, kunci privat, kata sandi basis data, PIN atau hash PIN, maupun data pribadi. Repositori ini bersifat publik.
- Konfigurasi lokal disimpan dalam berkas `.env` yang diabaikan Git. Hanya berkas contoh `.env.example` dengan nilai pengganti yang boleh di-commit.
- Konfigurasi Go Core hanya dibaca dari variabel lingkungan proses (`FALA_*)); Core tidak memuat `.env` secara otomatis. Muat berkas lokal ke lingkungan proses atau ekspor variabel secara langsung. Python Runtime membaca variabel `FALA_AI_RUNTIME_*` dan berkas `apps/ai-runtime/.env` yang dimuat oleh `pydantic-settings`; variabel proses memiliki prioritas lebih tinggi. URL koneksi basis data tidak boleh dicetak ke log.
- Gunakan perintah interaktif `\password` di `psql` untuk mengatur kata sandi peran lokal, bukan menuliskannya di riwayat shell atau dokumentasi.
- Anggap rahasia yang bocor sebagai rahasia yang telah dikompromikan dan segera rotasi nilainya.

## Basis data

- PostgreSQL native disediakan oleh pengembang. Repositori tidak memasang PostgreSQL, menginisialisasi klaster, atau mengubah konfigurasi server.
- Hanya `apps/core` yang memiliki koneksi basis data dan menjalankan migrasi. AI Runtime tidak memiliki driver PostgreSQL maupun akses ke basis data.
- Gunakan peran aplikasi khusus non-superuser (contoh nama: `fala_app`) dan basis data khusus (contoh: `fala`). Jangan gunakan superuser `postgres` untuk koneksi aplikasi sehari-hari.
- Migrasi SQL tertanam di aplikasi dan dijalankan secara eksplisit melalui `go run ./cmd/fala-migrate`. Perubahan skema harus berupa pasangan berkas migrasi bernomor naik/turun yang baru; migrasi yang sudah diterapkan tidak boleh diedit.
- Pengujian integrasi PostgreSQL bersifat opsional (`-tags=integration`, `FALA_TEST_DATABASE_URL`) dan mengisolasi setiap pengujian dalam skema unik yang dibuat serta dihapus oleh pengujian tersebut. Gunakan hanya basis data pengembangan/pengujian, bukan produksi.

## Batas kebijakan penyedia dan memori

- Kebijakan penyedia hanya menyimpan metadata non-rahasia. Field rahasia literal seperti `api_key` ditolak oleh validasi permintaan Core dan validasi kebijakan Python.
- `api_key_env` harus cocok dengan pola `^FALA_PROVIDER_[A-Z0-9_]{1,48}$` di Core dan Runtime agar kebijakan tidak dapat mengambil rahasia lain seperti token layanan internal atau URL basis data.
- `base_url` harus berupa URL `http(s)` tanpa kredensial tertanam, query string, atau fragment, dengan panjang maksimum 500 karakter.
- Penyedia yang dinonaktifkan tetap dapat ditampilkan untuk pengelolaan, tetapi tidak boleh dipilih oleh proses routing Core maupun registry Python.
- Pesan kesalahan dan log penyedia harus disanitasi. Isi respons upstream, kunci API, header otorisasi, dan URL koneksi tidak boleh terekspos.
- Rahasia permanen ditolak dari penyimpanan memori. Ekstraksi sensitif atau terbatas yang tidak diminta secara eksplisit harus menunggu persetujuan pemilik dan tetap berstatus tertunda. Memori sensitif wajib selalu menggunakan cakupan `restricted`; pengambilan memori terbatas hanya boleh dilakukan melalui jalur yang secara eksplisit mengizinkannya. Penghapusan lunak menyembunyikan memori dari pengambilan konteks sambil mempertahankan riwayat revisi.

## Default jaringan

- Go Core dan AI Runtime secara default hanya mendengarkan pada `127.0.0.1`.
- Tidak ada reverse proxy, akses publik, atau terminasi TLS yang dikonfigurasi. Jangan membuka layanan pengembangan ini ke internet.
- Rute pemilik di bawah `/api/v1`, selain endpoint autentikasi/bootstrap dan kesehatan yang ditetapkan publik, memerlukan cookie sesi pemilik (`HttpOnly`, `SameSite=Lax`) atau token sesi Bearer.
- Endpoint internal Core dan endpoint Python Runtime `/v1/*` memerlukan `X-Internal-Service-Token` dan menolak permintaan jika token kosong.
- `/healthz` dan `/readyz` tidak memerlukan autentikasi serta tidak boleh mengembalikan detail koneksi atau kredensial.

## Logging dan penanganan kesalahan

- Kedua layanan menghasilkan log terstruktur (Go `log/slog` JSON dan formatter JSON Python).
- Logging terstruktur Python menyamarkan kunci sensitif secara rekursif, termasuk pada mapping dan daftar bertingkat, serta pola teks yang memuat otorisasi, token, rahasia, kata sandi, PIN, kunci API, cookie, dan kredensial.
- Hindari mencatat isi permintaan, kredensial, token, atau string koneksi lengkap.
- Kesalahan readiness hanya mencatat status dan objek kesalahan generik; jangan sertakan `FALA_DATABASE_URL` dalam pesan kesalahan atau log.

## Kebersihan dependensi dan build

- Gunakan pnpm untuk JavaScript/TypeScript dan `uv` beserta lockfile untuk Python.
- Pertahankan lockfile (`pnpm-lock.yaml`, `uv.lock`, `go.sum`) dan tinjau perubahan dependensi. Hindari paket beta/prarilis tanpa alasan yang jelas.
- Berkas `.env`, lingkungan virtual, `node_modules`, keluaran build, log, cache, dan spesifikasi lokal privat harus diabaikan oleh `.gitignore`.
- Otomasi CI/CD, deployment, dan pemindaian rahasia belum menjadi bagian dari fondasi ini; semuanya masih merupakan pekerjaan terbuka.
