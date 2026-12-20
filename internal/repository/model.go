package repository

import "time"

type ModelUrl struct {
	ID       int
	Url      string
	CreateAt time.Time
}
