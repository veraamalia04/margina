package main

import (
	"encoding/csv"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"vera/stats"
)

type respRow struct {
	R        Response
	Analyzed bool
	Mine     int
	Pending  int
}

type respIndex struct {
	A    Assignment
	Rows []respRow
	NInd int
}

func (s *Server) responsesIndex(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	found := false
	s.st.View(func(db *DB) {
		a := db.Assignment(id)
		if a == nil {
			return
		}
		found = true
		_, pending := db.Reference(a)
		v := respIndex{A: *a, NInd: len(a.Indicators)}
		for _, resp := range db.ResponsesFor(a.ID) {
			row := respRow{R: *resp, Analyzed: len(resp.Analyses) > 0}
			for _, ind := range a.Indicators {
				for _, h := range db.HumansFor(resp.ID, ind.ID) {
					if h.RaterID == u.ID {
						row.Mine++
					}
				}
				if _, p := pending[refKey{resp.ID, ind.ID}]; p {
					row.Pending++
				}
			}
			v.Rows = append(v.Rows, row)
		}
		s.render(w, r, u, "responses_index", "Respons", v, 200)
	})
	if !found {
		s.notFound(w, r)
	}
}

type showRow struct {
	Ind      Indicator
	Analysis *Analysis
	Humans   []humanView
	Final    *Final
}

type humanView struct {
	Rater string
	Level int
}

type respShow struct {
	A    Assignment
	R    Response
	Rows []showRow
}

func (db *DB) humanViews(resp *Response, indID int) []humanView {
	var out []humanView
	for _, h := range db.HumansFor(resp.ID, indID) {
		name := "?"
		if x := db.User(h.RaterID); x != nil {
			name = x.Name
		}
		out = append(out, humanView{name, h.Level})
	}
	return out
}

func (s *Server) responseShow(w http.ResponseWriter, r *http.Request, u *User) {
	rid := idParam(r, "rid")
	found := false
	s.st.View(func(db *DB) {
		resp := db.Response(rid)
		if resp == nil {
			return
		}
		a := db.Assignment(resp.AssignmentID)
		if a == nil {
			return
		}
		found = true
		v := respShow{A: *a, R: *resp}
		for _, ind := range a.Indicators {
			v.Rows = append(v.Rows, showRow{Ind: ind, Analysis: resp.Analysis(ind.ID), Humans: db.humanViews(resp, ind.ID), Final: db.FinalFor(resp.ID, ind.ID)})
		}
		s.render(w, r, u, "response_show", "Hasil sistem", v, 200)
	})
	if !found {
		s.notFound(w, r)
	}
}

func (s *Server) reanalyze(w http.ResponseWriter, r *http.Request, u *User) {
	rid := idParam(r, "rid")
	back := "/dosen/responses/" + strconv.Itoa(rid)
	failed := false
	_ = s.st.Update(func(db *DB) error {
		resp := db.Response(rid)
		if resp == nil {
			return nil
		}
		failed = s.analyzeInto(db.Assignment(resp.AssignmentID), resp) != nil
		return nil
	})
	if failed {
		flash(w, "err", "Analisis gagal.")
	} else {
		flash(w, "ok", "Analisis ulang selesai.")
	}
	redirect(w, r, back)
}

// ---------- Penilaian manusia (KF-06) ----------

type rateView struct {
	A      Assignment
	R      Response
	Mine   map[int]int
	Errors []string
}

func (s *Server) rateForm(w http.ResponseWriter, r *http.Request, u *User) {
	rid := idParam(r, "rid")
	found := false
	s.st.View(func(db *DB) {
		resp := db.Response(rid)
		if resp == nil {
			return
		}
		a := db.Assignment(resp.AssignmentID)
		if a == nil {
			return
		}
		found = true
		mine := map[int]int{}
		for _, ind := range a.Indicators {
			for _, h := range db.HumansFor(resp.ID, ind.ID) {
				if h.RaterID == u.ID {
					mine[ind.ID] = h.Level
				}
			}
		}
		s.render(w, r, u, "rate", "Penilaian manusia", rateView{A: *a, R: *resp, Mine: mine}, 200)
	})
	if !found {
		s.notFound(w, r)
	}
}

func parseLevel(v string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	return n, err == nil && n >= 0 && n <= 2
}

func (s *Server) rateSave(w http.ResponseWriter, r *http.Request, u *User) {
	rid := idParam(r, "rid")
	var a Assignment
	var resp Response
	found := false
	s.st.View(func(db *DB) {
		if x := db.Response(rid); x != nil {
			if y := db.Assignment(x.AssignmentID); y != nil {
				resp, a, found = *x, *y, true
			}
		}
	})
	if !found {
		s.notFound(w, r)
		return
	}
	levels := map[int]int{}
	var errs []string
	for _, ind := range a.Indicators {
		n, ok := parseLevel(r.FormValue("level_" + strconv.Itoa(ind.ID)))
		if !ok {
			errs = append(errs, "Skor untuk \""+ind.Name+"\" harus bernilai 0, 1, atau 2.")
			continue
		}
		levels[ind.ID] = n
	}
	if len(errs) > 0 {
		s.render(w, r, u, "rate", "Penilaian manusia", rateView{A: a, R: resp, Mine: levels, Errors: errs}, http.StatusUnprocessableEntity)
		return
	}
	_ = s.st.Update(func(db *DB) error {
		for id, lv := range levels {
			db.SetHuman(rid, id, u.ID, lv)
		}
		return nil
	})
	flash(w, "ok", "Penilaian tersimpan.")
	redirect(w, r, "/dosen/assignments/"+strconv.Itoa(a.ID)+"/responses")
}

// ---------- Penyelesaian perbedaan antarpenilai ----------

type adjRow struct {
	Ind    Indicator
	Humans []humanView
	Final  *Final
	Cur    int // tingkat keputusan tersimpan, -1 bila belum ada
}

type adjView struct {
	A    Assignment
	R    Response
	Rows []adjRow
}

func (s *Server) adjudicateForm(w http.ResponseWriter, r *http.Request, u *User) {
	rid := idParam(r, "rid")
	found := false
	s.st.View(func(db *DB) {
		resp := db.Response(rid)
		if resp == nil {
			return
		}
		a := db.Assignment(resp.AssignmentID)
		if a == nil {
			return
		}
		found = true
		v := adjView{A: *a, R: *resp}
		for _, ind := range a.Indicators {
			hs := db.HumansFor(resp.ID, ind.ID)
			differ := false
			for _, h := range hs {
				if len(hs) >= 2 && h.Level != hs[0].Level {
					differ = true
				}
			}
			if differ {
				row := adjRow{Ind: ind, Humans: db.humanViews(resp, ind.ID), Final: db.FinalFor(resp.ID, ind.ID), Cur: -1}
				if row.Final != nil {
					row.Cur = row.Final.Level
				}
				v.Rows = append(v.Rows, row)
			}
		}
		s.render(w, r, u, "adjudicate", "Keputusan akhir", v, 200)
	})
	if !found {
		s.notFound(w, r)
	}
}

func (s *Server) adjudicateSave(w http.ResponseWriter, r *http.Request, u *User) {
	rid := idParam(r, "rid")
	var aid int
	var bad bool
	_ = s.st.Update(func(db *DB) error {
		resp := db.Response(rid)
		if resp == nil {
			return nil
		}
		aid = resp.AssignmentID
		a := db.Assignment(aid)
		for _, ind := range a.Indicators {
			raw := r.FormValue("level_" + strconv.Itoa(ind.ID))
			if raw == "" {
				continue
			}
			n, ok := parseLevel(raw)
			if !ok {
				bad = true
				return nil
			}
			note := strings.TrimSpace(r.FormValue("note_" + strconv.Itoa(ind.ID)))
			if utf8.RuneCountInString(note) > 1000 {
				note = string([]rune(note)[:1000])
			}
			db.SetFinal(Final{ResponseID: rid, IndicatorID: ind.ID, Level: n, DecidedBy: u.ID, Note: note})
		}
		return nil
	})
	if aid == 0 {
		s.notFound(w, r)
		return
	}
	if bad {
		flash(w, "err", "Skor harus bernilai 0, 1, atau 2.")
		redirect(w, r, "/dosen/responses/"+strconv.Itoa(rid)+"/adjudicate")
		return
	}
	flash(w, "ok", "Keputusan akhir tersimpan.")
	redirect(w, r, "/dosen/assignments/"+strconv.Itoa(aid)+"/responses")
}

// ---------- Perbandingan sistem vs acuan (KF-08) ----------

type pair struct {
	RespID   int
	Code     string
	IndName  string
	IndID    int
	Ref, Sys int
	Evidence string
	Length   int
}

type metrics struct {
	N        int
	Kappa    float64
	HasKappa bool
	Exact    float64
	HasExact bool
	Adjacent float64
	HasAdj   bool
	Confu    stats.Matrix
	Report   stats.Report
}

func calc(ref, sys []int) metrics {
	m := metrics{N: len(ref), Confu: stats.Confusion(ref, sys), Report: stats.ClassReport(ref, sys)}
	m.Kappa, m.HasKappa = stats.WeightedKappa(ref, sys)
	m.Exact, m.HasExact = stats.Exact(ref, sys)
	m.Adjacent, m.HasAdj = stats.Adjacent(ref, sys)
	return m
}

type indMetrics struct {
	Name string
	M    metrics
}

type compView struct {
	A         Assignment
	Overall   metrics
	PerInd    []indMetrics
	Inter     metrics
	Diff      []pair
	AvgDiff   int
	AvgSame   int
	HasDiff   bool
	HasSame   bool
	Pending   int
	NoPairs   bool
	InterKap  float64
	HasInterK bool
}

func (s *Server) comparison(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	found := false
	s.st.View(func(db *DB) {
		a := db.Assignment(id)
		if a == nil {
			return
		}
		found = true
		refs, pending := db.Reference(a)
		var pairs []pair
		for _, resp := range db.ResponsesFor(a.ID) {
			for _, ind := range a.Indicators {
				ref, ok := refs[refKey{resp.ID, ind.ID}]
				an := resp.Analysis(ind.ID)
				if !ok || an == nil {
					continue
				}
				pairs = append(pairs, pair{resp.ID, resp.Code, ind.Name, ind.ID, ref, an.Level, an.Evidence, utf8.RuneCountInString(resp.Content)})
			}
		}
		var rs, ss []int
		byInd := map[int][2][]int{}
		var order []int
		names := map[int]string{}
		var diff []pair
		var dl, sl, dn, sn int
		for _, p := range pairs {
			rs, ss = append(rs, p.Ref), append(ss, p.Sys)
			e, seen := byInd[p.IndID]
			if !seen {
				order = append(order, p.IndID)
			}
			e[0], e[1] = append(e[0], p.Ref), append(e[1], p.Sys)
			byInd[p.IndID] = e
			names[p.IndID] = p.IndName
			if p.Ref != p.Sys {
				diff, dl, dn = append(diff, p), dl+p.Length, dn+1
			} else {
				sl, sn = sl+p.Length, sn+1
			}
		}
		v := compView{A: *a, Overall: calc(rs, ss), Diff: diff, Pending: len(pending), NoPairs: len(pairs) == 0}
		for _, iid := range order {
			v.PerInd = append(v.PerInd, indMetrics{names[iid], calc(byInd[iid][0], byInd[iid][1])})
		}
		if dn > 0 {
			v.AvgDiff, v.HasDiff = dl/dn, true
		}
		if sn > 0 {
			v.AvgSame, v.HasSame = sl/sn, true
		}
		var ia, ib []int
		for _, resp := range db.ResponsesFor(a.ID) {
			for _, ind := range a.Indicators {
				if hs := db.HumansFor(resp.ID, ind.ID); len(hs) >= 2 {
					ia, ib = append(ia, hs[0].Level), append(ib, hs[1].Level)
				}
			}
		}
		v.Inter = calc(ia, ib)
		s.render(w, r, u, "comparison", "Perbandingan", v, 200)
	})
	if !found {
		s.notFound(w, r)
	}
}

// ---------- Ekspor CSV (KF-09) ----------

func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func (s *Server) export(w http.ResponseWriter, r *http.Request, u *User) {
	id := idParam(r, "id")
	var rows [][]string
	found := false
	s.st.View(func(db *DB) {
		a := db.Assignment(id)
		if a == nil {
			return
		}
		found = true
		refs, _ := db.Reference(a)
		for _, resp := range db.ResponsesFor(a.ID) {
			for _, ind := range a.Indicators {
				var hs []string
				for _, h := range db.HumansFor(resp.ID, ind.ID) {
					hs = append(hs, strconv.Itoa(h.Level))
				}
				ref, sys, ev, ver := "", "", "", ""
				if v, ok := refs[refKey{resp.ID, ind.ID}]; ok {
					ref = strconv.Itoa(v)
				}
				if an := resp.Analysis(ind.ID); an != nil {
					sys, ev, ver = strconv.Itoa(an.Level), an.Evidence, an.Version
				}
				rows = append(rows, []string{resp.Code, csvSafe(ind.Name), strconv.Itoa(utf8.RuneCountInString(resp.Content)),
					strings.Join(hs, ";"), ref, sys, csvSafe(ev), ver, csvSafe(resp.Content)})
			}
		}
	})
	if !found {
		s.notFound(w, r)
		return
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="margina-`+strconv.Itoa(id)+`-data.csv"`)
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"kode_partisipan", "indikator", "panjang_respons", "skor_penilai", "skor_acuan", "skor_sistem", "bukti_sistem", "versi_model", "respons"})
	_ = cw.WriteAll(rows)
	cw.Flush()
}
