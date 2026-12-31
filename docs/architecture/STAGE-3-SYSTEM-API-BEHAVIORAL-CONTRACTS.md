# Stage 3 — Kontrak Sistem, API, dan Perilaku

**Status:** Acuan kontrak arsitektur FALA. Dokumen ini menetapkan tanggung jawab komponen dan perilaku sistem. Detail endpoint, skema request/response, dan implementasi teknis mengikuti kode sumber serta pengujian.

## 1. Batas sistem

Go Core adalah satu-satunya otoritas kebijakan utama FALA.

| Komponen | Tanggung jawab | Tidak boleh menjadi pemilik |
|---|---|---|
| Go Core | Autentikasi pemilik, otorisasi, kebijakan domain, orkestrasi, data persisten, siklus tugas, audit | Implementasi inferensi khusus model |
| Python AI Runtime | Penyusunan prompt/konteks, adaptor penyedia, inferensi, normalisasi respons, ekstraksi kandidat | Otoritas autentikasi pemilik, PostgreSQL, keputusan memori permanen |
| Dashboard | Tampilan, formulir, navigasi, pemanggilan API | Otorisasi, kebijakan domain, akses basis data langsung |
| Adaptor platform mendatang | Penerjemahan pesan/peristiwa khusus platform | Penyimpanan identitas/memori terpisah |

Semua antarmuka harus menggunakan identitas pemilik, percakapan, memori, kepribadian, dan perilaku yang sama melalui Core.

## 2. Kontrak Core ke Runtime

- Core memulai permintaan ke Runtime melalui HTTP internal.
- Panggilan internal membawa token autentikasi layanan dan metadata korelasi.
- Runtime menolak panggilan jika token internal kosong atau tidak valid.
- Core hanya mengirim kebijakan penyedia non-rahasia: nama/jenis, base URL, nama variabel environment kunci, daftar model, status aktif, dan prioritas.
- Nilai kredensial, PIN, cookie sesi, URL basis data, dan field rahasia tidak boleh dikirim.
- Runtime mengambil kunci API dari environment miliknya. Nama `api_key_env` divalidasi oleh kedua layanan.
- Retry, timeout, dan fallback harus dibatasi. Error penyedia dinormalisasi dan disanitasi.

## 3. Autentikasi dan otorisasi pemilik

- Setup pemilik pertama adalah bootstrap terkendali; tidak ada pendaftaran publik multiakun.
- Kredensial disimpan sebagai hash Argon2id, bukan teks biasa.
- Kegagalan autentikasi memiliki batas percobaan dan lockout sementara.
- API khusus pemilik memerlukan sesi valid, kecuali rute setup/status/login/logout dan health yang secara eksplisit dibuka router.
- Autentikasi internal terpisah dari autentikasi pemilik. Token internal tidak memberi hak pemilik.
- Penjaga rute dashboard hanya membantu navigasi; Core tetap otoritatif.

## 4. Kontrak percakapan dan memori

- Pesan percakapan adalah catatan dialog, bukan memori permanen.
- Runtime boleh mengusulkan kandidat memori, tetapi Core memutuskan penyimpanan, penolakan, cakupan, persetujuan, kedaluwarsa, dan penghapusan.
- Kandidat yang menyerupai rahasia ditolak. Kandidat sementara, berkeyakinan rendah, atau berbentuk pertanyaan tidak otomatis menjadi fakta jangka panjang.
- Kandidat sensitif/terbatas yang diekstrak implisit berstatus `pending` dan tidak tersedia untuk pencarian normal sampai disetujui.
- Memori terbatas hanya dapat diambil melalui cakupan izin yang sesuai.
- Penghapusan lunak menghilangkan memori dari daftar/pencarian aktif sambil mempertahankan riwayat revisi.
- Deduplikasi harus melindungi catatan aktif dan pending, termasuk pada operasi bersamaan.

## 5. Kepribadian dan perilaku pendamping

- Identitas inti Fala tetap dan tidak dapat diubah melalui pembaruan profil biasa.
- Kepribadian adaptif mengatur sifat yang disetujui (misalnya kehangatan, humor, ekspresi, gaya interaksi) dalam rentang tervalidasi.
- Profil perilaku dan aturan proaktif terpisah dari sifat kepribadian.
- Inisiatif proaktif, pendampingan aktivitas, saran kontekstual, tindak lanjut proyek, dan kesinambungan interaksi hanya melalui sinyal/integrasi yang dikonfigurasi eksplisit.
- Jam tenang, cooldown, batas frekuensi, izin kemampuan, dan kendali pemilik ditegakkan Core, bukan hanya ditulis dalam prompt.
- Pemantauan tersembunyi, pengamatan tanpa izin, dan tindakan otonom tanpa batas tidak diperbolehkan.

## 6. Tugas latar belakang

- Jenis tugas harus terdaftar bersama handler Core sebelum dijadwalkan/dijalankan.
- Tugas memiliki status dan peristiwa siklus hidup eksplisit.
- Eksekusi dibatasi timeout; retry, backoff, dan pembatalan dapat diamati.
- Pembatalan dilakukan kooperatif dan sumbernya dicatat.
- Handler tidak boleh memperluas izin atau membuat jenis tugas arbitrer.

## 7. Batas API dashboard

- Dashboard menggunakan API Core dan autentikasi pemilik.
- Dashboard tidak mengakses PostgreSQL atau melewati kebijakan Core dengan memanggil Runtime langsung.
- Tipe API dashboard harus mencerminkan kontrak Core aktual.
- Penjaga rute klien bukan pengganti otorisasi server.
- Dokumentasi API mengikuti [Baseline Keamanan](../security/security-baseline.md).

## 8. Logging dan error

- Core dan Runtime menggunakan log terstruktur.
- Jangan mencatat PIN, token, kunci penyedia, cookie, URL basis data, body permintaan mentah, atau respons upstream yang belum disanitasi.
- Permintaan internal dan siklus tugas memiliki ID korelasi tanpa mengekspos rahasia.
- Error publik harus berguna tanpa membocorkan stack trace, kredensial, topologi internal, atau rincian koneksi.

## 9. Perubahan kontrak

- Perubahan kontrak memperbarui handler Core, skema Runtime, tipe API dashboard, tes, dan dokumentasi bersama-sama.
- Utamakan perubahan aditif yang kompatibel.
- Perubahan yang memutus kompatibilitas memerlukan rencana migrasi dan pembaruan seluruh pemanggil.
- Jangan membuat layanan/adaptor platform baru hanya karena perubahan kontrak tanpa persetujuan.

## 10. Sumber kebenaran

Dokumen ini adalah kontrak tingkat sistem. Jalur endpoint, skema, migrasi, feature flag, dan nilai konfigurasi aktual ditentukan implementasi serta tes. Jika ada ketidaksesuaian, periksa kode dan tes, perbarui dokumen, dan catat keputusan yang belum selesai. Jangan menebak.
