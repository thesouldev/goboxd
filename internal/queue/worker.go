package queue

import (
	"log"

	"github.com/BriefJarl/goboxd-sandbox/internal/runner"
)

type Worker struct {
	ID    int
	Queue *Queue
}

func NewWorker(id int, q *Queue) *Worker {
	return &Worker{
		ID:    id,
		Queue: q,
	}
}

func (w *Worker) Start() {
	go func() {
		for job := range w.Queue.Jobs {

			log.Printf(
				"worker=%d processing job=%s",
				w.ID,
				job.ID,
			)

			results := runner.ExecuteTests(
				job.Language,
				job.Workspace,
				job.Tests,
			)

			job.Result <- results
		}
	}()
}
