# Gambaran Arsitektur FALA

## 1. Ringkasan

Falana AI (FALA) adalah AI companion pribadi dengan filosofi **Friend First, Assistant Second**. Identitas, kepribadian, memori, dan perilaku Fala dikelola oleh sistem agar interaksi tetap konsisten, bukan hanya bergantung pada satu instruksi prompt.

FALA menggunakan **modular monolith**: Go Core menjadi pusat kendali dan pemilik kebijakan domain; Python AI Runtime menangani pemrosesan AI dan integrasi model; Vue Dashboard menjadi antarmuka pemilik; PostgreSQL menjadi penyimpanan persisten.

## 2. Diagram sistem

```text
Pemilik
  |
  v
Vue Dashboard -- HTTP /api/v1 --> Go Core (modular monolith)
                                  |-- autentikasi dan otorisasi pemilik
                                  |-- kebijakan domain dan orkestrasi
                                  |-- percakapan, memori, kepribadian, perilaku
                                  |-- tugas latar belakang dan audit
                                  |
                                  +-- PostgreSQL (akses hanya melalui Core)
                                  |
                                  +-- HTTP internal terautentikasi --> Python AI Runtime
                                                                         |-- susun prompt/konteks
                                                                         |-- pilih penyedia/model
                                                                         |-- inferensi dan normalisasi
                                                                         |-- usulan kandidat memori
                                                                         +-- Penyedia model AI
```

## 3. Tanggung jawab komponen

| Komponen | Tanggung jawab | Batas |
|---|---|---|
| `apps/core` | Autentikasi pemilik, otorisasi, kebijakan domain, orkestrasi, tugas, audit, API | Satu-satunya pemilik koneksi PostgreSQL |
| `apps/ai-runtime` | Pemrosesan AI, perutean penyedia/model, konteks kepribadian/perilaku, kandidat memori | Tanpa akses basis data dan tanpa keputusan penyimpanan memori |
| `apps/dashboard` | Antarmuka percakapan dan pengelolaan | Hanya memanggil API Core |
| PostgreSQL | Data persisten | Diakses hanya oleh Core |
| Penyedia model | Inferensi | Kredensial disimpan di environment Runtime |

## 4. Mengapa Core dan Runtime dipisahkan?

Go Core memegang keputusan terkait keamanan, izin, dan data permanen. Python AI Runtime memanfaatkan ekosistem AI Python tanpa memindahkan otoritas domain atau akses basis data ke Runtime. Pemisahan proses ini tidak menjadikan FALA sistem microservices yang kompleks; Core tetap satu aplikasi modular.

## 5. Modul domain Core

Modul saat ini di `apps/core/internal/modules`:

- `auth`: PIN, sesi, masa berlaku, lockout, otorisasi.
- `conversation`: percakapan dan pesan.
- `memory`: memori permanen, revisi, relasi, pencarian, persetujuan.
- `personality`: identitas inti dan profil adaptif.
- `behavior`: profil perilaku, izin, jam tenang, pemicu proaktif.
- `orchestration`: kebijakan penyedia, klien Runtime, tugas AI dan percobaan.
- `tasks`: antrean tugas, handler, percobaan ulang, pembatalan, peristiwa.
- `audit`: catatan keamanan dan perubahan penting.

Lihat [Batas Modul Core](core-modules.md).

## 6. Prinsip identitas dan perilaku Fala

- Identitas inti Fala tetap dan tidak dapat diganti melalui pembaruan profil biasa.
- Kepribadian adaptif mengatur cara Fala mengekspresikan diri dalam rentang tervalidasi.
- Memori permanen berbeda dari riwayat percakapan.
- Runtime mengusulkan kandidat memori; Core memutuskan penyimpanannya.
- Kepribadian mengatur **bagaimana Fala berbicara**; perilaku mengatur **kapan dan dalam kondisi apa Fala boleh bertindak atau memulai interaksi**.
- Interaksi proaktif mengikuti izin, jam tenang, cooldown, dan batas frekuensi.
- Pemantauan tersembunyi dan tindakan otonom tanpa batas tidak diperbolehkan.

## 7. Batas keamanan dan komunikasi

- API pemilik memerlukan sesi, kecuali rute bootstrap/autentikasi dan health yang dibuka secara eksplisit.
- Komunikasi Core–Runtime memakai token layanan internal dan gagal tertutup jika token tidak tersedia/tidak valid.
- Core hanya mengirim kebijakan penyedia non-rahasia. Runtime mengambil kunci API dari environment sendiri.
- Data sensitif tidak boleh masuk log, error, atau metadata audit.
- Dashboard bukan sumber keputusan otorisasi; Core tetap otoritatif.

## 8. Teknologi dan verifikasi

Versi aktif mengikuti file toolchain dan lockfile: Go di `apps/core/go.mod`, Python di `.python-version`/`pyproject.toml`/`uv.lock`, Dashboard Vue/Vite/TypeScript/Tailwind CSS 4/pnpm, serta PostgreSQL.

Repositori berfokus pada pengembangan lokal. Deployment produksi, reverse proxy publik, adaptor platform, dan CI/CD belum termasuk implementasi. Build atau unit test yang berhasil bukan bukti bahwa PostgreSQL langsung, penyedia model eksternal, atau deployment produksi telah teruji. Lihat [Status Implementasi](../development/implementation-status.md).
