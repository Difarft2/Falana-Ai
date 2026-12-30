# Laporan Audit Integrasi dan Keamanan FALA

- **Tanggal pemeriksaan:** 29 Desember 2026
- **Cabang saat audit:** `feature/initial-local-foundation`
- **Ruang lingkup:** migrasi/adaptor PostgreSQL, integrasi penyedia model, kualitas memori permanen, dan batas keamanan penyedia/memori.

> Ini adalah catatan audit pada tanggal tersebut. Gunakan [Status Implementasi](../development/implementation-status.md) untuk ringkasan status terkini. Laporan ini menggantikan audit fondasi lebih lama yang masih menjelaskan mekanisme scaffold yang telah berubah.

## 1. Skema PostgreSQL dan repositori

- Migrasi SQL bernomor berada di `apps/core/migrations/`.
- `000002_init` menjadi dasar percakapan/pesan.
- `000003_phase2_7_platform` mencakup kredensial/sesi pemilik, kebijakan penyedia, tugas AI/percobaan, memori/revisi/relasi, kepribadian/perilaku, tugas latar belakang/peristiwa, dan audit.
- `000004_memory_active_unique` menambahkan indeks unik parsial untuk konten ternormalisasi pada memori aktif dan pending.
- Core satu-satunya pemilik PostgreSQL; Python Runtime tidak memiliki driver PostgreSQL.
- Repositori menggunakan antarmuka dengan adaptor in-memory dan PostgreSQL. Perubahan memori dan revisinya dilakukan dalam transaksi.
- Tes integrasi memakai build tag `integration` dan `FALA_TEST_DATABASE_URL`, dengan skema terisolasi per tes. Cakupan meliputi persistensi restart, rollback, konkurensi duplikasi/claim, dan siklus autentikasi. Eksekusi PostgreSQL langsung belum dilakukan saat audit karena kredensial tidak tersedia.

## 2. Integrasi penyedia model

- `openai_compatible` mendukung bearer auth dari environment, normalisasi payload, parsing teks/content-part, dan normalisasi usage.
- Permintaan memiliki timeout dan retry terbatas. Status 429 menghormati `Retry-After` dengan batas konfigurasi.
- Kegagalan yang dapat dicoba ulang: 408, 429, 5xx, transport/timeout, serta respons malformed/kosong. Error 401/403, 4xx lain, dan konfigurasi/kredensial yang hilang tidak dicoba ulang.
- Error dinormalisasi menjadi kode `ProviderError` yang disanitasi. Fallback menuju penyedia/model aktif berikutnya dan mencatat metadata percobaan.
- Validasi Go/Python membatasi `api_key_env` pada `^FALA_PROVIDER_[A-Z0-9_]{1,48}$`, menolak field rahasia literal dan kredensial/query/fragment di `base_url`, serta mengecualikan penyedia nonaktif.
- Tes transport tiruan mencakup sukses, auth/4xx/5xx/timeout/network error, Retry-After, respons malformed/kosong, fallback, dan penolakan field rahasia. Uji live bersifat opt-in.

## 3. Kualitas memori

- Ekstraksi Runtime mengusulkan permintaan ingat eksplisit atau pola jangka panjang berkeyakinan tinggi. Rahasia, pertanyaan, dan pernyataan sementara disaring.
- Core memutuskan penyimpanan melalui pemeriksaan kategori, panjang, rahasia, confidence, batas tiga memori per giliran, deduplikasi aktif/pending, dan tautan sumber.
- Konten sensitif ditandai `sensitive` dan `restricted`. Ekstraksi implisit sensitif/terbatas menunggu persetujuan pemilik.
- Memori eksplisit pemilik dapat aktif tetapi tetap terbatas. Revisi dibuat untuk perubahan/persetujuan/penolakan; penghapusan lunak menyembunyikan memori dari pencarian aktif.
- Tes unit mencakup ekstraksi, klasifikasi, penolakan rahasia, persetujuan pending, pencarian terbatas, duplikasi, penghapusan lunak, pencarian kontekstual, dan konsistensi restart.

## 4. Batas keamanan

- Rute API pemilik memerlukan sesi persisten berbasis basis data melalui cookie HttpOnly SameSite=Lax atau Bearer header. Logout mencabut sesi.
- PIN memakai Argon2id, lockout lima kegagalan selama 30 menit, masa berlaku satu tahun, dan status lockout persisten.
- Endpoint internal Core/Runtime memerlukan `X-Internal-Service-Token`, pemeriksaan konstan waktu, dan fail-closed.
- Runtime `/healthz` publik; dokumentasi API dinonaktifkan secara default.
- Operasi memori terlindungi autentikasi pemilik.
- Audit mencatat autentikasi, siklus memori, perubahan penyedia, tindakan percakapan/tugas, dan perubahan penting lain.
- Kedua layanan menghindari pencatatan body permintaan, kredensial, dan URL koneksi. Redaksi Python bekerja rekursif pada struktur bersarang.

## 5. Kesimpulan dan batas audit

Pada saat audit, fitur yang disebut memiliki implementasi, tes unit, dan E2E Runtime nyata. Tes integrasi PostgreSQL tersedia dan dapat dikompilasi, tetapi belum dijalankan terhadap PostgreSQL langsung. Integrasi penyedia eksternal diuji melalui transport tiruan; verifikasi live menunggu endpoint dan kunci dari operator.

Laporan ini bukan sertifikasi keamanan independen dan bukan bukti kesiapan produksi.
