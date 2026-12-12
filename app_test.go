package main

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"vera/analyzer"
)

func init() { hashIter = 1000 }

type env struct {
	t   *testing.T
	st  *Store
	srv *Server
	ts  *httptest.Server
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st, err := OpenStore(filepath.Join(t.TempDir(), "v.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv, err := NewServer(st, analyzer.DefaultThresholds)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SeedDemo(st, srv); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return &env{t, st, srv, ts}
}

type client struct {
	e *env
	c *http.Client
}

func (e *env) client() *client {
	jar, _ := cookiejar.New(nil)
	return &client{e, &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *client) get(path string) (int, string) {
	c.e.t.Helper()
	r, err := c.c.Get(c.e.ts.URL + path)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return r.StatusCode, string(b)
}

var csrfRe = regexp.MustCompile(`name="_csrf" value="([^"]+)"`)

// post mengambil token CSRF dari halaman pageForToken lalu mengirim form.
func (c *client) post(path, pageForToken string, form url.Values) (int, string, string) {
	c.e.t.Helper()
	if pageForToken != "" {
		_, body := c.get(pageForToken)
		m := csrfRe.FindStringSubmatch(body)
		if m == nil {
			c.e.t.Fatalf("token CSRF tidak ada di %s", pageForToken)
		}
		form.Set("_csrf", m[1])
	}
	r, err := c.c.PostForm(c.e.ts.URL+path, form)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return r.StatusCode, string(b), r.Header.Get("Location")
}

func (c *client) login(email, pw string) int {
	code, _, _ := c.post("/login", "", url.Values{"email": {email}, "password": {pw}})
	return code
}

func (e *env) assignment() Assignment {
	var a Assignment
	e.st.View(func(db *DB) { a = *db.Assignments[0] })
	return a
}

// TC-01
func TestTC01LoginBerhasil(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	if code := c.login("dosen@vera.test", "password"); code != 303 {
		t.Fatalf("kode %d", code)
	}
	if code, _ := c.get("/dosen/assignments"); code != 200 {
		t.Fatalf("daftar tugas %d", code)
	}
}

// TC-02
func TestTC02PasswordSalah(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	if code := c.login("dosen@vera.test", "salah-salah"); code != 401 {
		t.Fatalf("kode %d", code)
	}
	if code, _ := c.get("/dosen/assignments"); code != 303 {
		t.Fatalf("harus dialihkan ke login, dapat %d", code)
	}
}

func submit(c *client, aid int, content string) (int, string, string) {
	return c.post("/mahasiswa/assignments/"+strconv.Itoa(aid)+"/response", "/mahasiswa/assignments/"+strconv.Itoa(aid), url.Values{"content": {content}})
}

// TC-03
func TestTC03ResponsKosong(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.login("mhs01@vera.test", "password")
	// mhs01 sudah punya respons demo; pakai akun baru tanpa respons
	_ = e.st.Update(func(db *DB) error {
		u := &User{ID: db.newID(), Name: "Baru", Email: "baru@vera.test", Role: "mahasiswa"}
		u.Code = participantCode(u.ID)
		u.Salt, u.Hash = hashPassword("password")
		db.Users = append(db.Users, u)
		return nil
	})
	c2 := e.client()
	c2.login("baru@vera.test", "password")
	a := e.assignment()
	code, body, _ := submit(c2, a.ID, "   ")
	if code != 422 || !strings.Contains(body, "Respons wajib diisi.") {
		t.Fatalf("kode %d", code)
	}
}

// TC-04
func TestTC04BatasPanjang(t *testing.T) {
	e := newEnv(t)
	a := e.assignment()
	mk := func(email string) *client {
		_ = e.st.Update(func(db *DB) error {
			u := &User{ID: db.newID(), Name: email, Email: email, Role: "mahasiswa"}
			u.Code = participantCode(u.ID)
			u.Salt, u.Hash = hashPassword("password")
			db.Users = append(db.Users, u)
			return nil
		})
		c := e.client()
		c.login(email, "password")
		return c
	}
	long := strings.Repeat("Saya memeriksa sumber jawaban. ", 200)
	over := long[:a.MaxChars+1]
	if code, _, _ := submit(mk("a@vera.test"), a.ID, over); code != 422 {
		t.Fatalf("max+1 harus ditolak, dapat %d", code)
	}
	exact := strings.TrimSpace(long[:a.MaxChars])
	for len([]rune(exact)) < a.MaxChars {
		exact += "x"
	}
	if code, _, _ := submit(mk("b@vera.test"), a.ID, exact); code != 303 {
		t.Fatalf("tepat max harus diterima, dapat %d", code)
	}
}

// TC-05
func TestTC05AnalisisTersimpan(t *testing.T) {
	e := newEnv(t)
	_ = e.st.Update(func(db *DB) error {
		u := &User{ID: db.newID(), Name: "N", Email: "n@vera.test", Role: "mahasiswa"}
		u.Code = participantCode(u.ID)
		u.Salt, u.Hash = hashPassword("password")
		db.Users = append(db.Users, u)
		return nil
	})
	c := e.client()
	c.login("n@vera.test", "password")
	a := e.assignment()
	code, _, loc := submit(c, a.ID, "Saya memverifikasi definisi normalisasi ke buku teks dan jurnal. Kelemahan jawaban AI adalah contoh yang keliru dan tidak lengkap. Kesimpulan saya, jawaban perlu diperbaiki karena sumber menunjukkan hal lain.")
	if code != 303 || !strings.HasPrefix(loc, "/mahasiswa/responses/") {
		t.Fatalf("kode %d loc %s", code, loc)
	}
	e.st.View(func(db *DB) {
		r := db.Responses[len(db.Responses)-1]
		if len(r.Analyses) != len(a.Indicators) {
			t.Fatalf("analisis %d", len(r.Analyses))
		}
		for _, an := range r.Analyses {
			if an.Version == "" {
				t.Fatal("versi model kosong")
			}
		}
	})
	if code, body := c.get(loc); code != 200 || !strings.Contains(body, "Hasil analisis") {
		t.Fatalf("hasil %d", code)
	}
}

// TC-06
func TestTC06BukanPemilik(t *testing.T) {
	e := newEnv(t)
	var other int
	e.st.View(func(db *DB) {
		for _, r := range db.Responses {
			if r.Code != db.UserByEmail("mhs01@vera.test").Code {
				other = r.ID
				return
			}
		}
	})
	c := e.client()
	c.login("mhs01@vera.test", "password")
	if code, _ := c.get("/mahasiswa/responses/" + strconv.Itoa(other)); code != 403 {
		t.Fatalf("kode %d", code)
	}
}

// TC-07
func TestTC07SkorDiLuarRentang(t *testing.T) {
	e := newEnv(t)
	a := e.assignment()
	var rid int
	e.st.View(func(db *DB) { rid = db.Responses[0].ID })
	c := e.client()
	c.login("dosen@vera.test", "password")
	form := url.Values{}
	for _, ind := range a.Indicators {
		form.Set("level_"+strconv.Itoa(ind.ID), "3")
	}
	code, _, _ := c.post("/dosen/responses/"+strconv.Itoa(rid)+"/rate", "/dosen/responses/"+strconv.Itoa(rid)+"/rate", form)
	if code != 422 {
		t.Fatalf("kode %d", code)
	}
}

// TC-08
func TestTC08Perbandingan(t *testing.T) {
	e := newEnv(t)
	a := e.assignment()
	c := e.client()
	c.login("dosen@vera.test", "password")
	code, body := c.get("/dosen/assignments/" + strconv.Itoa(a.ID) + "/comparison")
	if code != 200 || !strings.Contains(body, "Kappa berbobot") || !strings.Contains(body, "Matriks konfusi") {
		t.Fatalf("kode %d", code)
	}
}

func TestMahasiswaTidakBisaHalamanDosen(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.login("mhs01@vera.test", "password")
	for _, p := range []string{"/dosen/assignments", "/admin/users", "/assignments/" + strconv.Itoa(e.assignment().ID) + "/export"} {
		if code, _ := c.get(p); code != 403 {
			t.Fatalf("%s kode %d", p, code)
		}
	}
}

func TestCSRFWajib(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.login("admin@vera.test", "password")
	code, _, _ := c.post("/admin/users", "", url.Values{"name": {"X"}, "email": {"x@v.test"}, "role": {"dosen"}, "password": {"password1"}})
	if code != 403 {
		t.Fatalf("kode %d", code)
	}
}

func TestResponsKeduaDitolak(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.login("mhs01@vera.test", "password")
	code, body, _ := submit(c, e.assignment().ID, "Respons kedua saya.")
	if code != 422 || !strings.Contains(body, "sudah dikirim") {
		t.Fatalf("kode %d", code)
	}
}

func TestFormPenilaianTidakMenampilkanHasilSistem(t *testing.T) {
	e := newEnv(t)
	var rid int
	e.st.View(func(db *DB) { rid = db.Responses[0].ID })
	c := e.client()
	c.login("dosen@vera.test", "password")
	_, body := c.get("/dosen/responses/" + strconv.Itoa(rid) + "/rate")
	if strings.Contains(body, "baseline-go") || strings.Contains(body, "Bukti:") {
		t.Fatal("keluaran sistem bocor di form penilaian")
	}
}

func TestEksporTanpaIdentitasDanFormulaAman(t *testing.T) {
	e := newEnv(t)
	a := e.assignment()
	c := e.client()
	c.login("dosen@vera.test", "password")
	_, body := c.get("/assignments/" + strconv.Itoa(a.ID) + "/export")
	if !strings.Contains(body, "P-") || strings.Contains(body, "mhs01@vera.test") || strings.Contains(body, "Mahasiswa Demo") {
		t.Fatal("ekspor memuat identitas atau tidak memuat kode partisipan")
	}
	if csvSafe("=1+1") != "'=1+1" || csvSafe("biasa") != "biasa" {
		t.Fatal("csvSafe")
	}
}

func TestAturanAcuan(t *testing.T) {
	e := newEnv(t)
	e.st.View(func(db *DB) {
		a := db.Assignments[0]
		refs, pending := db.Reference(a)
		if len(refs) == 0 {
			t.Fatal("acuan kosong")
		}
		if len(pending) == 0 {
			t.Fatal("seharusnya ada butir menunggu keputusan akhir")
		}
		for k := range pending {
			if _, ok := refs[k]; ok {
				t.Fatal("butir pending tidak boleh punya acuan")
			}
		}
	})
}

// ---------- regresi untuk bug yang ditemukan saat audit ----------

// Dulu render() mengambil RLock lagi saat handler masih memegang RLock; dengan penulis
// yang mengantre, itu menyebabkan deadlock. Tes ini menembak baca dan tulis bersamaan.
func TestTidakDeadlockSaatBacaTulisBersamaan(t *testing.T) {
	e := newEnv(t)
	a := e.assignment()
	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				c := e.client()
				c.login("dosen@vera.test", "password")
				for j := 0; j < 15; j++ {
					c.get("/dosen/assignments/" + strconv.Itoa(a.ID) + "/comparison")
					c.get("/dosen/assignments/" + strconv.Itoa(a.ID) + "/responses")
					if i%2 == 0 {
						c.post("/dosen/assignments/"+strconv.Itoa(a.ID)+"/reanalyze", "/dosen/assignments/"+strconv.Itoa(a.ID), url.Values{})
					}
				}
			}(i)
		}
		wg.Wait()
	}()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("deadlock: permintaan tidak selesai")
	}
}

func TestFlashDenganKarakterNonASCII(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.login("admin@vera.test", "password")
	form := url.Values{"name": {"Zoë \"Q\" Ünal, M.Kom"}, "email": {"zoe@vera.test"}, "role": {"dosen"}, "password": {"password1"}}
	code, _, loc := c.post("/admin/users", "/admin/users/new", form)
	if code != 303 {
		t.Fatalf("kode %d", code)
	}
	_, body := c.get(loc)
	if !strings.Contains(body, "Akun berhasil dibuat.") {
		t.Fatal("flash tidak muncul")
	}
	if !strings.Contains(body, "Zoë &#34;Q&#34; Ünal, M.Kom") {
		t.Fatal("nama tidak tampil benar")
	}
}

func TestLoginBerhasilTidakDihitungSebagaiGagal(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 15; i++ {
		c := e.client()
		if code := c.login("mhs01@vera.test", "password"); code != 303 {
			t.Fatalf("login ke-%d gagal dengan kode %d", i, code)
		}
	}
	bad := 0
	for i := 0; i < 12; i++ {
		if e.client().login("mhs01@vera.test", "salah") == 429 {
			bad++
		}
	}
	if bad == 0 {
		t.Fatal("percobaan gagal berulang seharusnya diblokir")
	}
	if code := e.client().login("mhs01@vera.test", "password"); code != 429 {
		t.Fatalf("setelah diblokir kode %d", code)
	}
}

func TestBarisBaruCRLFDihitungSatuKarakter(t *testing.T) {
	e := newEnv(t)
	a := e.assignment()
	_ = e.st.Update(func(db *DB) error {
		db.Assignments[0].MaxChars = 200
		u := &User{ID: db.newID(), Name: "C", Email: "c@vera.test", Role: "mahasiswa"}
		u.Code = participantCode(u.ID)
		u.Salt, u.Hash = hashPassword("password")
		db.Users = append(db.Users, u)
		return nil
	})
	c := e.client()
	c.login("c@vera.test", "password")
	line := strings.Repeat("a", 99)
	txt := line + "\r\n" + line // 99+1+99 = 199 karakter di browser, 201 bila CRLF dihitung dua
	if code, _, _ := submit(c, a.ID, txt); code != 303 {
		t.Fatalf("CRLF harus dinormalkan, kode %d", code)
	}
}

func TestTugasTanpaIndikatorTidakBisaDikirim(t *testing.T) {
	e := newEnv(t)
	var aid int
	_ = e.st.Update(func(db *DB) error {
		a := &Assignment{ID: db.newID(), Title: "Kosong", MaxChars: 500}
		db.Assignments = append(db.Assignments, a)
		aid = a.ID
		u := &User{ID: db.newID(), Name: "K", Email: "k@vera.test", Role: "mahasiswa"}
		u.Code = participantCode(u.ID)
		u.Salt, u.Hash = hashPassword("password")
		db.Users = append(db.Users, u)
		return nil
	})
	c := e.client()
	c.login("k@vera.test", "password")
	code, body, _ := submit(c, aid, "Respons yang cukup panjang untuk diuji.")
	if code != 422 || !strings.Contains(body, "belum siap") {
		t.Fatalf("kode %d", code)
	}
}

func TestHapusAkunDilindungi(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.login("admin@vera.test", "password")
	var adminID, studentID, raterID int
	e.st.View(func(db *DB) {
		adminID = db.UserByEmail("admin@vera.test").ID
		studentID = db.UserByEmail("mhs01@vera.test").ID
		raterID = db.UserByEmail("dosen2@vera.test").ID
	})
	for _, id := range []int{adminID, studentID, raterID} {
		_, _, loc := c.post("/admin/users/"+strconv.Itoa(id)+"/delete", "/admin/users", url.Values{})
		if loc != "/admin/users" {
			t.Fatalf("loc %s", loc)
		}
		e.st.View(func(db *DB) {
			if db.User(id) == nil {
				t.Fatalf("akun %d tidak boleh terhapus", id)
			}
		})
	}
	// mahasiswa tanpa data boleh dihapus
	_ = e.st.Update(func(db *DB) error {
		db.Users = append(db.Users, &User{ID: 9999, Name: "Tamu", Email: "tamu@vera.test", Role: "mahasiswa", Code: "P-9999"})
		return nil
	})
	c.post("/admin/users/9999/delete", "/admin/users", url.Values{})
	e.st.View(func(db *DB) {
		if db.User(9999) != nil {
			t.Fatal("akun tanpa data seharusnya terhapus")
		}
	})
}

func TestGantiKataSandi(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.login("mhs02@vera.test", "password")
	code, body, _ := c.post("/akun/sandi", "/akun/sandi", url.Values{"current": {"salah"}, "new": {"barubaru1"}, "again": {"barubaru1"}})
	if code != 422 || !strings.Contains(body, "Kata sandi lama salah.") {
		t.Fatalf("kode %d", code)
	}
	code, _, _ = c.post("/akun/sandi", "/akun/sandi", url.Values{"current": {"password"}, "new": {"barubaru1"}, "again": {"barubaru1"}})
	if code != 303 {
		t.Fatalf("kode %d", code)
	}
	if e.client().login("mhs02@vera.test", "password") != 401 || e.client().login("mhs02@vera.test", "barubaru1") != 303 {
		t.Fatal("kata sandi tidak berganti")
	}
}

func TestHalamanGalatRamah(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.login("dosen@vera.test", "password")
	code, body := c.get("/dosen/responses/999999")
	if code != 404 || !strings.Contains(body, "Halaman tidak ketemu") {
		t.Fatalf("kode %d", code)
	}
	c2 := e.client()
	c2.login("mhs01@vera.test", "password")
	code, body = c2.get("/admin/users")
	if code != 403 || !strings.Contains(body, "bukan area kamu") {
		t.Fatalf("kode %d", code)
	}
}

func TestSorotanBuktiAmanDanKetemu(t *testing.T) {
	e := newEnv(t)
	e.st.View(func(db *DB) {
		for _, r := range db.Responses {
			for _, an := range r.Analyses {
				if an.Level > 0 && an.Evidence != "" && !strings.Contains(r.Content, an.Evidence) {
					t.Fatalf("bukti tidak ditemukan di teks: %q", an.Evidence)
				}
			}
		}
	})
	out := string(highlight("a <script>x</script> b. c.", []Analysis{{Level: 2, Evidence: "<script>x</script> b."}}, nil))
	if strings.Contains(out, "<script>") || !strings.Contains(out, `<mark class="ev2"`) {
		t.Fatalf("sorotan tidak aman: %s", out)
	}
}

func TestSemuaHalamanRenderTanpaGalat(t *testing.T) {
	e := newEnv(t)
	a := e.assignment()
	var rid, sid int
	e.st.View(func(db *DB) {
		rid = db.Responses[0].ID
		sid = db.ResponseOf(a.ID, db.UserByEmail("mhs01@vera.test").Code).ID
	})
	A, R := strconv.Itoa(a.ID), strconv.Itoa(rid)
	pages := map[string][]string{
		"admin@vera.test": {"/dashboard", "/admin/users", "/admin/users/new", "/admin/users/" + A + "/edit", "/akun/sandi"},
		"dosen@vera.test": {"/dashboard", "/dosen/assignments", "/dosen/assignments/new", "/dosen/assignments/" + A, "/dosen/assignments/" + A + "/edit", "/dosen/assignments/" + A + "/responses", "/dosen/assignments/" + A + "/comparison", "/dosen/responses/" + R, "/dosen/responses/" + R + "/rate", "/dosen/responses/" + R + "/adjudicate", "/assignments/" + A + "/export"},
		"mhs01@vera.test": {"/dashboard", "/mahasiswa/assignments", "/mahasiswa/assignments/" + A, "/mahasiswa/responses/" + strconv.Itoa(sid)},
	}
	for who, ps := range pages {
		c := e.client()
		c.login(who, "password")
		for _, p := range ps {
			code, body := c.get(p)
			if p == "/admin/users/"+A+"/edit" {
				continue // id tugas bukan id akun: boleh 404
			}
			if code != 200 {
				t.Errorf("%s %s kode %d", who, p, code)
			}
			if strings.Contains(body, "galat templat") || strings.Contains(body, "<no value>") {
				t.Errorf("%s %s memuat galat templat", who, p)
			}
		}
	}
}
