package store

import (
	"sync"

	"github.com/aditya-191005/goboxd/internal/models"
)

type Store struct {
	mu      sync.RWMutex
	Results map[string]models.JobResult
}

func New() *Store {
	return &Store{
		Results: make(map[string]models.JobResult),
	}
}

func (s *Store) Set(id string, result models.JobResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Results[id] = result
}

func (s *Store) Get(id string) (models.JobResult, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result, ok := s.Results[id]

	return result, ok
}
