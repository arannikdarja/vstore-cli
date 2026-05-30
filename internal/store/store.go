package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
)

var (
	ErrEmptyID     = errors.New("vector id is empty")
	ErrEmptyVector = errors.New("vector is empty")
	ErrDimension   = errors.New("vector dimensions do not match")
)

type Index struct {
	Vectors map[string][]float64 `json:"vectors"`
}

type Match struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"`
}

func New() *Index {
	return &Index{Vectors: make(map[string][]float64)}
}

func (ix *Index) Put(id string, values []float64) error {
	if id == "" {
		return ErrEmptyID
	}
	if err := validate(values); err != nil {
		return err
	}
	if ix.Vectors == nil {
		ix.Vectors = make(map[string][]float64)
	}
	ix.Vectors[id] = append([]float64(nil), values...)
	return nil
}

func (ix *Index) Delete(id string) bool {
	if ix.Vectors == nil {
		return false
	}
	_, ok := ix.Vectors[id]
	delete(ix.Vectors, id)
	return ok
}

func (ix *Index) IDs() []string {
	ids := make([]string, 0, len(ix.Vectors))
	for id := range ix.Vectors {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (ix *Index) Query(values []float64, k int) ([]Match, error) {
	if err := validate(values); err != nil {
		return nil, err
	}
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	matches := make([]Match, 0, len(ix.Vectors))
	for id, stored := range ix.Vectors {
		if len(stored) != len(values) {
			return nil, fmt.Errorf("%w: %s", ErrDimension, id)
		}
		score, err := cosine(values, stored)
		if err != nil {
			return nil, err
		}
		matches = append(matches, Match{ID: id, Score: score})
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].Score > matches[j].Score
	})
	if len(matches) > k {
		matches = matches[:k]
	}
	return matches, nil
}

func validate(values []float64) error {
	if len(values) == 0 {
		return ErrEmptyVector
	}
	var sum float64
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("vector contains a non-finite value")
		}
		sum += v * v
	}
	if sum == 0 {
		return errors.New("vector norm is zero")
	}
	return nil
}

func cosine(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, ErrDimension
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0, errors.New("cosine requires non-zero vectors")
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb)), nil
}

func Load(path string) (*Index, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return New(), nil
	}
	if err != nil {
		return nil, err
	}
	var ix Index
	if err := json.Unmarshal(data, &ix); err != nil {
		return nil, fmt.Errorf("decode store: %w", err)
	}
	if ix.Vectors == nil {
		ix.Vectors = make(map[string][]float64)
	}
	return &ix, nil
}

func (ix *Index) Save(path string) error {
	if ix == nil {
		return errors.New("nil index")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(ix, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
