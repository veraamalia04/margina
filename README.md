# Margina — Prototipe (Go)

Prototipe sistem evaluasi kemampuan berpikir kritis mahasiswa dalam memanfaatkan Generative AI (implementasi BAB III, KF-01 s.d. KF-09).
Hanya memakai pustaka standar Go: tanpa PHP, Composer, Docker, atau Python.

## Menjalankan

Syarat: Go 1.22 atau lebih baru (`go version`).

```bash
go run .
# atau
go build -o margina . && ./margina
```

Buka http://127.0.0.1:8080. Opsi: `-addr 127.0.0.1:9000`, `-data data/margina.json`, `-seed=false`.
Tampilan (CSS dan font Source Serif 4 serta Kalam, lisensi OFL) ikut tertanam di binary, jadi bisa dipakai tanpa internet.

## Akun demo (kata sandi: `password`)

| Peran | Email |
|---|---|
| admin | admin@vera.test |
| dosen | dosen@vera.test, dosen2@vera.test |
| mahasiswa | mhs01@vera.test … mhs12@vera.test |

Data demo bersifat **sintetis** (indikator, rubrik, dan respons buatan sendiri) dan hanya untuk mencoba alur. Hapus `data/margina.json` untuk mengulang dari awal.

## Alur

1. Dosen membuat tugas, menambah output AI, indikator, dan rubrik tingkat 0–2.
2. Mahasiswa mengirim respons (wajib diisi, maksimal sesuai batas tugas); sistem langsung menganalisis per indikator beserta kalimat bukti dan versi model.
3. Dosen menilai tiap respons secara manual (keluaran sistem disembunyikan).
4. Bila dua penilai berbeda, dosen memutuskan skor akhir. Acuan = skor akhir; atau skor yang disepakati semua penilai; selain itu menunggu keputusan akhir.
5. Halaman Perbandingan: kappa berbobot kuadratik, kesesuaian persis, selisih ≤ 1, presisi/recall/F1, matriks konfusi, kappa antarpenilai, daftar kesalahan, dan panjang respons.
6. Ekspor CSV hanya memuat kode partisipan (tanpa nama/email).

## Pemetaan fitur

| KF | Lokasi |
|---|---|
| KF-01 masuk, peran, akun | `auth.go`, `handlers_core.go` |
| KF-02 tugas, output AI, indikator, rubrik | `handlers_dosen.go` |
| KF-03 kirim respons + validasi | `handlers_student.go` |
| KF-04/05 analisis NLP | `analyzer/`, `handlers_core.go` (`analyzeInto`) |
| KF-06 penilaian manusia, keputusan akhir | `handlers_eval.go` |
| KF-07 hasil | `handlers_student.go`, `handlers_eval.go` |
| KF-08 perbandingan | `handlers_eval.go`, `stats/` |
| KF-09 ekspor CSV | `handlers_eval.go` |

## Pengujian

```bash
go test ./...
```

`app_test.go` memetakan TC-01 s.d. TC-08 pada Tabel 3.3 (login, kata sandi salah, respons kosong, batas panjang, analisis tersimpan, akses bukan pemilik, skor di luar rentang, perbandingan), ditambah CSRF, pembatasan peran, respons ganda, form penilaian tanpa keluaran sistem, ekspor tanpa identitas, dan aturan acuan.

## Keterbatasan

- Analisis NLP adalah baseline leksikal (TF-IDF kata dan karakter, kemiripan dengan deskripsi rubrik, kata kunci), tanpa pelatihan. Ambang (0,20 dan 0,42) perlu disetel dengan data nyata. Metode embedding belum ada.
- Indikator dan rubrik demo harus diganti dengan instrumen yang divalidasi pakar.
- Setelah mengubah rubrik, klik “Analisis ulang semua” di halaman tugas agar hasil lama ikut diperbarui.
- Penyimpanan berupa satu berkas JSON: cukup untuk prototipe, bukan untuk penggunaan banyak pengguna sungguhan.
- Pembatas percobaan login ada di memori proses; sesi berlaku 12 jam.
- Folder `_arsip_laravel/` berisi versi Laravel/Python lama yang tidak dipakai; boleh dihapus.
