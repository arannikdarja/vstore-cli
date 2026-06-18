package store

import (
	"math"
	"testing"
)

func TestPutQueryRanksByCosine(t *testing.T) {
	ix := New()
	if err := ix.Put("a", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if err := ix.Put("b", []float64{0, 1}); err != nil {
		t.Fatal(err)
	}
	matches, err := ix.Query([]float64{1, 0.1}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 || matches[0].ID != "a" {
		t.Fatalf("unexpected matches: %+v", matches)
	}
	if math.Abs(matches[0].Score-1) > 0.01 {
		t.Fatalf("score = %f", matches[0].Score)
	}
}

func TestQueryRejectsDimensionMismatch(t *testing.T) {
	ix := New()
	if err := ix.Put("a", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Query([]float64{1}, 1); err == nil {
		t.Fatal("expected dimension error")
	}
}
