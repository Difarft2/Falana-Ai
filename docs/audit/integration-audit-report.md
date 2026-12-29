# Laporan Audit Integrasi dan Keamanan FALA

**Tanggal:** 29 Desember 2026  
**Branch sumber audit:** `develop`  
**Branch perbaikan:** `fix/security-memory-auth-docs-id`  
**Cakupan:** migrasi dan adapter PostgreSQL, integrasi penyedia AI, kualitas memori permanen, autentikasi pemilik, dan batas keamanan.

> Laporan ini memperbarui temuan audit sebelumnya. Temuan yang sudah diperbaiki pada branch perbaikan tetap dibedakan dari hal yang belum diverifikasi melalui pengujian langsung.

## 1. Skema PostgreSQL dan adapter

- Migrasi SQL berada di `apps/core/migrations/` dan menggunakan pasangan berkas naik/turun.
- Migrasi `000002` menjadi dasar percakapan dan pesan.
- Migrasi `000003` menambahkan kredensial/sesi pemilik, kebijakan penyedia, tugas AI, memori/revisi/relasi, kepribadian/perilaku, tugas latar belakang, dan audit.
- Migrasi `000004` menambahkan indeks unik parsial untuk mencegah konten memori aktif/tertunda yang sama.
- Branch perbaikan menambahkan migrasi `000005_owner_credentials_singleton` untuk memastikan hanya ada satu baris kredensial pemilik.
- Core tetap menjadi satu-satunya pemilik akses PostgreSQL; Python Runtime tidak memiliki driver PostgreSQL.
- Adapter menggunakan antarmuka repository dengan implementasi PostgreSQL dan memori.
- Pengujian integrasi menggunakan tag `integration` dan `FALA_TEST_DATABASE_URL`; setiap pengujian memakai skema terisolasi.

## 2. Integrasi penyedia AI

- Runtime menyediakan provider `echo` dan `openai_compatible`.
- Penyedia kompatibel OpenAI mendukung autentikasi bearer melalui variabel lingkungan, normalisasi permintaan/respons, parsing teks atau content parts, dan normalisasi penggunaan token.
- Permintaan dibatasi timeout dan percobaan ulang per target. Respons `Retry-After` dibaca dan dibatasi oleh konfigurasi.
- Kegagalan yang dapat dicoba ulang mencakup timeout, gangguan transport, HTTP 408, 429, dan 5xx. Kesalahan autentikasi dan mayoritas 4xx tidak dicoba ulang.
- Pesan kesalahan dinormalisasi dan disanitasi; isi respons upstream maupun kredensial tidak boleh bocor ke log.
- Validasi kebijakan Go dan Python membatasi `api_key_env` ke pola `FALA_PROVIDER_...`, menolak field rahasia literal, dan menolak URL dasar yang mengandung kredensial, query, atau fragment.
- Terdapat pengujian transport tiruan dan smoke test langsung opsional. Smoke test langsung belum dijalankan tanpa konfigurasi operator.

## 3. Kualitas dan keamanan memori

- Runtime hanya mengusulkan kandidat; Runtime tidak menyimpan memori.
- Core menerapkan pemeriksaan kategori, panjang, rahasia, keyakinan, batas penyimpanan per giliran, deduplikasi, dan provenance.
- Kandidat sensitif/terbatas yang diekstrak tanpa permintaan eksplisit tetap berstatus `pending` sampai pemilik menyetujui.
- Memori sensitif harus selalu menggunakan `permission_scope=restricted`. Branch perbaikan menegakkan aturan ini pada operasi buat dan ubah.
- Pencarian normal juga mengecualikan baris dengan `sensitivity=sensitive`, sebagai pertahanan tambahan untuk data lama yang scope-nya tidak konsisten.
- Pengambilan scope terbatas hanya tersedia ketika pemanggil secara eksplisit meminta `IncludeRestricted`; endpoint tersebut tetap berada dalam batas autentikasi pemilik.
- Perubahan, persetujuan, dan penolakan membuat revisi. Penghapusan bersifat lunak dan mempertahankan riwayat.
- Tes unit tambahan pada branch perbaikan mencakup pembuatan dan perubahan memori sensitif, serta data lama dengan scope tidak konsisten.

## 4. Autentikasi pemilik dan batas keamanan

Temuan awal:
- Pemeriksaan jumlah kredensial sebelum insert tidak menjamin singleton ketika setup berjalan bersamaan.
- Penghitung kegagalan login dapat kehilangan increment akibat pola baca-lalu-tulis.
- Kesalahan penyimpanan kegagalan dan reset lockout sebelumnya diabaikan.

Perbaikan pada branch ini:
- Indeks unik PostgreSQL pada ekspresi konstan membatasi tabel kredensial menjadi satu baris. Jika data lama berisi beberapa baris, migrasi gagal dengan aman dan meminta penanganan manual; tidak ada baris yang dihapus otomatis.
- Pelanggaran unik dipetakan ke `ErrAlreadyConfigured`.
- Update kegagalan login dilakukan sebagai increment atomik di basis data. Adapter memori melakukan operasi di bawah mutex.
- Kesalahan persistensi kegagalan dan reset lockout sekarang menggagalkan proses login secara tertutup (fail-closed).
- Tes unit konkurensi ditambahkan untuk adapter memori. Pengujian konkurensi PostgreSQL tetap memerlukan basis data pengujian langsung.

Batas keamanan lain:
- Sesi pemilik disimpan sebagai hash token dan cookie browser menggunakan HttpOnly serta SameSite=Lax.
- Endpoint internal Core/Runtime menggunakan `X-Internal-Service-Token` dengan pemeriksaan konstan dan fail-closed saat token kosong.
- Log Python menyamarkan kunci dan teks sensitif secara rekursif.
- Pengaturan `FALA_COOKIE_SECURE` masih perlu divalidasi secara wajib pada lingkungan produksi/HTTPS sebelum deployment eksternal.
- Pemeriksaan readiness koneksi belum membuktikan bahwa seluruh migrasi yang diperlukan sudah diterapkan.

## 5. Hasil integrasi Dashboard dan Runtime

- Dashboard memakai API same-origin `/api/v1`; Vite meneruskan `/api` ke Go Core saat pengembangan.
- Rute autentikasi/setup, percakapan, memori, kepribadian, perilaku, penyedia, tugas, serta sistem/audit tersedia pada API Core dan dipakai oleh halaman Dashboard.
- Core mengirim permintaan AI ke Python Runtime melalui HTTP internal dengan token layanan.
- Pengujian E2E yang pernah dilaporkan menjalankan proses Python Runtime sungguhan, tetapi menggunakan repository Core dalam memori.
- Pengujian browser Dashboard belum ditemukan. Karena itu, integrasi API tidak boleh disebut sebagai bukti bahwa alur browser lengkap telah tervalidasi.

## 6. Kesimpulan

Fondasi integrasi Core–Runtime–Dashboard sudah tersedia pada tingkat kode dan API. Branch perbaikan menutup dua temuan keamanan prioritas tinggi: scope memori sensitif dan konkurensi autentikasi PIN.

FALA belum siap produksi. Validasi PostgreSQL langsung, pengujian browser, konfigurasi cookie produksi, CI, deployment, serta sejumlah fitur produk masih terbuka. Hasil tes sebelumnya tidak dianggap sebagai tes ulang atas perubahan pada branch ini.
