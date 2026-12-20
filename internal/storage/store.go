package storage

import "vectorforge/internal/vector"

type Store struct {
	vectors map[string]vector.Vector
}

func NewStore() *Store {
	return &Store{
		vectors: make(map[string]vector.Vector),
	}
	}

