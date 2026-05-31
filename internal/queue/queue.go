package queue

import (
	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/models"
	"github.com/aditya-191005/goboxd/internal/store"
)

type Queue struct {
	Jobs     chan models.Job
	Store    *store.Store
	Registry config.LanguageRegistry
}

func New(
	size int,
	store *store.Store,
	registry config.LanguageRegistry,
) *Queue {

	return &Queue{
		Jobs:     make(chan models.Job, size),
		Store:    store,
		Registry: registry,
	}
}
