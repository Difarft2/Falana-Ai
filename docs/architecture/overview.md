# Gambaran Arsitektur

## Arsitektur saat ini

Falana AI menggunakan **Modular Monolith** dengan satu Go Core sebagai pusat kendali, Python AI Runtime yang berjalan sebagai proses terpisah, Vue Dashboard, dan PostgreSQL. Core memegang otoritas autentikasi pemilik, otorisasi, kebijakan domain, orkestrasi, siklus hidup tugas, dan persistensi. Runtime menangani pemrosesan AI serta integrasi penyedia/model. Dashboard adalah klien API Core, bukan tempat kedua untuk menerapkan aturan bisnis.

```text
Pemilik
  |
  v
Vue Dashboard ---- HTTP /api/v1 ----> Go Core (Modular Monolith)
                                         |       |
                                         |       +---- PostgreSQL
                                         |
                                         +---- HTTP internal terautentikasi ----> Python AI Runtime
                                                                                     |
                                                                                     +---- Penyedia model
```

Runtime tidak terhubung ke PostgreSQL. Kredensial penyedia model dibaca dari variabel lingkungan Runtime; Core hanya mengirim kebijakan penyedia yang tidak mengandung rahasia. Adapter platform pesan, misalnya WhatsApp, Telegram, atau Discord, belum termasuk implementasi saat ini.

## Tanggung jawab komponen

| Komponen | Tanggung jawab | Batas |
|---|---|---|
| `apps/core` | Autentikasi pemilik, otorisasi, kebijakan, orkestrasi, modul domain, tugas latar belakang, API | Satu-satunya pemilik koneksi PostgreSQL dan migrasi |
| `apps/ai-runtime` | Pemrosesan AI, pemilihan rute/fallback penyedia, konteks kepribadian/perilaku, ekstraksi kandidat memori | API internal terautentikasi; tanpa akses basis data |
| `apps/dashboard` | Antarmuka pemilik untuk chat, memori, kepribadian, perilaku, penyedia, tugas, dan audit | Menggunakan API Core; tanpa akses langsung ke Runtime atau basis data |
| PostgreSQL | Penyimpanan data aplikasi persisten | Hanya diakses oleh Core |
| Penyedia model eksternal | Inferensi model | Kredensial berada di lingkungan Runtime |

## Modul domain Core

Go Core saat ini menyusun modul berikut di `apps/core/internal/modules`:

- `auth`: siklus hidup PIN pemilik, penguncian login, sesi, dan otorisasi.
- `conversation`: siklus hidup percakapan dan pesan.
- `memory`: memori permanen, kontrol kualitas, revisi, relasi, pengambilan konteks, dan persetujuan.
- `personality`: identitas inti tetap dan profil adaptif berversi.
- `behavior`: profil perilaku, izin, jam tenang, dan pemicu proaktif.
- `orchestration`: kebijakan penyedia, klien Runtime, pencatatan tugas dan percobaan AI.
- `tasks`: antrean tugas latar belakang, handler, percobaan ulang, permintaan pembatalan, dan peristiwa.
- `audit`: catatan keamanan dan siklus hidup yang dapat dilihat pemilik.

Lihat [Batas Modul Core](core-modules.md) untuk aturan dependensi pada tingkat paket.

## Dasar teknologi

Versi yang didukung mengikuti berkas toolchain dan lockfile di repositori:

- Go: `apps/core/go.mod` dan konfigurasi toolchain.
- Python: `apps/ai-runtime/.python-version`, `pyproject.toml`, dan `uv.lock`.
- Dashboard: Vue 3, Vite, TypeScript, Tailwind CSS 4, dan workspace pnpm.
- Basis data: PostgreSQL; repositori tidak memasang atau mengubah konfigurasi klaster basis data.

Gunakan lockfile yang di-commit sebagai sumber kebenaran, bukan menyalin nomor versi dari laporan lingkungan lama.

## Batas runtime dan keamanan

- API Core untuk pemilik memerlukan sesi pemilik terautentikasi, kecuali endpoint bootstrap/autentikasi dan pemeriksaan kesehatan yang memang publik.
- Komunikasi Core ke Runtime menggunakan token layanan internal dan menolak permintaan jika token tidak tersedia.
- Runtime memvalidasi kebijakan penyedia yang tidak mengandung rahasia dan membaca kunci penyedia dari lingkungannya sendiri.
- Ekstraksi memori menghasilkan kandidat. Core menerapkan kebijakan penyimpanan, sensitivitas, cakupan izin, pemeriksaan duplikasi, persetujuan pemilik, dan penghapusan lunak.
- Perilaku proaktif wajib menghormati izin pemilik, jam tenang, jeda, dan batas frekuensi. Tugas latar belakang wajib memakai handler terdaftar dan batas eksekusi.
- Log terstruktur wajib menyamarkan kredensial serta nilai sensitif.

## Cakupan penerapan dan validasi

Repositori saat ini berfokus pada pengembangan lokal. Belum tersedia topologi deployment produksi, reverse proxy publik, adapter platform, atau otomasi CI/CD. Status validasi lokal dan pemeriksaan langsung yang masih tertunda dicatat di [Status Implementasi](../development/implementation-status.md).

Keberhasilan pengujian unit atau proses build tidak boleh dianggap sebagai bukti bahwa PostgreSQL langsung, penyedia model eksternal, atau deployment produksi sudah tervalidasi.
