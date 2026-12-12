package main

import (
	"fmt"
	"strings"
	"time"
)

// Data demo SINTETIS: hanya untuk mencoba alur sistem. Rubrik dan indikator di sini
// adalah contoh buatan sendiri, bukan instrumen tervalidasi pakar.

type demoInd struct {
	name     string
	keywords []string
	levels   [3]string
	pool     [3][]string // kalimat contoh untuk tingkat 0, 1, 2
}

func demoIndicators() []demoInd {
	return []demoInd{
		{
			name:     "Memeriksa kebenaran informasi",
			keywords: []string{"periksa", "verifikasi", "sumber", "referensi", "buku", "jurnal", "cek"},
			levels: [3]string{
				"Menerima jawaban AI apa adanya tanpa memeriksa kebenarannya.",
				"Menyebut perlunya pemeriksaan tetapi tidak menunjukkan sumber atau cara memeriksa.",
				"Memeriksa klaim AI dengan sumber yang jelas seperti buku teks atau jurnal dan menyebut hasilnya.",
			},
			pool: [3][]string{
				{"Jawaban dari ChatGPT sudah jelas dan saya langsung memakainya.", "Saya merasa penjelasan itu cukup baik untuk dipakai."},
				{"Saya merasa perlu mengecek lagi jawaban tersebut agar lebih yakin.", "Sebaiknya informasi dari AI diperiksa dulu sebelum dipakai."},
				{"Saya memverifikasi definisi normalisasi dengan membandingkannya ke buku teks basis data dan sumber jurnal yang saya temukan.", "Setelah saya periksa pada referensi kuliah, penjelasan bentuk normal kedua ternyata sesuai dengan sumber."},
			},
		},
		{
			name:     "Mengidentifikasi kelemahan atau bias jawaban AI",
			keywords: []string{"kelemahan", "keliru", "bias", "kurang", "salah", "terbatas", "tidak lengkap"},
			levels: [3]string{
				"Tidak menunjukkan kelemahan apa pun pada jawaban AI.",
				"Menyebut adanya kekurangan secara umum tanpa menjelaskan bagian yang bermasalah.",
				"Menunjuk bagian jawaban yang keliru atau tidak lengkap dan menjelaskan alasannya.",
			},
			pool: [3][]string{
				{"Menurut saya tidak ada masalah pada jawaban tersebut.", "Semua isi jawaban terlihat benar."},
				{"Ada beberapa hal yang kurang dari jawaban itu menurut saya.", "Jawaban AI mungkin saja kurang tepat di beberapa bagian."},
				{"Kelemahan jawaban AI terletak pada contoh normalisasi yang keliru karena tabelnya masih memuat ketergantungan parsial.", "Jawaban itu tidak lengkap sebab tidak membahas bentuk normal Boyce-Codd dan alasan denormalisasi."},
			},
		},
		{
			name:     "Mengajukan alternatif atau pertanyaan lanjutan",
			keywords: []string{"alternatif", "pertanyaan", "bandingkan", "pendekatan", "lain", "lanjutan"},
			levels: [3]string{
				"Tidak mengajukan alternatif atau pertanyaan lanjutan.",
				"Mengajukan pertanyaan lanjutan yang umum tanpa arah yang jelas.",
				"Mengajukan alternatif atau pertanyaan lanjutan yang spesifik dan membandingkannya dengan jawaban AI.",
			},
			pool: [3][]string{
				{"Saya tidak punya pertanyaan lain setelah membaca jawaban itu.", "Penjelasannya sudah cukup bagi saya."},
				{"Mungkin masih ada pertanyaan lain yang bisa ditanyakan nanti.", "Saya ingin bertanya lebih lanjut kalau ada waktu."},
				{"Saya mengajukan pertanyaan lanjutan tentang kapan denormalisasi lebih tepat dan membandingkan pendekatan itu dengan jawaban AI.", "Sebagai alternatif, saya bandingkan pendekatan lain seperti desain skema bintang untuk kebutuhan laporan."},
			},
		},
		{
			name:     "Menyusun kesimpulan sendiri yang beralasan",
			keywords: []string{"kesimpulan", "alasan", "karena", "oleh sebab itu", "menurut saya", "simpulan"},
			levels: [3]string{
				"Tidak menyusun kesimpulan sendiri.",
				"Menyusun kesimpulan tanpa alasan yang jelas.",
				"Menyusun kesimpulan sendiri yang disertai alasan berdasarkan hasil pemeriksaan.",
			},
			pool: [3][]string{
				{"Jadi jawaban AI saya pakai seluruhnya.", "Tugas ini selesai dengan memakai jawaban tersebut."},
				{"Kesimpulan saya, jawabannya lumayan baik.", "Secara keseluruhan hasilnya bisa dipakai."},
				{"Kesimpulan saya, jawaban AI dapat dipakai sebagai kerangka karena tiga bentuk normal pertama benar, tetapi contohnya perlu saya perbaiki sendiri.", "Menurut saya hasil akhir harus memadukan penjelasan AI dengan buku teks karena sumber itu menutup bagian yang kurang."},
			},
		},
	}
}

// SeedDemo mengisi basis data kosong dengan akun, satu tugas, respons sintetis, dan penilaian.
// Mengembalikan jumlah akun yang dibuat (0 bila basis data sudah berisi).
func SeedDemo(st *Store, srv *Server) (int, error) {
	created := 0
	err := st.Update(func(db *DB) error {
		if len(db.Users) > 0 {
			return nil
		}
		add := func(name, email, role string) *User {
			u := &User{ID: db.newID(), Name: name, Email: email, Role: role}
			u.Salt, u.Hash = hashPassword("password")
			if role == "mahasiswa" {
				u.Code = participantCode(u.ID)
			}
			db.Users = append(db.Users, u)
			created++
			return u
		}
		add("Admin Demo", "admin@vera.test", "admin")
		d1 := add("Dosen Demo 1", "dosen@vera.test", "dosen")
		d2 := add("Dosen Demo 2", "dosen2@vera.test", "dosen")
		var students []*User
		for i := 1; i <= 12; i++ {
			students = append(students, add(fmt.Sprintf("Mahasiswa Demo %02d", i), fmt.Sprintf("mhs%02d@vera.test", i), "mahasiswa"))
		}

		a := &Assignment{
			ID: db.newID(), OwnerID: d1.ID,
			Title:       "Evaluasi penjelasan normalisasi basis data dari ChatGPT (DEMO)",
			Description: "Data demo sintetis untuk mencoba alur sistem. Bukan data penelitian.",
			Prompt:      "Bacalah output AI di atas. Tulis evaluasi Anda: apa yang Anda periksa, kelemahan yang Anda temukan, pertanyaan atau alternatif yang Anda ajukan, dan kesimpulan Anda.",
			MaxChars:    3000,
		}
		a.Outputs = []AIOutput{{ID: db.newID(), Title: "Jawaban ChatGPT tentang normalisasi", Content: "Normalisasi adalah proses menata tabel agar redundansi berkurang. Bentuk normal pertama menghapus atribut berulang, bentuk normal kedua menghapus ketergantungan parsial, dan bentuk normal ketiga menghapus ketergantungan transitif. Contoh: tabel pesanan dipecah menjadi tabel pelanggan dan tabel produk."}}
		inds := demoIndicators()
		for _, di := range inds {
			a.Indicators = append(a.Indicators, Indicator{ID: db.newID(), Name: di.name, Keywords: di.keywords, Levels: di.levels})
		}
		db.Assignments = append(db.Assignments, a)

		for i, stu := range students {
			var parts []string
			intended := make([]int, len(inds))
			for k, di := range inds {
				lv := (i + k) % 3
				intended[k] = lv
				parts = append(parts, di.pool[lv][(i/3)%len(di.pool[lv])])
			}
			resp := &Response{ID: db.newID(), AssignmentID: a.ID, Code: stu.Code, Content: strings.Join(parts, " "), SubmittedAt: time.Now().Add(-time.Duration(12-i) * time.Hour)}
			db.Responses = append(db.Responses, resp)
			if err := srv.analyzeInto(a, resp); err != nil {
				return err
			}
			for k, ind := range a.Indicators {
				db.SetHuman(resp.ID, ind.ID, d1.ID, intended[k])
				second := intended[k]
				if (i+k)%4 == 0 { // sebagian penilaian kedua bergeser satu tingkat
					if second < 2 {
						second++
					} else {
						second--
					}
				}
				db.SetHuman(resp.ID, ind.ID, d2.ID, second)
				if second != intended[k] && i%2 == 0 {
					db.SetFinal(Final{ResponseID: resp.ID, IndicatorID: ind.ID, Level: intended[k], DecidedBy: d1.ID, Note: "Demo: diputuskan mengikuti penilai 1."})
				}
			}
		}
		return nil
	})
	return created, err
}
