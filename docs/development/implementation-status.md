# Status Implementasi FALA

**Tanggal pembaruan:** 29 Desember 2026  
**Branch audit/perbaikan:** `fix/security-memory-auth-docs-id`

Dokumen ini memisahkan fitur yang sudah ada, bagian yang baru berupa fondasi, dan validasi yang belum dilakukan. Status di bawah tidak boleh ditafsirkan sebagai kesiapan produksi.

## Ringkasan

Fondasi FALA sudah memiliki Go Core Modular Monolith, Python AI Runtime, Vue Dashboard, PostgreSQL adapter/migrasi, autentikasi pemilik, percakapan, memori permanen, kepribadian, perilaku, routing penyedia AI, dan antrean tugas latar belakang.

**Status keseluruhan: fondasi berjalan, belum lengkap, dan belum siap produksi.**

## Yang sudah diimplementasikan

### Go Core

- Modular Monolith dengan modul autentikasi, percakapan, memori, kepribadian, perilaku, orkestrasi, tugas, dan audit.
- Core menjadi satu-satunya pemilik koneksi PostgreSQL dan migrasi.
- API pemilik dengan PIN Argon2id, sesi persisten, masa berlaku PIN, serta pembatasan percobaan login.
- Kebijakan penyedia/model AI, klien internal Runtime, pencatatan tugas AI, dan percobaan penyedia.
- Mesin memori permanen dengan revisi, relasi, deduplikasi, masa kedaluwarsa, persetujuan, dan penghapusan lunak.
- Profil kepribadian adaptif dengan identitas inti tetap.
- Profil perilaku, jam tenang, cooldown, batas proaktif harian, dan evaluasi pemicu.
- Antrean tugas persisten dengan handler terdaftar, percobaan ulang, permintaan pembatalan, serta peristiwa siklus hidup.

### Python AI Runtime

- FastAPI Runtime terpisah dengan autentikasi layanan internal.
- Provider `echo` dan `openai_compatible`, pemilihan rute, timeout, percobaan ulang terbatas, fallback, dan normalisasi kesalahan.
- Pemrosesan konteks kepribadian/perilaku serta usulan kandidat memori.
- Tidak memiliki akses langsung ke PostgreSQL; keputusan penyimpanan memori berada di Core.
- Logging JSON dengan penyamaran data sensitif.

### Dashboard

- Vue 3 + Vite + TypeScript + Tailwind CSS.
- Mengakses Core melalui `/api/v1`; Vite meneruskan `/api` ke Core selama pengembangan lokal.
- Halaman autentikasi/setup, overview, percakapan/chat, memori, kepribadian, perilaku, penyedia, tugas, dan sistem/audit.
- Cookie sesi tetap dikelola backend sebagai cookie HttpOnly.

## Temuan perbaikan prioritas tinggi

### Memori sensitif

Sebelum perbaikan, layanan memungkinkan kombinasi `sensitivity=sensitive` dan `permission_scope=owner_only`. Pengambilan konteks biasa hanya mengecualikan scope `restricted`, sehingga baris lama dengan kombinasi yang tidak konsisten dapat ikut masuk ke hasil pencarian normal.

Perbaikan pada branch ini:
- Semua pembuatan dan perubahan memori dengan sensitivitas `sensitive` dipaksa menggunakan scope `restricted`, termasuk jika permintaan secara eksplisit mencoba mengirim `owner_only`.
- Jalur pencarian menambahkan pemeriksaan sensitivitas sebagai pertahanan tambahan terhadap data lama yang tidak konsisten.
- Pengujian unit ditambahkan untuk pembuatan, perubahan, dan data lama yang memiliki scope tidak konsisten.

### Autentikasi PIN pemilik

Sebelum perbaikan, pemeriksaan setup dan penyimpanan kredensial terpisah, sehingga dua permintaan setup yang berjalan bersamaan dapat berlomba. Pencatatan kegagalan login juga menggunakan nilai penghitung yang dibaca sebelumnya, dan beberapa kesalahan penyimpanan diabaikan.

Perbaikan pada branch ini:
- Migrasi `000005_owner_credentials_singleton` menambahkan indeks unik agar basis data hanya menerima satu baris kredensial pemilik. Migrasi sengaja gagal jika sudah ada lebih dari satu baris; tidak ada kredensial yang dihapus otomatis.
- Pelanggaran indeks unik dipetakan ke `ErrAlreadyConfigured`.
- Penghitung kegagalan diperbarui secara atomik di PostgreSQL; adapter memori juga menaikkan penghitung di dalam mutex.
- Kegagalan penyimpanan penghitung dan reset lockout sekarang dikembalikan sebagai kesalahan, bukan diabaikan.
- Pengujian konkurensi adapter memori ditambahkan.

## Pekerjaan yang belum selesai atau perlu tindak lanjut

### Tugas latar belakang

- `FALA_TASK_TIMEOUT_SECONDS` sudah dibaca oleh konfigurasi, tetapi sebelumnya belum diterapkan ke service tugas saat Core dibuat. Perlu dipastikan wiring-nya sudah diperbaiki sebelum mengandalkan nilai khusus di lingkungan.
- Pemulihan tugas berstatus `running` setelah proses mati tersedia sebagai metode, tetapi pemanggilan saat startup belum terbukti.
- Pembatalan saat ini berupa permintaan pembatalan; handler yang sedang berjalan tidak selalu dihentikan seketika.
- Loop worker sebelumnya mengabaikan error pemrosesan. Perlu logging dan observabilitas agar kegagalan tidak hilang diam-diam.

### Keamanan dan integrasi

- `FALA_COOKIE_SECURE` memiliki default lokal `false`; validasi wajib untuk deployment HTTPS/produksi belum diterapkan.
- Sumber kebijakan penyedia dapat berasal dari Core atau fallback konfigurasi lingkungan Runtime. Sumber kebenaran dan status konfigurasi efektif perlu dibuat jelas.
- Pemeriksaan readiness memastikan konektivitas basis data, tetapi belum membuktikan semua migrasi/skema yang dibutuhkan telah diterapkan.
- Pengujian PostgreSQL langsung belum dijalankan pada audit sebelumnya karena kredensial basis data pengujian tidak tersedia.
- Panggilan langsung ke penyedia LLM eksternal belum dijalankan tanpa endpoint dan kredensial operator.

### Fitur produk yang belum tersedia

- Scheduler otomatis dan mekanisme pengiriman pesan proaktif keluar.
- Adapter WhatsApp, Telegram, dan Discord.
- Pengelola agen, registri agen, sub-agen, serta model izin antaragen.
- Registri skill/plugin dan integrasi agen eksternal seperti OpenCode.
- Pipeline unggah, penyimpanan, dan pemrosesan gambar, dokumen, serta media lainnya.
- Pengujian browser end-to-end Dashboard.
- CI GitHub Actions dan otomasi deployment.

## Status validasi

Hasil validasi yang tercatat dari pekerjaan sebelumnya (bukan pengujian ulang pada branch perbaikan ini):

| Area | Hasil yang pernah dilaporkan | Catatan |
|---|---|---|
| Go | `gofmt`, `go vet`, `go test`, `go build` lulus | Perlu dijalankan ulang setelah perubahan |
| Python | 66 lulus, 1 dilewati; Ruff dan `uv lock --check` lulus | Pengujian smoke langsung dilewati |
| Dashboard | Type-check, lint, build lulus | Belum membuktikan E2E browser |
| Core–Runtime E2E | Lulus dengan proses Python Runtime sungguhan | Core menggunakan repositori dalam memori |
| PostgreSQL integration | Harness tersedia dan dapat dikompilasi | Eksekusi langsung belum dilakukan |
| Provider live smoke | Tes tersedia | Belum dijalankan dengan endpoint/kunci operator |

## Urutan pekerjaan berikutnya

1. Jalankan ulang seluruh tes Go, Python, dan Dashboard setelah perbaikan keamanan.
2. Jalankan pengujian integrasi dengan PostgreSQL khusus pengujian, termasuk migrasi baru dan konkurensi autentikasi.
3. Selesaikan wiring timeout, pemulihan tugas saat startup, pembatalan handler, dan logging error worker.
4. Tegakkan konfigurasi cookie aman untuk lingkungan non-lokal.
5. Tegaskan sumber kebijakan penyedia dan validasi skema pada readiness.
6. Bangun scheduler serta jalur pengiriman proaktif.
7. Bangun sistem agen/skill/plugin, pipeline media, dan adapter platform.
8. Tambahkan pengujian browser Dashboard, CI, dan otomasi deployment.

Jangan menyatakan FALA siap produksi sebelum pekerjaan keamanan, pengujian PostgreSQL langsung, pengujian browser, dan prosedur deployment telah tervalidasi.
