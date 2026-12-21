package db 

import "vectorforge/internal/vector"

type DB struct {
	name string
	collections map[string]*vector.Collection
}