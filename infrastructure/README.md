# Infrastruktur

Direktori ini disiapkan untuk catatan konfigurasi infrastruktur lokal dan konfigurasi deployment di masa mendatang.

## Kondisi saat ini

- Belum tersedia stack Docker Compose, reverse proxy, atau definisi container.
- PostgreSQL 18.7 dipasang secara native oleh pengembang dan tidak dikelola dari direktori ini.
- Go Core, Python AI Runtime, dan Vue Dashboard dijalankan langsung pada mesin lokal selama pengembangan.
- Jangan menambahkan Redis, Kafka, Kubernetes, atau infrastruktur lain tanpa kebutuhan yang terbukti dan persetujuan.

## Catatan PostgreSQL lokal

- Gunakan layanan native yang sudah ada; jangan menginisialisasi klaster lain atau mengubah konfigurasi sistem.
- Keberadaan role/basis data FALA tidak diasumsikan. Dokumentasi menggunakan `fala_app` dan `fala` sebagai contoh role aplikasi non-superuser dan basis data; administrator PostgreSQL harus memverifikasinya sebelum digunakan.
- Lihat `docs/development/setup.md` untuk perintah pemeriksaan dan SQL pembuatan dengan nilai contoh. Jangan commit kredensial asli; atur kata sandi secara interaktif dengan `\password` dan simpan string koneksi hanya di berkas `.env` lokal yang diabaikan Git.

## Keputusan terbuka

Topologi deployment akhir (misalnya apakah layanan nantinya dikemas dalam container di belakang Nginx) sengaja belum diputuskan pada tahap fondasi ini.
