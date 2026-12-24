package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

const TABLE_TARGET_URL = `
	CREATE TABLE IF NOT EXISTS target_url(
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		url TEXT NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		UNIQUE (url)
	);
`

type RepositoryUrl interface {
	AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error)

	DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error)

	GetAll(ctx context.Context) ([]ModelUrl, error)
}

type UrlDB struct {
	db *sql.DB
}

func (db *UrlDB) RepositoryUrl() RepositoryUrl {
	return db
}

func (db *UrlDB) WithCache(ctx context.Context) (RepositoryUrl, error) {
	c, err := NewCacheUrl(ctx, db)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (db *UrlDB) AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error) {
	query := `INSERT INTO target_url(url) VALUES ($1) RETURNING id, created_at;`
	r := ModelUrl{
		Url: new.Url,
	}

	err := db.db.QueryRowContext(ctx, query, new.Url).Scan(&r.ID, &r.CreatedAt)
	if err != nil {
		if IsErrUniqueConstraint(err) {
			return new, ErrUrlExists
		} else {
			return new, err
		}
	}
	return r, nil
}

func (db *UrlDB) DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error) {
	query := `DELETE FROM target_url WHERE id = $1 RETURNING id, url, created_at;`
	err = db.db.QueryRowContext(ctx, query, id).Scan(&old.ID, &old.Url, &old.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return old, ErrUrlNotFound
		}
		return old, err
	}
	return old, nil
}

func (db *UrlDB) GetAll(ctx context.Context) ([]ModelUrl, error) {
	query := `SELECT id, url, created_at FROM target_url;`
	result := make([]ModelUrl, 0, 10)
	rows, err := db.db.QueryContext(ctx, query)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	var dump = ModelUrl{}
	for rows.Next() {
		err := rows.Scan(&dump.ID, &dump.Url, &dump.CreatedAt)
		if err != nil {
			break
		}
		result = append(result, dump)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	return result, nil
}

// Repository Dummy digunakan hanya untuk test
type NullRepositoryUrl struct{}

func (e NullRepositoryUrl) AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error) {
	time.Sleep(time.Microsecond * 100)
	return new, nil
}

func (e NullRepositoryUrl) DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error) {
	time.Sleep(time.Microsecond * 100)

	return ModelUrl{ID: id}, nil
}

func (e NullRepositoryUrl) GetAll(ctx context.Context) ([]ModelUrl, error) {
	time.Sleep(time.Microsecond * 100)

	return []ModelUrl{}, nil
}

func (e NullRepositoryUrl) WithCache() RepositoryUrl {
	fmt.Println("Danger use Repository For DEBUG!!")
	time.Sleep(time.Second * 3)
	return &RepositoryWithCache{
		mtx:   &sync.RWMutex{},
		cache: make(map[int64]ModelUrl, 50),
		db:    e,
	}
}
