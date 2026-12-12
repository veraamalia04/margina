package stats

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-5 }

// Nilai acuan dari scikit-learn (cohen_kappa_score weights='quadratic').
func TestKnownValues(t *testing.T) {
	a := []int{0, 0, 1, 1, 2, 2, 2, 1, 0, 2, 1, 1}
	b := []int{0, 1, 1, 1, 2, 2, 1, 1, 0, 2, 2, 1}
	k, ok := WeightedKappa(a, b)
	if !ok || !near(k, 0.763158) {
		t.Fatalf("kappa=%v ok=%v", k, ok)
	}
	if e, _ := Exact(a, b); !near(e, 0.75) {
		t.Fatalf("exact=%v", e)
	}
	if ad, _ := Adjacent(a, b); !near(ad, 1) {
		t.Fatalf("adjacent=%v", ad)
	}
}

func TestPerfectAndUndefined(t *testing.T) {
	a := []int{0, 1, 2, 2, 1, 0}
	if k, _ := WeightedKappa(a, a); !near(k, 1) {
		t.Fatal("sempurna harus 1")
	}
	if _, ok := WeightedKappa([]int{1, 1, 1}, []int{1, 1, 1}); ok {
		t.Fatal("harus tak terdefinisi")
	}
	if _, ok := WeightedKappa(nil, nil); ok {
		t.Fatal("kosong harus tak terdefinisi")
	}
}

func TestTwoLevelGapPenalizedMore(t *testing.T) {
	ref := []int{0, 1, 2, 0, 1, 2}
	near1 := []int{1, 1, 2, 0, 1, 1}
	far := []int{2, 1, 2, 0, 1, 0}
	kn, _ := WeightedKappa(ref, near1)
	kf, _ := WeightedKappa(ref, far)
	if kn <= kf {
		t.Fatalf("selisih 2 tingkat harus lebih berat: %v vs %v", kn, kf)
	}
}

func TestClassReport(t *testing.T) {
	r := ClassReport([]int{0, 0, 1, 2}, []int{0, 1, 1, 2})
	if !near(r.Classes[0].Recall, 0.5) || !near(r.Classes[0].Precision, 1) || !r.HasF1 {
		t.Fatalf("%+v", r.Classes[0])
	}
}
