package store

import (
	"math"
	"path/filepath"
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

func TestDeleteAndIDs(t *testing.T) {
	ix := New()
	if err := ix.Put("b", []float64{1}); err != nil {
		t.Fatal(err)
	}
	if err := ix.Put("a", []float64{1}); err != nil {
		t.Fatal(err)
	}
	if !ix.Delete("b") {
		t.Fatal("expected delete")
	}
	ids := ix.IDs()
	if len(ids) != 1 || ids[0] != "a" {
		t.Fatalf("ids = %v", ids)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vstore.json")
	ix := New()
	if err := ix.Put("x", []float64{0.2, 0.4, 0.6}); err != nil {
		t.Fatal(err)
	}
	if err := ix.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.IDs(); len(got) != 1 || got[0] != "x" {
		t.Fatalf("ids = %v", got)
	}
}

func TestPutRejectsNonFiniteValues(t *testing.T) {
	ix := New()
	if err := ix.Put("bad", []float64{math.Inf(1)}); err == nil {
		t.Fatal("expected non-finite error")
	}
}
