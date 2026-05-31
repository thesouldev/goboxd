package models

import "time"

type Job struct {
	ID        string
	Request   RunRequest
	CreatedAt time.Time
}
