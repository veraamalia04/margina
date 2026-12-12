# VERA Prototipe

Prototipe sistem evaluasi kemampuan berpikir kritis mahasiswa dalam pemanfaatan Generative AI, sesuai BAB III skripsi.
Mahasiswa mengirim respons teks atas tugas. Sistem menilai tiap indikator (tingkat 0 sampai 2) beserta kalimat bukti.
Dosen menilai manual sebagai data acuan, lalu membandingkan keduanya.

```
vera-prototipe/
  nlp/               layanan NLP (Python FastAPI)
  laravel-overlay/   kode aplikasi Laravel (ditimpa ke proyek Laravel 12)
  docker/            Dockerfile aplikasi + entrypoint
  docker-compose.yml app (Laravel) + nlp + db (MySQL)
  setup.sh           membuat web/ (Laravel 12) lalu menimpa dengan laravel-overlay
```

## Menjalankan dengan Docker

```bash
./setup.sh                 # membuat web/ (butuh composer atau docker)
docker compose up --build  # buka http://localhost:8000
```

Pertama kali jalan, database diisi **data demo sintetis** (bukan data penelitian) dan semua respons dianalisis.

## Menjalankan lokal (tanpa Docker)

```bash
./setup.sh
# 1) layanan NLP
cd nlp && python3 -m venv .venv && . .venv/bin/activate && pip install -r requirements.txt
uvicorn app.main:app --port 8001
# 2) aplikasi (terminal lain)
cd web && php artisan migrate --seed && php artisan vera:analyze && php artisan serve
```

## Akun demo (kata sandi `password`)

| Peran | Email |
|---|---|
| Admin | admin@vera.test |
| Dosen (penilai 1) | dosen@vera.test |
| Dosen (penilai 2) | dosen2@vera.test |
| Mahasiswa | mhs01@vera.test sampai mhs12@vera.test |

## Alur demo

1. Masuk sebagai **mahasiswa**, kerjakan tugas, kirim respons, lihat tingkat dan kalimat bukti per indikator.
2. Masuk sebagai **dosen**: kelola tugas, output AI, indikator, dan rubrik; nilai respons (keluaran sistem sengaja disembunyikan di form penilaian); putuskan perbedaan antarpenilai di "perlu diputuskan".
3. Buka **Perbandingan**: weighted kappa sistem vs acuan, kesepakatan persis, selisih ≤ 1 tingkat, precision/recall/F1, confusion matrix, kesepakatan antarpenilai, dan daftar kasus berbeda.
4. **Ekspor CSV** untuk analisis lanjutan (hanya kode partisipan, tanpa identitas).

## Pemetaan kebutuhan fungsional

| KF | Fitur | Lokasi |
|---|---|---|
| 01 | Login, peran, kelola akun | `AuthController`, `Admin/UserController` |
| 02 | Tugas, output AI, indikator, rubrik | `Dosen/AssignmentController` |
| 03 | Pengiriman respons (wajib diisi, batas panjang) | `Mahasiswa/ResponseController` |
| 04, 05 | Analisis NLP dan penyimpanan hasil + versi model | `AnalysisService`, `NlpClient`, `nlp/app` |
| 06 | Penilaian manusia dan keputusan akhir | `Dosen/RatingController` |
| 07 | Hasil per indikator beserta bukti | `mahasiswa/result`, `dosen/responses/show` |
| 08 | Perbandingan sistem vs acuan | `Dosen/ComparisonController`, `Services/Agreement` |
| 09 | Ekspor CSV | `Dosen/ExportController` |

Kasus uji Tabel 3.3 dipetakan ke tes otomatis (`tests/Feature`): TC-01 dan TC-02 `AuthTest`, TC-03 sampai TC-05 `ResponseSubmissionTest`, TC-06 `AccessTest`, TC-07 dan TC-08 `RatingAndComparisonTest`.

## Tes

```bash
cd nlp && . .venv/bin/activate && python -m pytest -q     # layanan NLP
cd web && php artisan test                                  # aplikasi Laravel
```

## Metode analisis

- **baseline**: TF-IDF (kata dan n-gram karakter) dengan kemiripan kosinus ke deskripsi rubrik, digabung kecocokan kata kunci indikator. Ambang `t1`, `t2` ada di `nlp/app/analyzer.py` (`DEFAULT_THRESHOLDS`) dan dapat dikirim per permintaan.
- **embedding**: sentence embeddings multibahasa. Butuh `sentence-transformers` dan unduhan model (±500 MB). Aktifkan dengan `WITH_EMBEDDING: "1"` di `docker-compose.yml` atau `pip install sentence-transformers`. Tanpa itu, permintaan metode ini dijawab 503 dan aplikasi menampilkan pesan gagal.

Pendekatan saat ini berbasis kemiripan tanpa data latih (zero-shot). Ambang masih kasar dan perlu disetel atau diganti pengklasifikasi ordinal setelah data acuan dosen terkumpul.

## Yang perlu kamu ganti

- Indikator dan rubrik demo diganti dengan versi yang sudah divalidasi ahli (menu tugas, indikator dan rubrik).
- Data demo (akun, respons, penilaian) sintetis. Jangan dipakai sebagai data penelitian.
- Tampilan memakai Tailwind lewat CDN agar tanpa langkah build.
