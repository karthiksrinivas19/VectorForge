package vector

import (
	"math"
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name string
		a    []float64
		b    []float64
		want float64
	}{
		{name: "same direction", a: []float64{1, 0}, b: []float64{2, 0}, want: 1},
		{name: "orthogonal", a: []float64{1, 0}, b: []float64{0, 1}, want: 0},
		{name: "opposite direction", a: []float64{1, 0}, b: []float64{-1, 0}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CosineSimilarity(tt.a, tt.b)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("CosineSimilarity(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestTopkSearchReturnsHighestScoringVectors(t *testing.T) {
	collection, err := NewCollection("test", 2)
	if err != nil {
		t.Fatal(err)
	}

	vectors := []struct {
		id     string
		values []float64
	}{
		{id: "opposite", values: []float64{-1, 0}},
		{id: "orthogonal", values: []float64{0, 1}},
		{id: "best", values: []float64{2, 0}},
	}
	for _, vector := range vectors {
		if _, err := collection.Insert(vector.id, vector.values, nil); err != nil {
			t.Fatal(err)
		}
	}

	results, err := collection.TopkSearch([]float64{1, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("TopkSearch returned %d results, want 2", len(results))
	}

	if results[0].ID != "best" || math.Abs(results[0].Score-1) > 1e-9 {
		t.Errorf("first result = %+v, want best vector with score 1", results[0])
	}
	if results[1].ID != "orthogonal" || math.Abs(results[1].Score) > 1e-9 {
		t.Errorf("second result = %+v, want orthogonal vector with score 0", results[1])
	}
}

func TestTopkSearchValidatesQueryAndK(t *testing.T) {
	collection, err := NewCollection("test", 2)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := collection.TopkSearch([]float64{1}, 1); err == nil {
		t.Error("TopkSearch accepted a query with the wrong dimension")
	}
	if _, err := collection.TopkSearch([]float64{1, 0}, 0); err == nil {
		t.Error("TopkSearch accepted a non-positive k")
	}
}
