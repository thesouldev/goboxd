package queue

type Queue struct {
	Jobs chan Job
}

func New(size int) *Queue {
	return &Queue{
		Jobs: make(chan Job, size),
	}
}

func (q *Queue) StartWorkers(count int) {
	for i := 1; i <= count; i++ {
		worker := NewWorker(i, q)
		worker.Start()
	}
}
