package vector

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

type Vector struct {
	Values   []float64
	Metadata map[string]string
}

type Collection struct {
	Name    string
	Dim     int
	Vectors map[string]*Vector
}

type ScoreCard struct {
	ID      string
	Vectors []float64
	Score   float64
}

func NewCollection(name string, dim int) (*Collection, error) {

	if name == "" {
		return nil, errors.New("collection name must not be empty")
	}
	if dim <= 0 {
		return nil, fmt.Errorf("dimension must be positive, got %d", dim)
	}
	return &Collection{
		Name:    name,
		Dim:     dim,
		Vectors: make(map[string]*Vector),
	}, nil
}
func NewVector(values []float64, metadata map[string]string) *Vector {
	return &Vector{
		Values:   values,
		Metadata: metadata,
	}
}

func (c *Collection) Insert(id string, values []float64, metadata map[string]string) (string, error) {
	if id == "" {
		return "", errors.New("Vector id must not be empty")
	}

	if len(values) != c.Dim {
		return "", errors.New("dimensions doesnt match")
	}
	if _, exists := c.Vectors[id]; exists {
		return "", fmt.Errorf("vector %q already exists", id)
	}
	v := NewVector(values, metadata)
	c.Vectors[id] = v
	return id, nil

}

func (c *Collection) GetVector(id string) (*Vector, error) {
	if _, exists := c.Vectors[id]; !exists {
		return nil, fmt.Errorf("Vector with id %q doesnt exists", id)
	}
	return c.Vectors[id], nil

}

func (c *Collection) UpdateVector(id string, values []float64, metadata map[string]string) error {
	if _, exists := c.Vectors[id]; !exists {
		return fmt.Errorf("Vector with id %q doesnt exists", id)
	}
	if len(values) != c.Dim {
		return fmt.Errorf("dimensions doesnt match")
	}
	c.Vectors[id].Values = values
	c.Vectors[id].Metadata = metadata
	return nil
}

func (c *Collection) Delete(id string) error {
	if _, exists := c.Vectors[id]; !exists {
		return fmt.Errorf("Vector with id %q doesnt exists", id)
	}
	delete(c.Vectors, id)
	return nil
}

func (c *Collection) TopkSearch(queryVector []float64, k int) ([]ScoreCard,error) {
	if len(queryVector) != c.Dim {
		return nil, fmt.Errorf("query has dimension %d, want %d", len(queryVector), c.Dim)
	}
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive, got %d", k)
	}
	results := make([]ScoreCard, 0, len(c.Vectors))
	for id , v := range c.Vectors{
		results = append(results, ScoreCard{id, v.Values, CosineSimilarity(v.Values, queryVector)})
	}
	
	sort.Slice(results, func(i, j int) bool{
		if results[i].Score == results[j].Score {
			return results[i].ID < results[j].ID // stable tie-break
		}
		return results[i].Score > results[j].Score
	})

	if k > len(results) {
		k = len(results)
	}
	return results[:k], nil
}


func  CosineSimilarity(a []float64, b []float64)float64 {
	
	var sum , normA, normB float64
	for i := range a {
		sum += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	denominator := math.Sqrt(normA * normB)
	if denominator == 0 {
		return 0
	}

	return sum / denominator

}

func (c *Collection) TopkSearchFiltered(queryVector []float64, k int , filters map[string]string) ([]ScoreCard, error){
	if(len(queryVector) != c.Dim ){
		return nil, fmt.Errorf("query has dimension %d, want %d", len(queryVector), c.Dim)
	}
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive, got %d", k)
	}
	if len(filters)==0 {
		return c.TopkSearch(queryVector,k)
	}
	results := make([]ScoreCard, 0, len(c.Vectors))
	for id, v := range c.Vectors {
    matches := true
    for key, want := range filters {
        got, ok := v.Metadata[key]
        if !ok || got != want {
            matches = false
            break
        }
    }
    if matches {
        results = append(results, ScoreCard{id, v.Values, CosineSimilarity(v.Values, queryVector)})
    }
}
sort.Slice(results, func(i, j int) bool{
		if results[i].Score == results[j].Score {
			return results[i].ID < results[j].ID // stable tie-break
		}
		return results[i].Score > results[j].Score
	})

	if k > len(results) {
		k = len(results)
	}
	return results[:k], nil
}

