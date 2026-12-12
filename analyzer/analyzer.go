// Package analyzer menilai respons terhadap indikator berpikir kritis (tingkat 0-2)
// dengan kemiripan terhadap deskripsi rubrik (TF-IDF kata dan n-gram karakter)
// digabung kecocokan kata kunci. Tanpa data latih; ambang dapat disetel.
package analyzer

import (
	"fmt"
	"math"
	"strings"
)

const ModelVersion = "baseline-go-0.1.0"

type Thresholds struct{ T1, T2 float64 }

var DefaultThresholds = Thresholds{T1: 0.20, T2: 0.42}

type Indicator struct {
	ID       int
	Name     string
	Keywords []string
	Levels   [3]string // deskripsi tingkat 0, 1, 2
}

type Result struct {
	IndicatorID int
	Level       int
	Evidence    string
	Score1      float64
	Score2      float64
	Confidence  float64
}

type Output struct {
	ModelVersion string
	NSentences   int
	Results      []Result
}

// vec adalah vektor TF-IDF jarang yang sudah dinormalisasi L2.
type vec map[int]float64

type tfidf struct {
	vocab map[string]int
	idf   []float64
}

func fit(docs [][]string) *tfidf {
	t := &tfidf{vocab: map[string]int{}}
	df := []int{}
	for _, d := range docs {
		seen := map[string]bool{}
		for _, f := range d {
			if seen[f] {
				continue
			}
			seen[f] = true
			id, ok := t.vocab[f]
			if !ok {
				id = len(t.vocab)
				t.vocab[f] = id
				df = append(df, 0)
			}
			df[id]++
		}
	}
	n := float64(len(docs))
	t.idf = make([]float64, len(df))
	for i, c := range df {
		t.idf[i] = math.Log((1+n)/(1+float64(c))) + 1 // idf halus seperti scikit-learn
	}
	return t
}

func (t *tfidf) transform(feats []string) vec {
	tf := map[int]float64{}
	for _, f := range feats {
		if id, ok := t.vocab[f]; ok {
			tf[id]++
		}
	}
	v := vec{}
	var norm float64
	for id, c := range tf {
		w := (1 + math.Log(c)) * t.idf[id] // sublinear tf
		v[id] = w
		norm += w * w
	}
	if norm > 0 {
		norm = math.Sqrt(norm)
		for id := range v {
			v[id] /= norm
		}
	}
	return v
}

func dot(a, b vec) float64 {
	if len(a) > len(b) {
		a, b = b, a
	}
	var s float64
	for id, x := range a {
		s += x * b[id]
	}
	return s
}

func wordFeatures(norm string) []string {
	toks := strings.Fields(norm)
	f := append([]string{}, toks...)
	for i := 0; i+1 < len(toks); i++ {
		f = append(f, toks[i]+" "+toks[i+1])
	}
	return f
}

func charFeatures(norm string) []string {
	var out []string
	for _, w := range strings.Fields(norm) {
		w = " " + w + " "
		wl := len(w)
		for n := 3; n <= 5; n++ {
			off := 0
			out = append(out, w[off:min(off+n, wl)])
			for off+n < wl {
				off++
				out = append(out, w[off:off+n])
			}
			if off == 0 { // kata lebih pendek dari n: berhenti (perilaku scikit-learn)
				break
			}
		}
	}
	return out
}

// similarity mengembalikan matriks [kalimat][teks] kemiripan kosinus gabungan kata (0,6) dan karakter (0,4).
func similarity(sentences, texts []string) [][]float64 {
	ns := make([]string, len(sentences))
	for i, s := range sentences {
		ns[i] = Normalize(s)
	}
	nt := make([]string, len(texts))
	for i, s := range texts {
		nt[i] = Normalize(s)
	}
	corpus := append(append([]string{}, ns...), nt...)
	wd := make([][]string, len(corpus))
	cd := make([][]string, len(corpus))
	for i, c := range corpus {
		wd[i], cd[i] = wordFeatures(c), charFeatures(c)
	}
	wv, cv := fit(wd), fit(cd)
	out := make([][]float64, len(sentences))
	for i := range sentences {
		out[i] = make([]float64, len(texts))
		sw, sc := wv.transform(wd[i]), cv.transform(cd[i])
		for j := range texts {
			k := len(sentences) + j
			tw, tc := wv.transform(wd[k]), cv.transform(cd[k])
			out[i][j] = 0.36*dot(sw, tw) + 0.16*dot(sc, tc)
		}
	}
	return out
}

func keywordHits(sentences, keywords []string) []float64 {
	stems := map[string]bool{}
	for _, k := range keywords {
		if n := Normalize(k); n != "" {
			stems[n] = true
		}
	}
	out := make([]float64, len(sentences))
	for i, s := range sentences {
		norm := " " + Normalize(s) + " "
		hits := 0
		for k := range stems {
			if strings.Contains(norm, k) {
				hits++
			}
		}
		out[i] = math.Min(1, float64(hits)/2)
	}
	return out
}

func analyzeIndicator(sentences []string, ind Indicator, th Thresholds) Result {
	kw := strings.Join(ind.Keywords, " ")
	texts := []string{strings.TrimSpace(ind.Levels[1] + " " + kw), strings.TrimSpace(ind.Levels[2] + " " + kw)}
	if len(sentences) == 0 || (texts[0] == "" && texts[1] == "") {
		return Result{IndicatorID: ind.ID}
	}
	sims := similarity(sentences, texts)
	kwh := keywordHits(sentences, ind.Keywords)
	best1, best2 := 0, 0
	var s1, s2 float64
	for i := range sentences {
		for j := 0; j < 2; j++ {
			s := sims[i][j]
			sims[i][j] = 0.5*math.Min(1, s*3) + 0.5*kwh[i]*math.Min(1, s*6+0.3)
		}
		if i == 0 || sims[i][0] > s1 {
			s1, best1 = sims[i][0], i
		}
		if i == 0 || sims[i][1] > s2 {
			s2, best2 = sims[i][1], i
		}
	}
	r := Result{IndicatorID: ind.ID, Score1: round4(s1), Score2: round4(s2), Confidence: round4(math.Max(s1, s2))}
	switch {
	case s2 >= th.T2 && s2 >= s1*0.85:
		r.Level, r.Evidence = 2, sentences[best2]
	case math.Max(s1, s2) >= th.T1:
		r.Level = 1
		if s2 >= s1 {
			r.Evidence = sentences[best2]
		} else {
			r.Evidence = sentences[best1]
		}
	}
	return r
}

func round4(x float64) float64 { return math.Round(x*1e4) / 1e4 }

// Analyze menilai satu respons terhadap daftar indikator.
func Analyze(text string, inds []Indicator, th Thresholds) (Output, error) {
	if strings.TrimSpace(text) == "" {
		return Output{}, fmt.Errorf("respons kosong")
	}
	sents := SplitSentences(text)
	out := Output{ModelVersion: ModelVersion, NSentences: len(sents)}
	for _, ind := range inds {
		out.Results = append(out.Results, analyzeIndicator(sents, ind, th))
	}
	return out, nil
}
