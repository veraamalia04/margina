package main

import (
	"html"
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

type dashAdmin struct {
	Admin, Dosen, Mahasiswa, Tugas, Respons int
}

type dashDosen struct {
	Tugas, Respons, BelumDinilai, PerluKeputusan int
	Rows                                         []assignmentRow
}

type dashStudent struct {
	Rows  []studentRow
	Done  int
	Total int
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, u *User) {
	s.st.View(func(db *DB) {
		switch u.Role {
		case "admin":
			d := dashAdmin{Tugas: len(db.Assignments), Respons: len(db.Responses)}
			for _, x := range db.Users {
				switch x.Role {
				case "admin":
					d.Admin++
				case "dosen":
					d.Dosen++
				default:
					d.Mahasiswa++
				}
			}
			s.render(w, r, u, "dashboard_admin", "Beranda", d, 200)
		case "dosen":
			d := dashDosen{Tugas: len(db.Assignments)}
			for _, a := range db.Assignments {
				_, pending := db.Reference(a)
				d.PerluKeputusan += len(pending)
				rs := db.ResponsesFor(a.ID)
				d.Respons += len(rs)
				for _, resp := range rs {
					for _, ind := range a.Indicators {
						mine := false
						for _, h := range db.HumansFor(resp.ID, ind.ID) {
							if h.RaterID == u.ID {
								mine = true
							}
						}
						if !mine {
							d.BelumDinilai++
						}
					}
				}
				d.Rows = append(d.Rows, assignmentRow{*a, len(rs)})
			}
			s.render(w, r, u, "dashboard_dosen", "Beranda", d, 200)
		default:
			d := dashStudent{}
			for _, a := range db.Assignments {
				row := studentRow{A: *a, Ready: len(a.Indicators) > 0}
				if resp := db.ResponseOf(a.ID, u.Code); resp != nil {
					row.ResponseID = resp.ID
					d.Done++
				}
				d.Rows = append(d.Rows, row)
			}
			d.Total = len(d.Rows)
			s.render(w, r, u, "dashboard_student", "Beranda", d, 200)
		}
	})
}

// highlight menyorot kalimat bukti di dalam teks respons (aman dari XSS: semua segmen di-escape).
func tagOf(inds []Indicator, id int) string {
	for i, x := range inds {
		if x.ID == id {
			return string(rune('A' + i%26))
		}
	}
	return "?"
}

func highlight(content string, ans []Analysis, inds []Indicator) template.HTML {
	type span struct {
		a, b, lv int
		tag      string
	}
	var sp []span
	for _, an := range ans {
		ev := strings.TrimSpace(an.Evidence)
		if an.Level == 0 || ev == "" {
			continue
		}
		if i := strings.Index(content, ev); i >= 0 {
			sp = append(sp, span{i, i + len(ev), an.Level, tagOf(inds, an.IndicatorID)})
		}
	}
	sort.Slice(sp, func(i, j int) bool { return sp[i].a < sp[j].a })
	var sb strings.Builder
	pos, n := 0, 0
	for _, x := range sp {
		if x.a < pos { // tumpang tindih: lewati
			continue
		}
		sb.WriteString(html.EscapeString(content[pos:x.a]))
		cls := "ev1"
		if x.lv == 2 {
			cls = "ev2"
		}
		sb.WriteString(`<mark class="` + cls + `" style="--i:` + strconv.Itoa(n) + `">` + html.EscapeString(content[x.a:x.b]) + `</mark><b class="tg" title="Aspek ` + x.tag + `">` + x.tag + `</b>`)
		pos = x.b
		n++
	}
	sb.WriteString(html.EscapeString(content[pos:]))
	return template.HTML(sb.String())
}

// ---------- Ganti kata sandi (semua peran) ----------

func (s *Server) passwordForm(w http.ResponseWriter, r *http.Request, u *User) {
	s.render(w, r, u, "password", "Ganti kata sandi", map[string]any{}, 200)
}

func (s *Server) passwordSave(w http.ResponseWriter, r *http.Request, u *User) {
	cur, n1, n2 := r.FormValue("current"), r.FormValue("new"), r.FormValue("again")
	var errs []string
	if !checkPassword(u, cur) {
		errs = append(errs, "Kata sandi lama salah.")
	}
	if len(n1) < 8 {
		errs = append(errs, "Kata sandi baru minimal 8 karakter.")
	}
	if n1 != n2 {
		errs = append(errs, "Pengulangan kata sandi baru tidak sama.")
	}
	if len(errs) > 0 {
		s.render(w, r, u, "password", "Ganti kata sandi", map[string]any{"Errors": errs}, http.StatusUnprocessableEntity)
		return
	}
	_ = s.st.Update(func(db *DB) error {
		if x := db.User(u.ID); x != nil {
			x.Salt, x.Hash = hashPassword(n1)
		}
		return nil
	})
	flash(w, "ok", "Kata sandi berhasil diganti.")
	redirect(w, r, "/dashboard")
}

// reanalyzeAll menjalankan ulang analisis untuk semua respons satu tugas
// (mis. setelah indikator atau rubrik diubah).
func (s *Server) reanalyzeAll(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	n, bad := 0, 0
	found := false
	_ = s.st.Update(func(db *DB) error {
		a := db.Assignment(id)
		if a == nil {
			return nil
		}
		found = true
		for _, resp := range db.ResponsesFor(id) {
			if s.analyzeInto(a, resp) != nil {
				bad++
			} else {
				n++
			}
		}
		return nil
	})
	if !found {
		s.notFound(w, r)
		return
	}
	if bad > 0 {
		flash(w, "err", "Sebagian respons gagal dianalisis ulang.")
	} else {
		flash(w, "ok", "Analisis ulang selesai untuk "+itoa(n)+" respons.")
	}
	redirect(w, r, "/dosen/assignments/"+itoa(id))
}
