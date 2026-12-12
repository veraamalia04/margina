package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type studentRow struct {
	A          Assignment
	ResponseID int
	Ready      bool
}

func (s *Server) studentAssignments(w http.ResponseWriter, r *http.Request, u *User) {
	s.st.View(func(db *DB) {
		var rows []studentRow
		for _, a := range db.Assignments {
			row := studentRow{A: *a, Ready: len(a.Indicators) > 0}
			if resp := db.ResponseOf(a.ID, u.Code); resp != nil {
				row.ResponseID = resp.ID
			}
			rows = append(rows, row)
		}
		s.render(w, r, u, "student_assignments", "Tugas", rows, 200)
	})
}

type studentForm struct {
	A          Assignment
	Content    string
	ResponseID int
	Errors     []string
}

func (s *Server) studentAssignment(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	found := false
	s.st.View(func(db *DB) {
		a := db.Assignment(id)
		if a == nil {
			return
		}
		found = true
		f := studentForm{A: *a}
		if resp := db.ResponseOf(a.ID, u.Code); resp != nil {
			f.ResponseID = resp.ID
		}
		s.render(w, r, u, "student_assignment", a.Title, f, 200)
	})
	if !found {
		s.notFound(w, r)
	}
}

// studentSubmit memvalidasi, menyimpan, lalu menganalisis respons (KF-03, KF-04).
func (s *Server) studentSubmit(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	content := strings.TrimSpace(normalizeNL(r.FormValue("content")))
	var a Assignment
	exists := false
	s.st.View(func(db *DB) {
		if x := db.Assignment(id); x != nil {
			a, exists = *x, true
		}
	})
	if !exists {
		s.notFound(w, r)
		return
	}
	var errs []string
	switch n := utf8.RuneCountInString(content); {
	case content == "":
		errs = append(errs, "Respons wajib diisi.")
	case n > a.MaxChars:
		errs = append(errs, "Respons melebihi batas "+strconv.Itoa(a.MaxChars)+" karakter.")
	}
	if len(a.Indicators) == 0 {
		errs = append(errs, "Tugas ini belum siap: dosen belum menambahkan indikator penilaian.")
	}
	if u.Code == "" {
		errs = append(errs, "Akun belum memiliki kode partisipan.")
	}
	var respID int
	analysisFailed := false
	if len(errs) == 0 {
		_ = s.st.Update(func(db *DB) error {
			if db.ResponseOf(id, u.Code) != nil {
				errs = append(errs, "Respons untuk tugas ini sudah dikirim.")
				return nil
			}
			resp := &Response{ID: db.newID(), AssignmentID: id, Code: u.Code, Content: content, SubmittedAt: time.Now()}
			db.Responses = append(db.Responses, resp)
			respID = resp.ID
			analysisFailed = s.analyzeInto(db.Assignment(id), resp) != nil
			return nil
		})
	}
	if len(errs) > 0 {
		s.render(w, r, u, "student_assignment", a.Title, studentForm{A: a, Content: content, Errors: errs}, http.StatusUnprocessableEntity)
		return
	}
	if analysisFailed { // respons tetap tersimpan, analisis dapat diulang dosen
		flash(w, "err", "Respons terkirim, tetapi analisis belum dapat dijalankan.")
		redirect(w, r, "/mahasiswa/responses/"+strconv.Itoa(respID))
		return
	}
	flash(w, "ok", "Respons terkirim dan dianalisis.")
	redirect(w, r, "/mahasiswa/responses/"+strconv.Itoa(respID))
}

type indicatorResult struct {
	Ind      Indicator
	Analysis *Analysis
	Next     string // deskripsi rubrik tingkat berikutnya (tips naik tingkat)
}

type studentResult struct {
	A        Assignment
	Resp     Response
	Results  []indicatorResult
	Total    int
	Max      int
	Pct      int
	Headline string
	Sub      string
	Done     bool
	Marks    int
}

func (s *Server) studentResult(w http.ResponseWriter, r *http.Request, u *User) {
	rid := idParam(r, "rid")
	status := 0
	s.st.View(func(db *DB) {
		resp := db.Response(rid)
		if resp == nil {
			status = 404
			return
		}
		if resp.Code != u.Code { // hanya pemilik respons
			status = 403
			return
		}
		a := db.Assignment(resp.AssignmentID)
		if a == nil {
			status = 404
			return
		}
		v := studentResult{A: *a, Resp: *resp}
		for _, ind := range a.Indicators {
			an := resp.Analysis(ind.ID)
			res := indicatorResult{Ind: ind, Analysis: an}
			if an != nil && an.Level >= 0 && an.Level < 2 {
				res.Next = ind.Levels[an.Level+1]
			}
			v.Results = append(v.Results, res)
			if an != nil {
				v.Total += an.Level
				v.Done = true
				if an.Level > 0 && an.Evidence != "" {
					v.Marks++
				}
			}
		}
		v.Max = 2 * len(a.Indicators)
		if v.Max > 0 {
			v.Pct = v.Total * 100 / v.Max
		}
		v.Headline, v.Sub = headline(v.Pct, v.Done)
		s.render(w, r, u, "student_result", "Hasil analisis", v, 200)
	})
	switch status {
	case 403:
		s.forbidden(w, r)
	case 404:
		s.notFound(w, r)
	}
}

func normalizeNL(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

func headline(pct int, done bool) (string, string) {
	switch {
	case !done:
		return "Hasilmu belum siap", "Analisis belum berjalan. Coba lagi nanti ya."
	case pct >= 75:
		return "Keren! Pikiranmu tajam", "Kamu kuat dalam memeriksa dan menimbang jawaban AI."
	case pct >= 50:
		return "Bagus, sudah di jalur yang benar", "Beberapa aspek sudah kuat, sisanya tinggal diasah."
	case pct >= 25:
		return "Awal yang baik", "Kamu sudah mulai kritis. Lihat catatan di pinggir untuk naik tingkat."
	default:
		return "Yuk, mulai lebih kritis", "Jangan langsung percaya AI: periksa, cari kelemahan, lalu simpulkan sendiri."
	}
}
