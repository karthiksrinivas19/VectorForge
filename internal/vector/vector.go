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
func NewVector(values [] float64, metadata map[string]string) (*Vector) {
	return &Vector {
		Values: values,
		Metadata: metadata,	
	}
}

func (c *Collection) Insert(id string, values []float64, metadata map[string]string)(string , error){
	if id == ""{
		return "", errors.New("collection name must not be empty")
	}

	if len(values) != c.Dim {
		return "", errors.New("dimensions doesnt match")
	}
	if _, exists := c.Vectors[id]; exists {
		return "", fmt.Errorf("vector %q already exists", id)
	}
	v := NewVector(values, metadata)
	c.Vectors[id] =v 
	return id , nil

}

func (c *Collection)GetVector(id string) (*Vector, error){
	if _, exists := c.Vectors[id] ; !exists {
	return nil , fmt.Errorf("Vector with id %q", id)
	}
	return c.Vectors[id], nil

}

func (c * Collection) Delete(id string) error {
	if _, exists := c.Vectors[id] ; !exists {
	return fmt.Errorf("Vector with id %q doesnt exists", id)
	} 
	delete(c.Vectors,id)
	return nil
}