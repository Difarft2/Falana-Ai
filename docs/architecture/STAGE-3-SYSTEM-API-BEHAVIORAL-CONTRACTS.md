# Tahap 3 — Kontrak Sistem, API, dan Perilaku

**Status:** Kontrak arsitektur untuk fondasi FALA saat ini. Dokumen ini menjelaskan tanggung jawab komponen dan perilaku yang terlihat dari luar. Detail implementasi dan skema endpoint tetap mengacu pada kode sumber serta tipe API.

## 1. Batas sistem

Go Core merupakan satu-satunya otoritas kebijakan pusat FALA.

| Komponen | Memiliki tanggung jawab | Tidak boleh memiliki tanggung jawab |
|---|---|---|
| Go Core | Autentikasi pemilik, otorisasi, kebijakan domain, orkestrasi, data persisten, siklus hidup tugas, audit | Implementasi inferensi yang khusus untuk model tertentu |
| Python AI Runtime | Penyusunan prompt/konteks, adapter penyedia, inferensi, normalisasi respons, ekstraksi kandidat | Otoritas autentikasi pemilik, PostgreSQL, keputusan memori persisten |
| Dashboard | Presentasi, formulir, navigasi sisi klien, pemanggilan API | Keputusan otorisasi, kebijakan domain, akses basis data langsung |
| Adapter platform mendatang | Penerjemahan pesan/peristiwa khusus platform | Penyimpanan memori atau identitas yang berdiri sendiri |

Semua antarmuka (Dashboard maupun adapter pesan mendatang) harus menggunakan sumber identitas pemilik, percakapan, memori, kepribadian, dan perilaku yang sama melalui Core.

## 2. Kontrak Core ke Runtime

- Core memulai permintaan Runtime melalui endpoint HTTP internal yang dikonfigurasi.
- Panggilan internal membawa token autentikasi layanan dan metadata korelasi permintaan.
- Runtime menolak permintaan jika token internal tidak tersedia atau tidak valid.
- Core mengirim konfigurasi penyedia sebagai kebijakan non-rahasia: nama/jenis penyedia, URL dasar, referensi nama variabel lingkungan untuk kunci, daftar model, status aktif, dan prioritas.
- Kredensial literal, PIN pemilik, cookie sesi, URL basis data, dan field rahasia arbitrer tidak boleh dimasukkan ke payload kebijakan penyedia.
- Runtime mengambil kunci API dari lingkungan prosesnya sendiri. Nama `api_key_env` divalidasi oleh kedua layanan.
- Percobaan ulang, timeout, dan fallback penyedia harus memiliki batas. Kesalahan yang dikembalikan ke Core harus dinormalisasi dan disanitasi; isi respons upstream dan kredensial tidak boleh bocor ke log atau respons yang terlihat pemilik.

## 3. Autentikasi dan otorisasi pemilik

- Setup pemilik pertama adalah operasi bootstrap yang dikendalikan; tidak ada pendaftaran multi-pengguna publik.
- Kredensial pemilik disimpan sebagai hash PIN/kata sandi menggunakan parameter Argon2id yang dikonfigurasi, bukan sebagai teks biasa.
- Penanganan kegagalan autentikasi mencakup batas percobaan dan penguncian sementara.
- API khusus pemilik memerlukan sesi pemilik valid atau mekanisme kredensial pemilik yang secara eksplisit didukung. Pengecualian publik dibatasi pada endpoint setup/status/login/logout dan kesehatan sesuai router.
- Autentikasi layanan internal terpisah dari autentikasi pemilik. Token internal tidak boleh memberikan hak istimewa pemilik.
- Otorisasi Dashboard hanya membantu pengalaman navigasi; middleware dan handler Core tetap menjadi otoritas.

## 4. Perilaku percakapan dan memori

- Pesan percakapan merupakan rekam dialog. Pesan tidak dapat disamakan dengan memori permanen.
- Runtime boleh mengusulkan kandidat memori, tetapi Core menentukan apakah kandidat disimpan, ditolak, diberi scope, disetujui, kedaluwarsa, atau dihapus.
- Kandidat yang menyerupai rahasia harus ditolak. Kandidat dengan keyakinan rendah, bersifat sementara, atau berbentuk pertanyaan tidak boleh otomatis menjadi fakta permanen.
- Kandidat sensitif/terbatas yang diekstrak secara implisit tetap berstatus tertunda dan tidak tersedia untuk pencarian normal sampai pemilik menyetujuinya.
- Memori terbatas memerlukan scope pengambilan yang secara eksplisit diizinkan. Memori sensitif wajib menggunakan scope `restricted`.
- Penghapusan lunak mengeluarkan memori dari daftar aktif dan pengambilan konteks, tetapi mempertahankan riwayat revisi untuk audit.
- Pencegahan duplikasi harus mencakup data aktif dan tertunda meskipun operasi berjalan bersamaan.

## 5. Kepribadian dan perilaku companion

- Identitas inti Fala tidak dapat diubah melalui pembaruan profil biasa.
- Kepribadian adaptif boleh menyesuaikan sifat yang diizinkan (misalnya kehangatan, humor, ekspresi, dan gaya interaksi) dalam batas tervalidasi; identitas inti tidak boleh diganti.
- Profil perilaku dan aturan proaktif terpisah dari sifat kepribadian.
- Inisiasi proaktif, pendampingan aktivitas, saran kontekstual, tindak lanjut proyek, dan kesinambungan interaksi hanya diizinkan melalui sinyal serta integrasi yang dikonfigurasi secara eksplisit.
- Jam tenang, cooldown, batas frekuensi, izin kemampuan, dan kontrol pemilik harus ditegakkan oleh Core, bukan hanya ditulis di prompt.
- Pemantauan tersembunyi, observasi latar belakang tanpa batas, dan tindakan otonom tanpa batas tidak diperbolehkan.

## 6. Kontrak tugas latar belakang

- Jenis tugas harus didaftarkan dengan handler di sisi Core sebelum dapat dijadwalkan atau dijalankan.
- Tugas memiliki status siklus hidup dan peristiwa siklus hidup yang eksplisit.
- Eksekusi dibatasi timeout yang dikonfigurasi; percobaan ulang/backoff dan pembatalan harus dapat diamati.
- Pembatalan harus bersifat kooperatif dan mencatat asal permintaan.
- Handler tugas tidak boleh memperluas izinnya sendiri secara diam-diam atau membuat jenis tugas arbitrer.

## 7. Batas API Dashboard

- Permintaan Dashboard menggunakan API Core dan mekanisme autentikasi pemilik.
- Dashboard tidak boleh memanggil PostgreSQL atau melewati kebijakan Core dengan memanggil Runtime secara langsung.
- Tipe respons API berada di lapisan tipe API Dashboard dan harus mencerminkan kontrak Core yang benar-benar berlaku.
- Penjaga rute sisi klien hanya membantu navigasi; otorisasi sisi server tetap wajib.
- Endpoint dokumentasi API mengikuti kebijakan keamanan per lingkungan di `docs/security/security-baseline.md`.

## 8. Logging, kesalahan, dan observabilitas

- Core dan Runtime menghasilkan log terstruktur.
- Jangan pernah mencatat PIN, token, kunci penyedia, cookie, URL basis data, isi mentah permintaan, atau respons penyedia upstream yang belum disamarkan.
- Korelasikan permintaan internal dan peristiwa siklus hidup tugas latar belakang tanpa mengekspos materi rahasia.
- Kesalahan publik harus stabil dan berguna tanpa mengungkap stack trace, kredensial, topologi jaringan internal, atau detail koneksi basis data.

## 9. Evolusi kontrak

- Perbarui handler Core, skema Runtime, tipe API Dashboard, tes, dan dokumentasi secara bersamaan ketika kontrak berubah.
- Utamakan perubahan aditif yang kompatibel ke belakang jika memungkinkan.
- Perubahan yang memutus kompatibilitas memerlukan rencana migrasi eksplisit dan pembaruan terkoordinasi pada seluruh pemanggil.
- Jangan membuat batas layanan baru atau adapter platform sebagai bagian dari perubahan kontrak saja tanpa persetujuan eksplisit.

## 10. Sumber kebenaran

Dokumen ini adalah kontrak tingkat sistem dan perilaku. Jalur endpoint sebenarnya, skema permintaan/respons, migrasi basis data, flag fitur, dan default konfigurasi ditentukan oleh implementasi serta pengujiannya. Jika ditemukan ketidaksesuaian, periksa kode, perbarui dokumen ini, dan catat keputusan desain yang belum selesai alih-alih menebak.
