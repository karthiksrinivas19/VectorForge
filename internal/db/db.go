package db

import (
	"fmt"
	"vectorforge/internal/vector"
)

type DB struct {
	Name        string
	Collections map[string]*vector.Collection
}

func NewDB(name string) *DB {
	return &DB{
		Name:        name,
		Collections: make(map[string]*vector.Collection),
	}
}
func (db *DB)CreateCollection( name string, dim int ) (*vector.Collection, error) {

	if _, exists := db.Collections[name]; exists {
		return nil, fmt.Errorf("Collection %s already exists",name);
	}	
	collection, err := vector.NewCollection(name, dim);
	if err != nil{
		return nil, err
	}
	db.Collections[name] = collection
	return collection, nil
}
