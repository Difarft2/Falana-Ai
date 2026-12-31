# Stage 4 — Arsitektur Domain dan Data

**Status:** Acuan arsitektur domain/data. Model logis memisahkan persistensi yang sudah diterapkan dari konsep yang mungkin ditambahkan kemudian. Dokumen ini bukan spesifikasi migrasi basis data.

## 1. Prinsip kepemilikan

- PostgreSQL adalah penyimpanan persisten FALA.
- Hanya Go Core yang memiliki koneksi basis data, migrasi, transaksi, dan repositori.
- Python Runtime mengembalikan hasil inferensi/kandidat memori, tetapi tidak menyimpan data domain.
- Dashboard dan adaptor platform menggunakan API Core, bukan tabel secara langsung.
- Modul domain memiliki data dan antarmuka repositori sendiri. Alur lintas domain dikoordinasikan layanan aplikasi Core.

## 2. Batas domain

| Domain | Tanggung jawab | Entitas logis |
|---|---|---|
| Pemilik dan autentikasi | Identitas satu pemilik, PIN, sesi, lockout | profil pemilik, kredensial, sesi, peristiwa autentikasi |
| Percakapan | Dialog dan pesan berurutan | percakapan, pesan, lampiran |
| Orkestrasi AI | Kebijakan penyedia, perutean, pelacakan eksekusi | penyedia, model, tugas AI, percobaan |
| Memori permanen | Fakta/preferensi jangka panjang, asal, cakupan, revisi | memori, sumber, relasi, revisi |
| Kepribadian | Identitas tetap dan profil adaptif | profil dan versi kepribadian |
| Perilaku pendamping | Izin, mode, pemicu/pengiriman proaktif | profil, aturan, versi, pemicu, peristiwa |
| Tugas latar belakang | Eksekusi handler terdaftar | tugas dan peristiwa tugas |
| Audit/pengaturan | Jejak audit dan pengaturan pemilik | peristiwa audit, pengaturan |

Nama tersebut adalah label konseptual. Periksa migrasi dan kode repositori untuk memastikan tabel fisik yang tersedia pada revisi tertentu.

## 3. Entitas dan hubungan

### Pemilik dan autentikasi
Satu profil mewakili pemilik instalasi. Kredensial dipisahkan agar dapat dirotasi tanpa mengubah profil. Sesi memiliki masa berlaku dan pencabutan. Peristiwa autentikasi mencatat hasil keamanan seperti lockout dan siklus sesi.

### Percakapan
Percakapan dimiliki pemilik dan berisi pesan berurutan. Pesan memiliki peran, isi, waktu, dan metadata eksekusi opsional. Penghapusan harus menjaga integritas referensi. Lampiran adalah perluasan masa depan yang memerlukan kepemilikan, jenis, referensi penyimpanan, batas ukuran, dan retensi yang jelas.

### Orkestrasi AI
Konfigurasi penyedia hanya menyimpan metadata non-rahasia dan nama variabel environment untuk kunci. Penyedia nonaktif tidak boleh dipilih. Satu tugas AI mewakili operasi logis; percobaan mencatat upaya pada penyedia/model dan hasil fallback. Kunci API tetap berada di environment Runtime.

### Memori permanen
Memori adalah kandidat jangka panjang yang diterima berdasarkan kebijakan Core. Data dapat mencakup kategori, isi, confidence/importance, sensitivitas, cakupan izin, status, dan waktu siklus hidup sesuai skema aktual. Sumber menjelaskan asal memori; revisi mempertahankan riwayat; relasi menghubungkan memori terkait. Status pending tidak boleh tersedia untuk pencarian normal. Penghapusan lunak menyembunyikan catatan dari pencarian aktif.

### Kepribadian dan perilaku
Identitas inti berbeda dari nilai adaptif. Profil/versi kepribadian menyimpan sifat yang disetujui dan riwayatnya. Profil/versi perilaku menyimpan mode interaksi serta izin proaktif. Pemicu dievaluasi berdasarkan kemampuan yang diizinkan, jam tenang, cooldown, dan batas frekuensi.

**Kepribadian mengatur cara Fala mengekspresikan diri. Perilaku mengatur kapan dan bagaimana Fala boleh memulai atau melanjutkan interaksi.** Kedua domain tidak boleh dilebur.

### Tugas dan audit
Tugas hanya diterima untuk jenis handler terdaftar. Peristiwa tugas mencatat status, retry, pembatalan, dan hasil. Audit menangkap tindakan sensitif tanpa menyimpan rahasia atau isi percakapan yang tidak diperlukan.

## 4. Model data logis

Inventaris konseptual, bukan janji bahwa semua item sudah menjadi tabel fisik:

```text
owner_profile
  ├── owner_credentials
  ├── auth_sessions
  └── auth_events

owner_profile -> conversations -> messages -> message_attachments (masa depan)

providers -> provider_models -> ai_tasks -> ai_execution_attempts

memories
  ├── memory_sources
  ├── memory_revisions
  └── memory_relations

personality_profiles -> personality_versions
behavior_profiles -> behavior_versions / behavior_rules / proactive_triggers
background_tasks -> background_task_events
system_settings
audit_events
```

## 5. Aturan integritas

- Gunakan foreign key untuk data anak dan tentukan perilaku penghapusan.
- Gunakan transaksi saat satu operasi mengubah beberapa catatan terkait.
- Tegakkan keunikan di basis data jika konkurensi dapat melewati pemeriksaan aplikasi.
- Pisahkan riwayat/revisi dari tampilan aktif jika auditabilitas dibutuhkan.
- Gunakan status dan waktu eksplisit untuk transisi siklus hidup.
- Jangan simpan rahasia di catatan penyedia, memori, payload tugas, audit, atau log.
- Buat indeks berdasarkan pencarian pemilik, filter siklus hidup, pengurutan, dan retrieval.
- Jangan mengedit migrasi yang telah diterapkan; tambahkan migrasi bernomor baru.

## 6. Implementasi saat ini vs konsep masa depan

Periksa `apps/core/migrations/*.sql`, `apps/core/internal/modules/*/postgres.go`, serta tes domain dan integrasi. Lampiran pesan dan tabel terpisah untuk model/penyedia, peristiwa autentikasi, versi kepribadian, aturan perilaku, pengiriman proaktif, atau pengaturan belum tentu tersedia sebagai tabel fisik. Jangan membuat tabel hanya karena namanya ada di model logis ini.

## 7. Alur perubahan skema

1. Pastikan pemilik domain dan kebutuhan siklus hidup data.
2. Periksa migrasi serta repositori yang sudah ada.
3. Tambahkan pasangan migrasi up/down baru; jangan mengubah migrasi yang telah diterapkan.
4. Perbarui repositori, layanan, kontrak API, dan tes dalam satu perubahan.
5. Validasi migrasi maju dan rollback terhadap basis data pengujian terisolasi jika kredensial tersedia.
6. Perbarui dokumen ini jika model logis atau batas kepemilikan berubah.
