INDICATORS = [
    {"id": 1, "name": "Evaluasi akurasi dan kualitas output AI",
     "keywords": ["akurat", "salah", "keliru", "benar", "kesalahan"],
     "levels": [
        {"level": 0, "description": "Tidak menilai output AI atau menerimanya begitu saja."},
        {"level": 1, "description": "Menyebut bahwa output AI mungkin benar atau salah tanpa alasan yang jelas."},
        {"level": 2, "description": "Menilai akurasi output AI dengan alasan dan menunjukkan bagian yang keliru atau kurang tepat."}]},
    {"id": 2, "name": "Verifikasi dengan sumber lain",
     "keywords": ["sumber", "jurnal", "buku", "referensi", "verifikasi", "membandingkan"],
     "levels": [
        {"level": 0, "description": "Tidak memeriksa jawaban AI dengan sumber lain."},
        {"level": 1, "description": "Menyebut perlunya memeriksa sumber lain secara umum."},
        {"level": 2, "description": "Membandingkan output AI dengan sumber yang disebutkan secara spesifik seperti jurnal, buku, atau dokumen resmi."}]},
    {"id": 3, "name": "Identifikasi keterbatasan dan bias",
     "keywords": ["bias", "keterbatasan", "data latih", "konteks", "halusinasi"],
     "levels": [
        {"level": 0, "description": "Tidak menyebut keterbatasan atau bias output AI."},
        {"level": 1, "description": "Menyebut bahwa AI memiliki keterbatasan secara umum."},
        {"level": 2, "description": "Menjelaskan keterbatasan atau bias tertentu pada output AI, misalnya data latih, konteks, atau halusinasi, dengan contoh."}]},
    {"id": 4, "name": "Pertimbangan dan keputusan akhir",
     "keywords": ["memutuskan", "kesimpulan", "alternatif", "pertimbangan", "revisi"],
     "levels": [
        {"level": 0, "description": "Tidak menyatakan keputusan atau penggunaan hasil AI."},
        {"level": 1, "description": "Menyatakan memakai atau menolak hasil AI tanpa pertimbangan."},
        {"level": 2, "description": "Memutuskan memakai, merevisi, atau menolak hasil AI dengan pertimbangan dan alternatif yang jelas."}]},
]

STRONG = (
    "Saya menggunakan ChatGPT untuk menjelaskan konsep normalisasi basis data. "
    "Jawaban AI keliru pada bagian bentuk normal ketiga karena menyebut ketergantungan transitif sebagai ketergantungan parsial. "
    "Saya membandingkan penjelasan tersebut dengan buku Silberschatz dan jurnal yang dirujuk dosen, lalu menemukan perbedaan definisi. "
    "AI memiliki keterbatasan karena data latihnya tidak mengikuti kurikulum kampus dan kadang menghasilkan halusinasi referensi. "
    "Akhirnya saya memutuskan merevisi jawaban AI dan memakai definisi dari buku sebagai pertimbangan utama."
)
WEAK = "Saya menyalin jawaban dari ChatGPT lalu mengumpulkan tugas. Jawabannya terlihat bagus."
