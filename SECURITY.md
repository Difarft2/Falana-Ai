# Kebijakan Keamanan

Repositori Falana AI bersifat publik. Keamanan data pemilik, kredensial, dan layanan FALA harus dijaga sejak pengembangan.

## Informasi yang tidak boleh dipublikasikan

Jangan commit atau menerbitkan:
- Kata sandi, kredensial basis data, kunci API, token akses, private key, atau materi penandatanganan.
- Berkas `.env` asli atau konfigurasi produksi/staging yang berisi nilai rahasia.
- PIN, hash PIN, rahasia autentikasi, materi sesi, atau data pribadi.
- Spesifikasi lokal privat atau catatan yang belum disetujui untuk publikasi.

Gunakan berkas environment lokal yang diabaikan Git. Template konfigurasi harus memakai nilai contoh seperti `.env.example`.

Jika rahasia tidak sengaja terpublikasi, anggap telah bocor dan segera cabut atau rotasi. Menghapus file atau menulis ulang riwayat Git tidak membuat kredensial bocor menjadi aman kembali.

## Melaporkan kerentanan

Jangan mempublikasikan kerentanan yang dapat dieksploitasi, kredensial, atau data pribadi melalui issue atau pull request publik.

Laporkan masalah secara privat melalui fitur **Report a vulnerability** pada tab Security repositori jika tersedia. Sertakan komponen terdampak, dampak, langkah reproduksi, dan saran mitigasi.

Jika pelaporan privat tidak tersedia, hubungi pemilik repositori melalui jalur privat tepercaya. Hindari mengirim rincian eksploitasi di ruang publik.

Laporan akan ditanggapi secepat yang wajar. Perbaikan dan koordinasi pengungkapan dilakukan sebelum rincian kerentanan dipublikasikan.
