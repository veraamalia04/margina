package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type User struct {
	ID    int
	Name  string
	Email string
	Role  string // admin | dosen | mahasiswa
	Code  string // kode partisipan (pseudonim), hanya untuk mahasiswa
	Salt  string
	Hash  string
}

type AIOutput struct {
	ID      int
	Title   string
	Content string
}

type Indicator struct {
	ID       int
	Name     string
	Keywords []string
	Levels   [3]string
}

type Assignment struct {
	ID          int
	OwnerID     int
	Title       string
	Description string
	Prompt      string
	MaxChars    int
	Outputs     []AIOutput
	Indicators  []Indicator
}

type Analysis struct {
	IndicatorID int
	Level       int
	Evidence    string
	Score1      float64
	Score2      float64
	Confidence  float64
	Version     string
}

type Response struct {
	ID           int
	AssignmentID int
	Code         string
	Content      string
	SubmittedAt  time.Time
	Analyses     []Analysis
}

type Human struct {
	ResponseID  int
	IndicatorID int
	RaterID     int
	Level       int
}

type Final struct {
	ResponseID  int
	IndicatorID int
	Level       int
	DecidedBy   int
	Note        string
}

type DB struct {
	Secret      string
	NextID      int
	Users       []*User
	Assignments []*Assignment
	Responses   []*Response
	Humans      []Human
	Finals      []Final
}

// Store menyimpan seluruh data di satu berkas JSON (cukup untuk prototipe).
type Store struct {
	mu   sync.RWMutex
	path string // kosong = hanya di memori
	db   DB
}

func OpenStore(path string) (*Store, error) {
	s := &Store{path: path}
	if path != "" {
		b, err := os.ReadFile(path)
		switch {
		case err == nil:
			if err := json.Unmarshal(b, &s.db); err != nil {
				return nil, err
			}
		case errors.Is(err, os.ErrNotExist):
		default:
			return nil, err
		}
	}
	if s.db.Secret == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return nil, err
		}
		s.db.Secret = hex.EncodeToString(buf)
		if err := s.saveLocked(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(&s.db, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path) // penulisan atomik
}

// View menjalankan fn dengan kunci baca.
func (s *Store) View(fn func(db *DB)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(&s.db)
}

// Update menjalankan fn dengan kunci tulis dan menyimpan bila fn tidak mengembalikan galat.
func (s *Store) Update(fn func(db *DB) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(&s.db); err != nil {
		return err
	}
	if err := s.saveLocked(); err != nil {
		log.Printf("gagal menyimpan data: %v", err)
		return err
	}
	return nil
}

func (db *DB) newID() int {
	db.NextID++
	return db.NextID
}

func (db *DB) User(id int) *User {
	for _, u := range db.Users {
		if u.ID == id {
			return u
		}
	}
	return nil
}

func (db *DB) UserByEmail(email string) *User {
	for _, u := range db.Users {
		if u.Email == email {
			return u
		}
	}
	return nil
}

func (db *DB) Assignment(id int) *Assignment {
	for _, a := range db.Assignments {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (db *DB) Response(id int) *Response {
	for _, r := range db.Responses {
		if r.ID == id {
			return r
		}
	}
	return nil
}

func (db *DB) ResponseOf(assignmentID int, code string) *Response {
	for _, r := range db.Responses {
		if r.AssignmentID == assignmentID && r.Code == code {
			return r
		}
	}
	return nil
}

func (db *DB) ResponsesFor(assignmentID int) []*Response {
	var out []*Response
	for _, r := range db.Responses {
		if r.AssignmentID == assignmentID {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

func (a *Assignment) Indicator(id int) *Indicator {
	for i := range a.Indicators {
		if a.Indicators[i].ID == id {
			return &a.Indicators[i]
		}
	}
	return nil
}

func (r *Response) Analysis(indicatorID int) *Analysis {
	for i := range r.Analyses {
		if r.Analyses[i].IndicatorID == indicatorID {
			return &r.Analyses[i]
		}
	}
	return nil
}

// HumansFor mengembalikan penilaian manusia untuk satu respons dan indikator, terurut menurut penilai.
func (db *DB) HumansFor(responseID, indicatorID int) []Human {
	var out []Human
	for _, h := range db.Humans {
		if h.ResponseID == responseID && h.IndicatorID == indicatorID {
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RaterID < out[j].RaterID })
	return out
}

func (db *DB) FinalFor(responseID, indicatorID int) *Final {
	for i := range db.Finals {
		f := &db.Finals[i]
		if f.ResponseID == responseID && f.IndicatorID == indicatorID {
			return f
		}
	}
	return nil
}

// SetHuman menyimpan atau memperbarui penilaian satu penilai.
func (db *DB) SetHuman(responseID, indicatorID, raterID, level int) {
	for i := range db.Humans {
		h := &db.Humans[i]
		if h.ResponseID == responseID && h.IndicatorID == indicatorID && h.RaterID == raterID {
			h.Level = level
			return
		}
	}
	db.Humans = append(db.Humans, Human{responseID, indicatorID, raterID, level})
}

func (db *DB) SetFinal(f Final) {
	for i := range db.Finals {
		x := &db.Finals[i]
		if x.ResponseID == f.ResponseID && x.IndicatorID == f.IndicatorID {
			*x = f
			return
		}
	}
	db.Finals = append(db.Finals, f)
}

// Reference menghitung data acuan: keputusan akhir bila ada; bila tidak, kesepakatan
// penuh minimal dua penilai; selain itu menunggu keputusan (pending).
type refKey struct{ Resp, Ind int }

func (db *DB) Reference(a *Assignment) (levels map[refKey]int, pending map[refKey][]Human) {
	levels, pending = map[refKey]int{}, map[refKey][]Human{}
	for _, r := range db.ResponsesFor(a.ID) {
		for _, ind := range a.Indicators {
			k := refKey{r.ID, ind.ID}
			if f := db.FinalFor(r.ID, ind.ID); f != nil {
				levels[k] = f.Level
				continue
			}
			hs := db.HumansFor(r.ID, ind.ID)
			if len(hs) >= 2 {
				same := true
				for _, h := range hs[1:] {
					if h.Level != hs[0].Level {
						same = false
					}
				}
				if same {
					levels[k] = hs[0].Level
				} else {
					pending[k] = hs
				}
			}
		}
	}
	return
}
