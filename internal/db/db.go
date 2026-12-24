package db

import (
	"fmt"
	"vectorforge/internal/vector"
	"slices"
	"maps"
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

func (db *DB) ListCollection() []string {
	return slices.Collect(maps.Keys(db.Collections))
}

func (db *DB) GetCollection(name string) (*vector.Collection, error){
	if _, exists := db.Collections[name]; !exists {
		return nil, fmt.Errorf("no such collection exists in this db")
	}
	c := db.Collections[name]
	return c, nil
}

func (db *DB) DeleteCollection(name string) error {
	if _, exists := db.Collections[name]; !exists {
		return fmt.Errorf("no such collection exists in this db")
	}
	delete(db.Collections, name)
	return nil
}