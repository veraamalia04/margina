package main

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

type assignmentRow struct {
	A          Assignment
	NResponses int
}

func (s *Server) assignmentsIndex(w http.ResponseWriter, r *http.Request, u *User) {
	s.st.View(func(db *DB) {
		var rows []assignmentRow
		for _, a := range db.Assignments {
			rows = append(rows, assignmentRow{*a, len(db.ResponsesFor(a.ID))})
		}
		s.render(w, r, u, "assignments_index", "Tugas", rows, 200)
	})
}

type assignmentForm struct {
	A      Assignment
	IsNew  bool
	Errors []string
}

func (s *Server) assignmentForm(w http.ResponseWriter, r *http.Request, u *User) {
	f := assignmentForm{A: Assignment{MaxChars: 3000}, IsNew: true}
	if id := idParam(r, "id"); id != 0 {
		found := false
		s.st.View(func(db *DB) {
			if a := db.Assignment(id); a != nil {
				f.A, f.IsNew, found = *a, false, true
			}
		})
		if !found {
			s.notFound(w, r)
			return
		}
	}
	s.render(w, r, u, "assignment_form", "Tugas", f, 200)
}

func (s *Server) assignmentSave(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	max, err := strconv.Atoi(strings.TrimSpace(r.FormValue("max_chars")))
	in := Assignment{
		ID: id, Title: strings.TrimSpace(r.FormValue("title")), Description: strings.TrimSpace(r.FormValue("description")),
		Prompt: strings.TrimSpace(r.FormValue("prompt")), MaxChars: max,
	}
	var errs []string
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 200 {
		errs = append(errs, "Judul wajib diisi (maksimal 200 karakter).")
	}
	if err != nil || max < 200 || max > 20000 {
		errs = append(errs, "Batas panjang respons harus antara 200 dan 20000 karakter.")
	}
	if len(errs) > 0 {
		s.render(w, r, u, "assignment_form", "Tugas", assignmentForm{A: in, IsNew: id == 0, Errors: errs}, http.StatusUnprocessableEntity)
		return
	}
	newID := id
	notFound := false
	_ = s.st.Update(func(db *DB) error {
		a := db.Assignment(id)
		if id != 0 && a == nil {
			notFound = true
			return nil
		}
		if a == nil {
			a = &Assignment{ID: db.newID(), OwnerID: u.ID}
			db.Assignments = append(db.Assignments, a)
			newID = a.ID
		}
		a.Title, a.Description, a.Prompt, a.MaxChars = in.Title, in.Description, in.Prompt, in.MaxChars
		return nil
	})
	if notFound {
		s.notFound(w, r)
		return
	}
	flash(w, "ok", "Tugas disimpan. Tambahkan output AI, indikator, dan rubrik.")
	redirect(w, r, "/dosen/assignments/"+strconv.Itoa(newID))
}

func (s *Server) assignmentShow(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	found := false
	s.st.View(func(db *DB) {
		if a := db.Assignment(id); a != nil {
			found = true
			s.render(w, r, u, "assignment_show", a.Title, *a, 200)
		}
	})
	if !found {
		s.notFound(w, r)
	}
}

func (s *Server) assignmentDelete(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	_ = s.st.Update(func(db *DB) error {
		for i, a := range db.Assignments {
			if a.ID == id {
				db.Assignments = append(db.Assignments[:i], db.Assignments[i+1:]...)
				break
			}
		}
		gone := map[int]bool{}
		var keep []*Response
		for _, x := range db.Responses {
			if x.AssignmentID == id {
				gone[x.ID] = true
			} else {
				keep = append(keep, x)
			}
		}
		db.Responses = keep
		var hs []Human
		for _, h := range db.Humans {
			if !gone[h.ResponseID] {
				hs = append(hs, h)
			}
		}
		db.Humans = hs
		var fs []Final
		for _, f := range db.Finals {
			if !gone[f.ResponseID] {
				fs = append(fs, f)
			}
		}
		db.Finals = fs
		return nil
	})
	flash(w, "ok", "Tugas dihapus.")
	redirect(w, r, "/dosen/assignments")
}

func (s *Server) outputAdd(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	title, content := strings.TrimSpace(r.FormValue("title")), strings.TrimSpace(r.FormValue("content"))
	back := "/dosen/assignments/" + strconv.Itoa(id)
	if title == "" || content == "" || utf8.RuneCountInString(content) > 50000 {
		flash(w, "err", "Judul dan isi output AI wajib diisi (isi maksimal 50000 karakter).")
		redirect(w, r, back)
		return
	}
	_ = s.st.Update(func(db *DB) error {
		if a := db.Assignment(id); a != nil {
			a.Outputs = append(a.Outputs, AIOutput{ID: db.newID(), Title: title, Content: content})
		}
		return nil
	})
	flash(w, "ok", "Output AI ditambahkan.")
	redirect(w, r, back)
}

func (s *Server) outputDelete(w http.ResponseWriter, r *http.Request, u *User) {
	id, oid := idParam(r, "id"), idParam(r, "oid")
	_ = s.st.Update(func(db *DB) error {
		if a := db.Assignment(id); a != nil {
			for i, o := range a.Outputs {
				if o.ID == oid {
					a.Outputs = append(a.Outputs[:i], a.Outputs[i+1:]...)
					break
				}
			}
		}
		return nil
	})
	flash(w, "ok", "Output AI dihapus.")
	redirect(w, r, "/dosen/assignments/"+strconv.Itoa(id))
}

func splitKeywords(raw string) []string {
	var out []string
	for _, k := range strings.Split(raw, ",") {
		if k = strings.TrimSpace(k); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// indicatorSave menambah (tanpa iid) atau memperbarui indikator beserta tiga deskripsi rubrik.
func (s *Server) indicatorSave(w http.ResponseWriter, r *http.Request, u *User) {
	id, iid := idParam(r, "id"), idParam(r, "iid")
	back := "/dosen/assignments/" + strconv.Itoa(id)
	name := strings.TrimSpace(r.FormValue("name"))
	var lv [3]string
	ok := name != "" && utf8.RuneCountInString(name) <= 200
	for i := range lv {
		lv[i] = strings.TrimSpace(r.FormValue("level" + strconv.Itoa(i)))
		if lv[i] == "" || utf8.RuneCountInString(lv[i]) > 1000 {
			ok = false
		}
	}
	if !ok {
		flash(w, "err", "Nama indikator dan deskripsi rubrik tingkat 0, 1, dan 2 wajib diisi.")
		redirect(w, r, back)
		return
	}
	kws := splitKeywords(r.FormValue("keywords"))
	_ = s.st.Update(func(db *DB) error {
		a := db.Assignment(id)
		if a == nil {
			return nil
		}
		if iid != 0 {
			if ind := a.Indicator(iid); ind != nil {
				ind.Name, ind.Keywords, ind.Levels = name, kws, lv
			}
			return nil
		}
		a.Indicators = append(a.Indicators, Indicator{ID: db.newID(), Name: name, Keywords: kws, Levels: lv})
		return nil
	})
	flash(w, "ok", "Indikator disimpan.")
	redirect(w, r, back)
}

func (s *Server) indicatorDelete(w http.ResponseWriter, r *http.Request, u *User) {
	id, iid := idParam(r, "id"), idParam(r, "iid")
	_ = s.st.Update(func(db *DB) error {
		if a := db.Assignment(id); a != nil {
			for i, x := range a.Indicators {
				if x.ID == iid {
					a.Indicators = append(a.Indicators[:i], a.Indicators[i+1:]...)
					break
				}
			}
		}
		return nil
	})
	flash(w, "ok", "Indikator dihapus.")
	redirect(w, r, "/dosen/assignments/"+strconv.Itoa(id))
}
