package repository

import "time"

type ModelUrl struct {
	ID        int64
	Url       string
	CreatedAt time.Time
}
