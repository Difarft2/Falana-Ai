# Status Implementasi FALA

Dokumen ini mencatat kemampuan yang telah diterapkan dan cara validasinya. Status dibagi menjadi pengujian unit, integrasi, E2E, verifikasi lingkungan langsung, dan ketergantungan eksternal.

> Fitur yang memiliki kode dan unit test belum tentu telah diuji pada PostgreSQL langsung atau penyedia model eksternal. Jangan menyamakan keduanya.

## 1. Kemampuan yang telah diterapkan

### Orkestrasi AI dan penyedia
- Python Runtime menyediakan abstraksi penyedia `echo` dan `openai_compatible`.
- Core mengelola kebijakan penyedia non-rahasia: nama, jenis, base URL, nama variabel environment kunci API, model, status aktif, dan prioritas.
- Runtime memvalidasi kebijakan, menolak kolom rahasia/tidak dikenal, mengecualikan penyedia nonaktif, dan mengambil kunci API dari environment.
- Perutean mendukung preferensi penyedia/model, retry terbatas, backoff, `Retry-After`, dan fallback.
- Komunikasi Core–Runtime memakai `X-Internal-Service-Token`, pemeriksaan konstan waktu, fail-closed, dan propagasi request ID.

### Percakapan
- Pembuatan, daftar, pengambilan, pengubahan nama, pengarsipan, penghapusan percakapan, dan penambahan pesan.
- Alur chat menyimpan pesan pengguna, mengirim riwayat terbatas ke Runtime, menyimpan jawaban asisten beserta metadata penyedia/model/latensi/fallback, dan mencatat tugas AI.
- Riwayat percakapan dipisahkan dari memori permanen dan konteks sementara.

### Memori permanen
- Core mengelola kategori, confidence, importance, sensitivitas, cakupan izin, revisi, relasi, expiry/maintenance, deduplikasi, dan penolakan rahasia.
- Runtime hanya mengusulkan kandidat. Core memutuskan penyimpanan dari permintaan eksplisit atau pola jangka panjang berkeyakinan tinggi; maksimal tiga memori per giliran.
- Kandidat sensitif/terbatas yang muncul implisit berstatus `pending` dan tidak tersedia pada pencarian normal sebelum disetujui.
- Memori sensitif yang diminta eksplisit tetap memiliki cakupan terbatas.
- Penghapusan bersifat lunak (`deleted`); revisi dan relasi dipertahankan.
- Indeks unik parsial `idx_memories_active_pending_content_unique` pada migrasi `000004_memory_active_unique` mencegah duplikasi aktif/pending pada operasi bersamaan. Duplikasi API menjadi HTTP 409 `memory_duplicate`.

### Identitas, kepribadian, dan perilaku
- Identitas inti Fala (Fala, Personal AI Companion, Friend First Assistant Second) ditegakkan di Go dan Python. Perubahan field identitas terlindungi menghasilkan HTTP 422 `immutable_core_identity`.
- Profil kepribadian adaptif berversi dengan validasi nada dan sifat 0–10 di Core; Runtime melakukan sanitasi dan pembatasan nilai kembali.
- Profil perilaku berversi: `default`, `quiet`, `friendly`, dan `custom`.
- Perilaku mencakup jam tenang, cooldown, batas proaktif harian, penolakan pemantauan tersembunyi, dan siklus pemicu.

### Dashboard
- Klien API Vue menggunakan origin sama pada `/api/v1`.
- Store autentikasi, penjaga rute, halaman setup PIN/masuk.
- Tampilan overview, chat, memori (filter pending dan persetujuan/penolakan), kepribadian, perilaku, penyedia, tugas, dan sistem/audit.
- Proxy Vite meneruskan `/api` ke `127.0.0.1:8080`; cookie sesi tetap HttpOnly.
- Komponen TailAdmin mempertahankan properti logis RTL dan mode gelap.

### Tugas latar belakang
- Antrean persisten dengan status `queued`, `scheduled`, `running`, `succeeded`, `failed`, dan `cancelled`.
- Handler harus terdaftar sebelum tugas dibuat.
- Mendukung pembatalan, retry/backoff, dan peristiwa siklus hidup.
- Worker dikendalikan `FALA_TASK_WORKER_ENABLED`; timeout handler `FALA_TASK_TIMEOUT_SECONDS` (1–600 detik, bawaan 45).
- Handler bawaan: `noop`, `memory_maintenance`, `proactive_check`.

## 2. Status validasi

### Unit test dan pemeriksaan lokal
- **Go:** `gofmt -l .` bersih, `go vet ./...`, `go test ./...`, dan `go build ./...` berhasil pada pemeriksaan terakhir yang dilaporkan.
- **Python:** `uv run pytest` — 66 passed, 1 skipped (live smoke test); `uv run ruff check .` dan `uv lock --check` berhasil.
- **Dashboard:** `pnpm --dir apps/dashboard type-check`, `lint`, dan `build` berhasil.

Hasil ini adalah catatan pemeriksaan terakhir yang dilaporkan, bukan klaim bahwa tes dijalankan ulang pada setiap perubahan dokumentasi.

### Integrasi PostgreSQL
Harness integrasi telah dibuat dan dapat diperiksa melalui:

```bash
cd apps/core
go vet -tags=integration ./internal/integration
```

Eksekusi PostgreSQL langsung **belum diverifikasi** pada pemeriksaan terakhir karena `FALA_TEST_DATABASE_URL` dan kredensial tidak tersedia. Harness membuat dan menghapus hanya skema acak miliknya dengan awalan `fala_it_*`.

```bash
cd apps/core
FALA_TEST_DATABASE_URL='postgres://fala_app:<password>@127.0.0.1:5432/fala_test?sslmode=disable' \
go test -tags=integration ./internal/integration -v
```

Gunakan basis data pengembangan/pengujian terpisah, bukan produksi.

### E2E
Alur E2E dilaporkan berhasil menggunakan proses Python Runtime nyata dan HTTP API Core:

```bash
cd apps/core
go test -tags=e2e ./internal/app -run TestE2EPhase8FlowWithRealRuntime -v
```

Cakupan mencakup setup PIN, kebijakan penyedia/penolakan rahasia, chat, ekstraksi dan pencarian memori, identitas/kepribadian, pemicu perilaku, tugas, revisi/relasi memori, dan simulasi restart dengan repositori in-memory bersama.

### Verifikasi langsung
- Proses Runtime lokal digunakan dalam tes E2E; build/type-check/lint Dashboard dilaporkan berhasil.
- **Persistensi PostgreSQL langsung belum diverifikasi** karena kredensial tidak tersedia.
- **Pemanggilan penyedia LLM eksternal belum diverifikasi** karena endpoint dan kunci operator belum tersedia.

## 3. Belum termasuk implementasi

- Adaptor WhatsApp, Telegram, Discord.
- Paket bersama yang benar-benar digunakan.
- Deployment produksi, reverse proxy publik, dan CI/CD.
- Uji live PostgreSQL dan uji live penyedia model membutuhkan kredensial dari operator.

Kesiapan produksi tidak dapat disimpulkan hanya dari build, unit test, atau E2E lokal.
