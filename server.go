package main

import (
	"bytes"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"vera/analyzer"
)

//go:embed templates/*.html
var tplFS embed.FS

//go:embed static
var staticRoot embed.FS
var staticFS = staticRoot

type Server struct {
	st     *Store
	pages  map[string]*template.Template
	mux    *http.ServeMux
	th     analyzer.Thresholds
	secret string

	hmu   sync.Mutex
	fails map[string][]time.Time // percobaan masuk yang GAGAL per IP
}

// Page adalah data yang diteruskan ke semua templat.
type Page struct {
	Title     string
	User      *User
	Flash     string
	FlashKind string
	CSRF      string
	Data      any
	Path      string
}

var levelLabels = [3]string{"Belum tampak", "Berkembang", "Kuat"}

func itoa(n int) string { return strconv.Itoa(n) }

func decimal(v float64, d int) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', d, 64), ".", ",", 1)
}

var funcs = template.FuncMap{
	"levelLabel": func(l int) string {
		if l < 0 || l > 2 {
			return "?"
		}
		return levelLabels[l]
	},
	"badge": func(l int) string {
		return [3]string{"bg-stone-200 text-stone-700", "bg-amber-100 text-amber-800", "bg-emerald-100 text-emerald-800"}[l%3]
	},
	"dec":       func(v float64) string { return decimal(v, 3) },
	"pct":       func(v float64) string { return decimal(v*100, 1) + " %" },
	"highlight": highlight,
	"tag":       tagOf,
	"has":       strings.HasPrefix,
	"dict": func(kv ...any) map[string]any {
		m := map[string]any{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	},
	"chosen":  func(m map[int]int, id, i int) bool { v, ok := m[id]; return ok && v == i },
	"add":     func(a, b int) int { return a + b },
	"join":    strings.Join,
	"tanggal": func(t time.Time) string { return t.Local().Format("02-01-2006 15:04") },
}

func NewServer(st *Store, th analyzer.Thresholds) (*Server, error) {
	s := &Server{st: st, th: th, pages: map[string]*template.Template{}, mux: http.NewServeMux(), fails: map[string][]time.Time{}}
	st.View(func(db *DB) { s.secret = db.Secret })
	entries, err := tplFS.ReadDir("templates")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".html")
		if name == "layout" {
			continue
		}
		t, err := template.New("layout").Funcs(funcs).ParseFS(tplFS, "templates/layout.html", "templates/"+e.Name())
		if err != nil {
			return nil, fmt.Errorf("templat %s: %w", name, err)
		}
		s.pages[name] = t
	}
	s.routes()
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "same-origin")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, u *User, name, title string, data any, status int) {
	p := Page{Title: title, User: u, Data: data, Path: r.URL.Path}
	if c, err := r.Cookie("margina_flash"); err == nil && c.Value != "" {
		if raw, err := base64.RawURLEncoding.DecodeString(c.Value); err == nil {
			p.FlashKind, p.Flash, _ = strings.Cut(string(raw), "|")
			if p.FlashKind != "ok" {
				p.FlashKind, p.Flash = "err", p.Flash+""
			}
		}
		setCookie(w, "margina_flash", "", -1)
	}
	if c, err := r.Cookie(sessionCookie); err == nil && u != nil {
		p.CSRF = csrfToken(s.secret, c.Value)
	}
	t, ok := s.pages[name]
	if !ok {
		http.Error(w, "templat tidak ditemukan: "+name, 500)
		return
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", p); err != nil {
		http.Error(w, "galat templat: "+err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func flash(w http.ResponseWriter, kind, msg string) {
	setCookie(w, "margina_flash", base64.RawURLEncoding.EncodeToString([]byte(kind+"|"+msg)), 30)
}

func redirect(w http.ResponseWriter, r *http.Request, url string) {
	http.Redirect(w, r, url, http.StatusSeeOther)
}

// currentUser membaca pengguna dari cookie sesi (nil bila tidak masuk).
func (s *Server) currentUser(r *http.Request) *User {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil
	}
	var u *User
	s.st.View(func(db *DB) {
		if uid, ok := parseSession(s.secret, c.Value); ok {
			if x := db.User(uid); x != nil {
				cp := *x
				u = &cp
			}
		}
	})
	return u
}

func (s *Server) errorPage(w http.ResponseWriter, r *http.Request, status int, title, msg string) {
	s.render(w, r, s.currentUser(r), "error", title, map[string]any{"Status": status, "Msg": msg}, status)
}

func (s *Server) forbidden(w http.ResponseWriter, r *http.Request) {
	s.errorPage(w, r, http.StatusForbidden, "Ups, ini bukan area kamu", "Halaman ini hanya bisa dibuka oleh pemiliknya atau peran yang sesuai.")
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.errorPage(w, r, http.StatusNotFound, "Halaman tidak ketemu", "Alamatnya mungkin salah, atau datanya sudah dihapus.")
}

func idParam(r *http.Request, name string) int {
	n, _ := strconv.Atoi(r.PathValue(name))
	return n
}

// auth membungkus handler: wajib masuk, cek peran, dan cek CSRF pada metode POST.
func (s *Server) auth(roles []string, h func(w http.ResponseWriter, r *http.Request, u *User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			redirect(w, r, "/login")
			return
		}
		var u *User
		var secret string
		s.st.View(func(db *DB) {
			secret = db.Secret
			if uid, ok := parseSession(db.Secret, c.Value); ok {
				if x := db.User(uid); x != nil {
					cp := *x
					u = &cp
				}
			}
		})
		if u == nil {
			setCookie(w, sessionCookie, "", -1)
			redirect(w, r, "/login")
			return
		}
		if len(roles) > 0 {
			ok := false
			for _, ro := range roles {
				if u.Role == ro {
					ok = true
				}
			}
			if !ok {
				s.forbidden(w, r)
				return
			}
		}
		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil || r.FormValue("_csrf") != csrfToken(secret, c.Value) {
				s.errorPage(w, r, http.StatusForbidden, "Sesi formulir kedaluwarsa", "Muat ulang halaman lalu coba lagi.")
				return
			}
		}
		h(w, r, u)
	}
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func (s *Server) recentFails(ip string) []time.Time {
	now := time.Now()
	var keep []time.Time
	for _, t := range s.fails[ip] {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	return keep
}

// loginBlocked: 10 percobaan GAGAL per menit per IP. Login yang berhasil tidak dihitung,
// sehingga satu kelas di jaringan kampus yang sama tidak saling memblokir.
func (s *Server) loginBlocked(ip string) bool {
	s.hmu.Lock()
	defer s.hmu.Unlock()
	return len(s.recentFails(ip)) >= 10
}

func (s *Server) loginFail(ip string) {
	s.hmu.Lock()
	defer s.hmu.Unlock()
	s.fails[ip] = append(s.recentFails(ip), time.Now())
}

func (s *Server) routes() {
	all := []string(nil)
	adm := []string{"admin"}
	dos := []string{"dosen"}
	mhs := []string{"mahasiswa"}
	ad := []string{"admin", "dosen"}
	m := s.mux

	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { redirect(w, r, "/dashboard") })
	m.HandleFunc("GET /login", s.loginForm)
	m.HandleFunc("POST /login", s.login)
	m.HandleFunc("POST /logout", s.auth(all, s.logout))
	m.HandleFunc("GET /dashboard", s.auth(all, s.dashboard))
	m.HandleFunc("GET /akun/sandi", s.auth(all, s.passwordForm))
	m.HandleFunc("POST /akun/sandi", s.auth(all, s.passwordSave))
	m.Handle("GET /static/", http.FileServerFS(staticFS))

	m.HandleFunc("GET /admin/users", s.auth(adm, s.usersIndex))
	m.HandleFunc("GET /admin/users/new", s.auth(adm, s.userForm))
	m.HandleFunc("POST /admin/users", s.auth(adm, s.userSave))
	m.HandleFunc("GET /admin/users/{id}/edit", s.auth(adm, s.userForm))
	m.HandleFunc("POST /admin/users/{id}", s.auth(adm, s.userSave))
	m.HandleFunc("POST /admin/users/{id}/delete", s.auth(adm, s.userDelete))

	m.HandleFunc("GET /dosen/assignments", s.auth(dos, s.assignmentsIndex))
	m.HandleFunc("GET /dosen/assignments/new", s.auth(dos, s.assignmentForm))
	m.HandleFunc("POST /dosen/assignments", s.auth(dos, s.assignmentSave))
	m.HandleFunc("GET /dosen/assignments/{id}", s.auth(dos, s.assignmentShow))
	m.HandleFunc("GET /dosen/assignments/{id}/edit", s.auth(dos, s.assignmentForm))
	m.HandleFunc("POST /dosen/assignments/{id}", s.auth(dos, s.assignmentSave))
	m.HandleFunc("POST /dosen/assignments/{id}/delete", s.auth(dos, s.assignmentDelete))
	m.HandleFunc("POST /dosen/assignments/{id}/reanalyze", s.auth(dos, s.reanalyzeAll))
	m.HandleFunc("POST /dosen/assignments/{id}/outputs", s.auth(dos, s.outputAdd))
	m.HandleFunc("POST /dosen/assignments/{id}/outputs/{oid}/delete", s.auth(dos, s.outputDelete))
	m.HandleFunc("POST /dosen/assignments/{id}/indicators", s.auth(dos, s.indicatorSave))
	m.HandleFunc("POST /dosen/assignments/{id}/indicators/{iid}", s.auth(dos, s.indicatorSave))
	m.HandleFunc("POST /dosen/assignments/{id}/indicators/{iid}/delete", s.auth(dos, s.indicatorDelete))

	m.HandleFunc("GET /dosen/assignments/{id}/responses", s.auth(dos, s.responsesIndex))
	m.HandleFunc("GET /dosen/responses/{rid}", s.auth(dos, s.responseShow))
	m.HandleFunc("POST /dosen/responses/{rid}/reanalyze", s.auth(dos, s.reanalyze))
	m.HandleFunc("GET /dosen/responses/{rid}/rate", s.auth(dos, s.rateForm))
	m.HandleFunc("POST /dosen/responses/{rid}/rate", s.auth(dos, s.rateSave))
	m.HandleFunc("GET /dosen/responses/{rid}/adjudicate", s.auth(dos, s.adjudicateForm))
	m.HandleFunc("POST /dosen/responses/{rid}/adjudicate", s.auth(dos, s.adjudicateSave))
	m.HandleFunc("GET /dosen/assignments/{id}/comparison", s.auth(dos, s.comparison))
	m.HandleFunc("GET /assignments/{id}/export", s.auth(ad, s.export))

	m.HandleFunc("GET /mahasiswa/assignments", s.auth(mhs, s.studentAssignments))
	m.HandleFunc("GET /mahasiswa/assignments/{id}", s.auth(mhs, s.studentAssignment))
	m.HandleFunc("POST /mahasiswa/assignments/{id}/response", s.auth(mhs, s.studentSubmit))
	m.HandleFunc("GET /mahasiswa/responses/{rid}", s.auth(mhs, s.studentResult))
}
