package vector 

import (
	"errors"
	"fmt"
)
type Vector struct {
	Values []float64
	Metadata map[string]string
}

type Collection struct {
	Name string 
	Dim int
	Vectors map[string]*Vector
}

func NewCollection(name string, dim int) (*Collection, error) {

	if name == ""{
		return nil, errors.New("collection name must not be empty")
	}
	if dim <=0 {
		return nil, fmt.Errorf("dimension must be positive, got %d", dim)
	}
	return &Collection {
		Name: name,
		Dim: dim,
		Vectors: make(map[string]*Vector),
	}, nil
}