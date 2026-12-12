package main

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"vera/analyzer"
)

// ---------- Masuk dan keluar (KF-01) ----------

func (s *Server) loginForm(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		ok := false
		s.st.View(func(db *DB) { _, ok = parseSession(db.Secret, c.Value) })
		if ok {
			redirect(w, r, "/dashboard")
			return
		}
	}
	s.render(w, r, nil, "login", "Masuk", map[string]any{"Email": ""}, 200)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	pw := r.FormValue("password")
	fail := func(status int, msg string) {
		s.render(w, r, nil, "login", "Masuk", map[string]any{"Email": email, "Error": msg}, status)
	}
	if s.loginBlocked(clientIP(r)) {
		fail(http.StatusTooManyRequests, "Terlalu banyak percobaan. Coba lagi satu menit lagi.")
		return
	}
	if email == "" || pw == "" {
		fail(http.StatusUnprocessableEntity, "Email dan kata sandi wajib diisi.")
		return
	}
	var u *User
	var secret string
	s.st.View(func(db *DB) {
		secret = db.Secret
		if x := db.UserByEmail(email); x != nil {
			cp := *x
			u = &cp
		}
	})
	ok := false
	if u != nil {
		ok = checkPassword(u, pw)
	} else {
		pbkdf2SHA256([]byte(pw), []byte("dummy-salt-dummy"), hashIter, 32) // samakan waktu
	}
	if !ok {
		s.loginFail(clientIP(r))
		fail(http.StatusUnauthorized, "Email atau kata sandi salah.")
		return
	}
	setCookie(w, sessionCookie, makeSession(secret, u.ID, 12*time.Hour), 12*3600)
	redirect(w, r, "/dashboard")
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, u *User) {
	setCookie(w, sessionCookie, "", -1)
	redirect(w, r, "/login")
}

// ---------- Pengelolaan akun (KF-01, admin) ----------

type userForm struct {
	User   User
	IsNew  bool
	Errors []string
}

func (s *Server) usersIndex(w http.ResponseWriter, r *http.Request, u *User) {
	s.st.View(func(db *DB) {
		users := append([]*User{}, db.Users...)
		sort.Slice(users, func(i, j int) bool {
			if users[i].Role != users[j].Role {
				return users[i].Role < users[j].Role
			}
			return users[i].Name < users[j].Name
		})
		s.render(w, r, u, "users_index", "Akun", users, 200)
	})
}

func (s *Server) userForm(w http.ResponseWriter, r *http.Request, u *User) {
	f := userForm{User: User{Role: "mahasiswa"}, IsNew: true}
	if id := idParam(r, "id"); id != 0 {
		var found bool
		s.st.View(func(db *DB) {
			if x := db.User(id); x != nil {
				f.User, f.IsNew, found = *x, false, true
			}
		})
		if !found {
			s.notFound(w, r)
			return
		}
	}
	s.render(w, r, u, "user_form", "Akun", f, 200)
}

func validRole(r string) bool { return r == "admin" || r == "dosen" || r == "mahasiswa" }

func (s *Server) userSave(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	in := User{
		ID:    id,
		Name:  strings.TrimSpace(r.FormValue("name")),
		Email: strings.ToLower(strings.TrimSpace(r.FormValue("email"))),
		Role:  r.FormValue("role"),
	}
	pw := r.FormValue("password")
	var errs []string
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 120 {
		errs = append(errs, "Nama wajib diisi (maksimal 120 karakter).")
	}
	if !strings.Contains(in.Email, "@") || len(in.Email) > 190 {
		errs = append(errs, "Email tidak valid.")
	}
	if !validRole(in.Role) {
		errs = append(errs, "Peran tidak valid.")
	}
	if (id == 0 && len(pw) < 8) || (pw != "" && len(pw) < 8) {
		errs = append(errs, "Kata sandi minimal 8 karakter.")
	}
	if len(errs) == 0 {
		err := s.st.Update(func(db *DB) error {
			if other := db.UserByEmail(in.Email); other != nil && other.ID != id {
				errs = append(errs, "Email sudah dipakai.")
				return nil
			}
			target := db.User(id)
			if id != 0 && target == nil {
				errs = append(errs, "Akun tidak ditemukan.")
				return nil
			}
			if target == nil {
				target = &User{ID: db.newID()}
				db.Users = append(db.Users, target)
			}
			target.Name, target.Email, target.Role = in.Name, in.Email, in.Role
			if pw != "" {
				target.Salt, target.Hash = hashPassword(pw)
			}
			if target.Role == "mahasiswa" && target.Code == "" {
				target.Code = participantCode(target.ID)
			}
			return nil
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
	}
	if len(errs) > 0 {
		s.render(w, r, u, "user_form", "Akun", userForm{User: in, IsNew: id == 0, Errors: errs}, http.StatusUnprocessableEntity)
		return
	}
	if id == 0 {
		flash(w, "ok", "Akun berhasil dibuat.")
	} else {
		flash(w, "ok", "Akun diperbarui.")
	}
	redirect(w, r, "/admin/users")
}

func (s *Server) userDelete(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	msg := ""
	_ = s.st.Update(func(db *DB) error {
		target := db.User(id)
		if target == nil {
			msg = "Akun tidak ditemukan."
			return nil
		}
		if id == u.ID {
			msg = "Akun yang sedang dipakai tidak bisa dihapus."
			return nil
		}
		if target.Role == "admin" {
			n := 0
			for _, x := range db.Users {
				if x.Role == "admin" {
					n++
				}
			}
			if n <= 1 {
				msg = "Admin terakhir tidak bisa dihapus."
				return nil
			}
		}
		// jangan menghapus akun yang sudah punya data penelitian: kode partisipan dan skor penilai harus tetap utuh
		if target.Code != "" {
			for _, x := range db.Responses {
				if x.Code == target.Code {
					msg = "Mahasiswa ini sudah mengirim respons, jadi akunnya dipertahankan agar data penelitian tetap utuh."
					return nil
				}
			}
		}
		for _, h := range db.Humans {
			if h.RaterID == id {
				msg = "Dosen ini sudah memberi penilaian, jadi akunnya dipertahankan agar data penelitian tetap utuh."
				return nil
			}
		}
		for _, f := range db.Finals {
			if f.DecidedBy == id {
				msg = "Dosen ini sudah memberi keputusan akhir, jadi akunnya dipertahankan agar data penelitian tetap utuh."
				return nil
			}
		}
		for i, x := range db.Users {
			if x.ID == id {
				db.Users = append(db.Users[:i], db.Users[i+1:]...)
				break
			}
		}
		return nil
	})
	if msg != "" {
		flash(w, "err", msg)
	} else {
		flash(w, "ok", "Akun dihapus.")
	}
	redirect(w, r, "/admin/users")
}

func participantCode(id int) string { return "P-" + leftPad(id, 4) }

func leftPad(n, width int) string {
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

// analyzeInto menjalankan analisis dan menyimpan hasil pada respons (KF-04, KF-05).
func (s *Server) analyzeInto(a *Assignment, resp *Response) error {
	inds := make([]analyzer.Indicator, len(a.Indicators))
	for i, x := range a.Indicators {
		inds[i] = analyzer.Indicator{ID: x.ID, Name: x.Name, Keywords: x.Keywords, Levels: x.Levels}
	}
	if len(inds) == 0 {
		return nil
	}
	out, err := analyzer.Analyze(resp.Content, inds, s.th)
	if err != nil {
		return err
	}
	resp.Analyses = resp.Analyses[:0:0]
	for _, r := range out.Results {
		resp.Analyses = append(resp.Analyses, Analysis{
			IndicatorID: r.IndicatorID, Level: r.Level, Evidence: r.Evidence,
			Score1: r.Score1, Score2: r.Score2, Confidence: r.Confidence, Version: out.ModelVersion,
		})
	}
	return nil
}
