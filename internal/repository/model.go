package repository

import (
	"database/sql"
	"time"
)

type ModelUrl struct {
	ID        int64
	Url       string // parse from [url.Url]
	CreatedAt time.Time
}

type ModelResultUrl struct {
	ID          int64
	IDTargetUrl int64  // References [ModelUrl.ID]
	Status      string //"Up" or "Down". Ignore-Case
	StatusCode  int
	LatensiMs   int64          // parse from [time.Milliseconds]
	MsgErr      sql.NullString // parse from Error() string
	CreatedAt   time.Time
}
