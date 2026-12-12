package analyzer

import "testing"

var inds = []Indicator{
	{ID: 1, Name: "Evaluasi akurasi dan kualitas output AI", Keywords: []string{"akurat", "salah", "keliru", "benar", "kesalahan"}, Levels: [3]string{
		"Tidak menilai output AI atau menerimanya begitu saja.",
		"Menyebut bahwa output AI mungkin benar atau salah tanpa alasan yang jelas.",
		"Menilai akurasi output AI dengan alasan dan menunjukkan bagian yang keliru atau kurang tepat."}},
	{ID: 2, Name: "Verifikasi dengan sumber lain", Keywords: []string{"sumber", "jurnal", "buku", "referensi", "verifikasi", "membandingkan"}, Levels: [3]string{
		"Tidak memeriksa jawaban AI dengan sumber lain.",
		"Menyebut perlunya memeriksa sumber lain secara umum.",
		"Membandingkan output AI dengan sumber yang disebutkan secara spesifik seperti jurnal, buku, atau dokumen resmi."}},
	{ID: 3, Name: "Identifikasi keterbatasan dan bias", Keywords: []string{"bias", "keterbatasan", "data latih", "konteks", "halusinasi"}, Levels: [3]string{
		"Tidak menyebut keterbatasan atau bias output AI.",
		"Menyebut bahwa AI memiliki keterbatasan secara umum.",
		"Menjelaskan keterbatasan atau bias tertentu pada output AI, misalnya data latih, konteks, atau halusinasi, dengan contoh."}},
	{ID: 4, Name: "Pertimbangan dan keputusan akhir", Keywords: []string{"memutuskan", "kesimpulan", "alternatif", "pertimbangan", "revisi"}, Levels: [3]string{
		"Tidak menyatakan keputusan atau penggunaan hasil AI.",
		"Menyatakan memakai atau menolak hasil AI tanpa pertimbangan.",
		"Memutuskan memakai, merevisi, atau menolak hasil AI dengan pertimbangan dan alternatif yang jelas."}},
}

const strong = "Saya menggunakan ChatGPT untuk menjelaskan konsep normalisasi basis data. " +
	"Jawaban AI keliru pada bagian bentuk normal ketiga karena menyebut ketergantungan transitif sebagai ketergantungan parsial. " +
	"Saya membandingkan penjelasan tersebut dengan buku Silberschatz dan jurnal yang dirujuk dosen, lalu menemukan perbedaan definisi. " +
	"AI memiliki keterbatasan karena data latihnya tidak mengikuti kurikulum kampus dan kadang menghasilkan halusinasi referensi. " +
	"Akhirnya saya memutuskan merevisi jawaban AI dan memakai definisi dari buku sebagai pertimbangan utama."
const weak = "Saya menyalin jawaban dari ChatGPT lalu mengumpulkan tugas. Jawabannya terlihat bagus."
const mid = "Saya memakai ChatGPT untuk tugas ini. Menurut saya jawabannya kurang akurat di beberapa bagian. " +
	"Sebaiknya kita memeriksa sumber lain. AI memang punya keterbatasan. Jawabannya saya pakai saja."

func total(t *testing.T, text string) (int, Output) {
	t.Helper()
	o, err := Analyze(text, inds, DefaultThresholds)
	if err != nil {
		t.Fatal(err)
	}
	s := 0
	for _, r := range o.Results {
		s += r.Level
	}
	return s, o
}

func TestOrdering(t *testing.T) {
	s, _ := total(t, strong)
	m, _ := total(t, mid)
	w, _ := total(t, weak)
	if !(s > m && m > w) {
		t.Fatalf("urutan salah: kuat=%d sedang=%d lemah=%d", s, m, w)
	}
}

// Nilai acuan berasal dari implementasi Python (layanan NLP versi sebelumnya).
func TestMatchesPythonReference(t *testing.T) {
	_, o := total(t, strong)
	want := []struct {
		level  int
		s1, s2 float64
	}{{1, 0.1957, 0.2199}, {2, 0.3904, 0.4754}, {2, 0.7741, 0.6941}, {2, 0.6726, 0.6922}}
	for i, w := range want {
		r := o.Results[i]
		if r.Level != w.level || abs(r.Score1-w.s1) > 2e-4 || abs(r.Score2-w.s2) > 2e-4 {
			t.Errorf("indikator %d: dapat level=%d s1=%.4f s2=%.4f, acuan level=%d s1=%.4f s2=%.4f", i+1, r.Level, r.Score1, r.Score2, w.level, w.s1, w.s2)
		}
	}
	_, o = total(t, mid)
	wantMid := []int{1, 1, 1, 0}
	for i, w := range wantMid {
		if o.Results[i].Level != w {
			t.Errorf("sedang indikator %d: dapat %d, acuan %d", i+1, o.Results[i].Level, w)
		}
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func TestEvidenceOnlyWhenScored(t *testing.T) {
	_, o := total(t, weak)
	for _, r := range o.Results {
		if r.Level == 0 && r.Evidence != "" {
			t.Errorf("indikator %d level 0 tidak boleh punya bukti", r.IndicatorID)
		}
	}
	_, o = total(t, strong)
	for _, r := range o.Results {
		if r.Level > 0 && r.Evidence == "" {
			t.Errorf("indikator %d level %d harus punya bukti", r.IndicatorID, r.Level)
		}
	}
}

func TestEmptyAndShort(t *testing.T) {
	if _, err := Analyze("   ", inds, DefaultThresholds); err == nil {
		t.Fatal("respons kosong harus ditolak")
	}
	_, o := total(t, "Ok.")
	for _, r := range o.Results {
		if r.Level != 0 {
			t.Fatal("teks terlalu pendek harus 0")
		}
	}
}

func TestSplitSentencesAbbreviation(t *testing.T) {
	s := SplitSentences("Menurut Dr. Budi, hasil ini keliru. Saya memeriksa sumber lain.")
	if len(s) != 2 {
		t.Fatalf("harus 2 kalimat, dapat %d: %q", len(s), s)
	}
}
