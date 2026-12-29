# Kebijakan Keamanan

## Informasi sensitif

Repositori ini bersifat publik. Jangan pernah melakukan commit atau memublikasikan:

- Kata sandi, kredensial basis data, kunci API, token akses, kunci privat, atau materi penandatanganan.
- Berkas `.env` asli atau nilai konfigurasi produksi/staging.
- PIN, hash PIN, rahasia autentikasi, materi sesi, atau data pribadi.
- Spesifikasi lokal privat atau catatan yang belum secara eksplisit disetujui untuk dipublikasikan.

Gunakan berkas lingkungan lokal yang diabaikan Git. Jika membutuhkan templat konfigurasi yang aman, gunakan nilai contoh saja (misalnya di `.env.example`). Anggap rahasia yang tidak sengaja ter-commit sebagai rahasia yang sudah bocor: cabut atau rotasi segera. Menghapus berkas atau menulis ulang riwayat Git tidak membuat kredensial tersebut aman kembali.

## Pelaporan kerentanan

Jangan mengungkap kerentanan yang dapat dieksploitasi, kredensial, atau data pribadi melalui issue atau Pull Request publik.

Laporkan masalah keamanan secara privat melalui opsi **Report a vulnerability** pada tab Security repositori di GitHub (pelaporan kerentanan privat), jika tersedia. Sertakan komponen terdampak, dampak, detail reproduksi, dan mitigasi yang disarankan. Jika pelaporan privat tidak tersedia, hubungi pemilik repositori melalui kanal privat tepercaya dan hindari memublikasikan detail eksploitasi.

Laporan akan ditanggapi sesegera mungkin secara wajar dan penanganan akan dikoordinasikan sebelum pengungkapan publik.
