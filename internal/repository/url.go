package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

type RepositoryUrl interface {
	AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error)

	DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error)

	GetAll(ctx context.Context) ([]ModelUrl, error)

	GetByID(ctx context.Context, id int64) (ModelUrl, error)
}

type UrlDB struct {
	DB *sql.DB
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
	err := db.DB.QueryRowContext(ctx, query, new.Url).Scan(&r.ID, &r.CreatedAt)
	if err != nil {
		return new, err
	}
	return r, nil
}

func (db *UrlDB) DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error) {
	query := `DELETE FROM target_url WHERE id = $1 RETURNING id, url, created_at;`
	err = db.DB.QueryRowContext(ctx, query, id).Scan(&old.ID, &old.Url, &old.CreatedAt)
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
	rows, err := db.DB.QueryContext(ctx, query)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	var dump = ModelUrl{}
	for rows.Next() {
		err := rows.Scan(&dump.ID, &dump.Url, &dump.CreatedAt)
		if err != nil {
			return result, err
		}
		result = append(result, dump)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	return result, nil
}

func (db *UrlDB) GetByID(ctx context.Context, id int64) (ModelUrl, error) {
	query := `SELECT id, url, created_at FROM target_url WHERE id = $1;`
	m := ModelUrl{}
	err := db.DB.QueryRowContext(ctx, query, id).Scan(&m.ID, &m.Url, m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return m, ErrUrlNotFound
		} else {
			return m, err
		}
	}
	return m, nil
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

func (e NullRepositoryUrl) GetByID(ctx context.Context, id int64) (ModelUrl, error) {
	return ModelUrl{ID: id}, nil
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
