// Package stats berisi ukuran kesesuaian untuk keluaran ordinal (tingkat 0..K-1).
package stats

const K = 3

type Matrix [K][K]int

// Confusion membangun matriks [acuan][prediksi].
func Confusion(ref, pred []int) Matrix {
	var m Matrix
	for i := range ref {
		m[ref[i]][pred[i]]++
	}
	return m
}

// WeightedKappa memakai bobot kuadrat; ok=false bila tidak terdefinisi.
func WeightedKappa(a, b []int) (float64, bool) {
	n := len(a)
	if n == 0 {
		return 0, false
	}
	o := Confusion(a, b)
	var rows, cols [K]float64
	for i := 0; i < K; i++ {
		for j := 0; j < K; j++ {
			rows[i] += float64(o[i][j])
			cols[j] += float64(o[i][j])
		}
	}
	var num, den float64
	for i := 0; i < K; i++ {
		for j := 0; j < K; j++ {
			d := float64(i-j) / float64(K-1)
			w := d * d
			num += w * float64(o[i][j])
			den += w * rows[i] * cols[j] / float64(n)
		}
	}
	if den == 0 {
		return 0, false
	}
	return 1 - num/den, true
}

func Exact(a, b []int) (float64, bool) {
	if len(a) == 0 {
		return 0, false
	}
	same := 0
	for i := range a {
		if a[i] == b[i] {
			same++
		}
	}
	return float64(same) / float64(len(a)), true
}

// Adjacent: kesepakatan dengan selisih paling banyak satu tingkat.
func Adjacent(a, b []int) (float64, bool) {
	if len(a) == 0 {
		return 0, false
	}
	ok := 0
	for i := range a {
		d := a[i] - b[i]
		if d >= -1 && d <= 1 {
			ok++
		}
	}
	return float64(ok) / float64(len(a)), true
}

type ClassStat struct {
	Precision, Recall, F1 float64
	HasP, HasR, HasF      bool
	Support               int
}

type Report struct {
	Classes [K]ClassStat
	MacroF1 float64
	HasF1   bool
}

// ClassReport menghitung precision, recall, F1 per kelas dan macro-F1 (kelas dengan acuan > 0).
func ClassReport(ref, pred []int) Report {
	o := Confusion(ref, pred)
	var rep Report
	var sum float64
	var cnt int
	for c := 0; c < K; c++ {
		tp := o[c][c]
		predN, refN := 0, 0
		for i := 0; i < K; i++ {
			predN += o[i][c]
			refN += o[c][i]
		}
		cs := ClassStat{Support: refN}
		if predN > 0 {
			cs.Precision, cs.HasP = float64(tp)/float64(predN), true
		}
		if refN > 0 {
			cs.Recall, cs.HasR = float64(tp)/float64(refN), true
		}
		if cs.HasP && cs.HasR && cs.Precision+cs.Recall > 0 {
			cs.F1, cs.HasF = 2*cs.Precision*cs.Recall/(cs.Precision+cs.Recall), true
		}
		if refN > 0 {
			sum += cs.F1
			cnt++
		}
		rep.Classes[c] = cs
	}
	if cnt > 0 {
		rep.MacroF1, rep.HasF1 = sum/float64(cnt), true
	}
	return rep
}
