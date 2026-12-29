# Tahap 4 — Arsitektur Domain dan Data

**Status:** Referensi arsitektur domain. Model logis di bawah membedakan persistensi yang sudah diterapkan dari entitas konseptual yang mungkin diperkenalkan nanti. Dokumen ini bukan spesifikasi migrasi basis data.

## 1. Prinsip kepemilikan

- PostgreSQL merupakan penyimpanan persisten FALA.
- Hanya Go Core yang memiliki koneksi basis data, migrasi, transaksi, dan repository.
- Python Runtime boleh mengembalikan hasil inferensi dan kandidat memori, tetapi tidak boleh menyimpan state domain.
- Dashboard dan adapter platform mendatang menggunakan API Core; keduanya tidak mengakses tabel secara langsung.
- Modul domain memiliki catatan dan antarmuka repository masing-masing. Alur lintas domain dikoordinasikan oleh layanan aplikasi Core.

## 2. Batas domain

| Domain | Tanggung jawab | Catatan logis |
|---|---|---|
| Pemilik dan autentikasi | Identitas pemilik tunggal, siklus PIN, sesi, penguncian | profil pemilik, kredensial pemilik, sesi autentikasi, peristiwa autentikasi |
| Percakapan | Rangkaian dialog dan pesan berurutan | percakapan, pesan, lampiran |
| Orkestrasi AI | Kebijakan penyedia, routing, pelacakan eksekusi | penyedia, model, tugas AI, percobaan eksekusi |
| Memori permanen | Fakta/preferensi jangka panjang, provenance, scope, revisi | memori, sumber memori, relasi, revisi |
| Kepribadian | Identitas tetap dan profil adaptif terkendali | profil kepribadian, versi |
| Perilaku companion | Izin, mode perilaku, pemicu/pengiriman proaktif | profil perilaku, aturan, versi, pemicu, peristiwa, pengiriman |
| Tugas latar belakang | Eksekusi tugas terdaftar dan siklus hidup | tugas latar belakang, peristiwa tugas |
| Audit dan pengaturan | Jejak keamanan/audit dan pengaturan pemilik | peristiwa audit, pengaturan sistem |

Nama tabel pada tabel ini adalah label konseptual. Gunakan berkas migrasi dan kode repository aktual untuk mengetahui tabel fisik yang benar-benar tersedia pada revisi tertentu.

## 3. Entitas inti dan relasi

### Pemilik dan autentikasi

- Satu profil pemilik mewakili pemilik instalasi.
- Kredensial pemilik dipisahkan dari profil agar materi autentikasi dapat dirotasi tanpa menulis ulang data identitas.
- Sesi mewakili akses pemilik yang terautentikasi dan memiliki aturan kedaluwarsa/pencabutan eksplisit.
- Peristiwa autentikasi mencatat hasil terkait keamanan, misalnya lockout dan siklus hidup sesi.

Relasi konseptual: satu pemilik memiliki riwayat kredensial dan beberapa sesi; sesi dapat menghasilkan peristiwa audit/autentikasi.

### Percakapan

- Satu percakapan dimiliki oleh pemilik dan berisi pesan berurutan.
- Setiap pesan memiliki peran, konten, waktu, dan metadata eksekusi opsional.
- Penghapusan percakapan harus menjaga integritas referensial; pesan anak tidak boleh tertinggal tanpa induk.
- Lampiran adalah entitas ekstensi/mendatang dan sebelum diimplementasikan harus memiliki kepemilikan, tipe, referensi penyimpanan, batas ukuran, serta kebijakan retensi yang eksplisit.

Relasi konseptual: pemilik 1:N percakapan; percakapan 1:N pesan; pesan 1:N lampiran (jika persistensi lampiran sudah diterapkan).

### Orkestrasi AI

- Konfigurasi penyedia hanya menyimpan metadata non-rahasia dan referensi nama variabel lingkungan untuk rahasia.
- Pemilihan model dikendalikan kebijakan; penyedia nonaktif tidak boleh dipilih oleh routing.
- Setiap tugas AI mewakili satu operasi logis; percobaan eksekusi mewakili percobaan pada penyedia/model dan hasil fallback.
- Kunci API penyedia tetap berada di konfigurasi lingkungan Runtime dan tidak pernah disimpan sebagai catatan penyedia di Core.

Relasi konseptual: penyedia 1:N model; alur percakapan/pesan dapat membuat tugas AI; tugas 1:N percobaan eksekusi.

### Memori permanen

- Memori merupakan kandidat jangka panjang yang diterima oleh kebijakan Core.
- Catatan memori mencakup kategori, konten, keyakinan/kepentingan, sensitivitas, scope izin, status, dan timestamp siklus hidup sesuai skema saat ini.
- Provenance/sumber menjelaskan asal memori.
- Revisi mempertahankan perubahan dari waktu ke waktu; relasi menghubungkan memori yang saling terkait secara semantik.
- Persetujuan tertunda adalah status siklus hidup, bukan batas kepercayaan terpisah. Catatan tertunda tidak boleh tersedia untuk pencarian biasa.
- Penghapusan lunak menyembunyikan catatan dari pengambilan konteks aktif sambil mempertahankan riwayat.

Relasi konseptual: memori 1:N revisi; memori N:M relasi memori; memori 1:N sumber. Kardinalitas relasi dan foreign key yang tepat ditentukan oleh migrasi.

### Kepribadian dan perilaku

- Identitas inti tetap terpisah dari nilai kepribadian adaptif.
- Profil dan versi kepribadian menyimpan sifat adaptif yang disetujui serta riwayatnya.
- Profil dan versi perilaku menyimpan mode interaksi serta izin proaktif.
- Pemicu proaktif dievaluasi berdasarkan kemampuan eksplisit, jam tenang, cooldown, dan batas frekuensi; peristiwa serta pengiriman mencatat hasil siklus hidup.
- Kepribadian mengatur cara Fala mengekspresikan diri; perilaku mengatur kapan dan bagaimana Fala boleh memulai atau melanjutkan interaksi. Kedua domain ini tidak boleh digabungkan.

### Tugas latar belakang dan audit

- Tugas latar belakang hanya diterima untuk tipe handler yang sudah terdaftar.
- Peristiwa tugas mencatat perubahan status, percobaan ulang, pembatalan, serta keberhasilan/kegagalan.
- Peristiwa audit menangkap tindakan sensitif keamanan dan tindakan yang relevan bagi pemilik tanpa menyimpan rahasia atau konten pesan yang tidak diperlukan.

## 4. Model data logis

Nama berikut merupakan inventaris konseptual, bukan jaminan bahwa setiap item sudah memiliki tabel fisik:

```text
owner_profile
  ├── owner_credentials
  ├── auth_sessions
  └── auth_events

owner_profile
  └── conversations
        └── messages
              └── message_attachments (mendatang/opsional)

AI providers
  └── provider_models
        └── AI execution policy
              └── ai_tasks
                    └── ai_execution_attempts

memories
  ├── memory_sources
  ├── memory_revisions
  └── memory_relations

personality_profiles
  └── personality_versions

behavior_profiles
  ├── behavior_versions
  ├── behavior_rules
  └── proactive_triggers
        └── proactive_events
              └── proactive_deliveries

background_tasks
  └── background_task_events

system_settings
audit_events
```

## 5. Aturan persistensi dan integritas

- Gunakan foreign key untuk catatan anak yang dimiliki domain dan tentukan perilaku penghapusannya secara sengaja.
- Gunakan transaksi ketika satu operasi domain mengubah beberapa catatan yang saling terkait.
- Tegakkan keunikan dan deduplikasi di basis data jika konkurensi dapat melanggar pemeriksaan yang hanya dilakukan di aplikasi.
- Pisahkan revisi/riwayat dari proyeksi aktif saat auditabilitas diperlukan.
- Gunakan field status dan timestamp eksplisit untuk transisi siklus hidup.
- Jangan menyimpan rahasia di catatan penyedia, memori, payload tugas, peristiwa audit, atau log.
- Gunakan indeks yang sesuai dengan pencarian berdasarkan pemilik, filter siklus hidup, pengurutan, dan pengambilan konteks.
- Perlakukan migrasi yang sudah diterapkan sebagai tidak boleh diubah: tambahkan migrasi bernomor baru.

## 6. Implementasi saat ini dibanding konsep mendatang

Persistensi yang benar-benar diterapkan ditentukan oleh:
- `apps/core/migrations/*.sql`
- `apps/core/internal/modules/*/postgres.go`
- Layanan domain dan pengujian integrasi di bawah `apps/core/internal/modules` serta `apps/core/internal/integration`

Entitas konseptual atau mendatang pada dokumen ini antara lain lampiran pesan dan tabel terpisah yang dinormalisasi untuk penyedia/model, peristiwa autentikasi, versi kepribadian, aturan perilaku, pengiriman proaktif, atau pengaturan jika belum tersedia dalam migrasi saat ini. Jangan membuatnya hanya karena tercantum di referensi ini.

## 7. Alur perubahan skema

1. Pastikan pemilik domain dan kebutuhan siklus hidup data.
2. Periksa migrasi serta implementasi repository yang ada sebelum merancang tabel baru.
3. Tambahkan pasangan migrasi naik/turun bernomor baru; jangan mengubah migrasi yang sudah diterapkan.
4. Perbarui repository, service, kontrak API, dan pengujian pemilik domain dalam perubahan yang sama.
5. Validasi migrasi maju dan rollback pada basis data pengembangan/pengujian terisolasi ketika kredensial tersedia.
6. Perbarui dokumen ini hanya jika model logis atau batas kepemilikan berubah.
