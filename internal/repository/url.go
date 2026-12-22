package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const TABLE_NAME = "target_url"

const TABLE_TARGET_URL = `
	CREATE TABLE IF NOT EXISTS target_url(
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		url TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE (url)
	);
`

type RespositoryUrl interface {
	AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error)

	DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error)

	GetAll(ctx context.Context) []ModelUrl
}

type UrlDB struct {
	sLog *slog.Logger
	db   *sql.DB
}

func (db *UrlDB) RepositoryUrl() RespositoryUrl {
	return db
}

func (db *UrlDB) WithCache() RespositoryUrl {
	db.sLog.Info("repository with cache enable")
	return &RepositoryWithCache{
		mtx:   &sync.Mutex{},
		cache: make(map[int64]ModelUrl, 50),
		db:    db,
	}
}

func (db *UrlDB) AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error) {
	query := `INSERT INTO target_url(url) VALUES ($1) RETURNING id, created_at;`
	r := ModelUrl{
		Url: new.Url,
	}

	err := db.db.QueryRowContext(ctx, query, new.Url).Scan(&r.ID, &r.CreateAt)
	if err != nil {
		if IsErrUniqueConstraint(err) {
			return new, ErrUrlExists
		} else {
			db.sLog.Error("repository-url-AddUrl error", "msg_err", err)
			return new, err
		}
	}
	db.sLog.Info("add new target url", "target_url", r.Url)
	return r, nil
}

func (db *UrlDB) DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error) {
	query := `DELETE FROM target_url WHERE id = $1 RETURNING id, url, created_at;`
	err = db.db.QueryRowContext(ctx, query, id).Scan(&old.ID, &old.Url, &old.CreateAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return old, ErrUrlNotFound
		}
		db.sLog.Error("repository-url-DeleteUrl error", "msg_err", err)
		return old, err
	}

	db.sLog.Info("remove target url", "target_url", old.Url)

	return old, nil
}

func (db *UrlDB) GetAll(ctx context.Context) []ModelUrl {
	query := `SELECT id, url, created_at FROM target_url;`
	result := make([]ModelUrl, 0, 10)
	rows, err := db.db.QueryContext(ctx, query)
	if err != nil {
		return result
	}
	defer rows.Close()

	var dump = ModelUrl{}
	for rows.Next() {
		err := rows.Scan(&dump.ID, &dump.Url, &dump.CreateAt)
		if err != nil {
			db.sLog.Error("repository-url-GetAll error", "msg_err", err)
			break
		}
		result = append(result, dump)
	}
	if rows.Err() != nil {
		db.sLog.Error("repository-url-GetAll error", "msg_err", err)
	}
	return result
}

// Repository Dummy digunkan hanya untuk test
type NullRepositoryUrl struct{}

func (e NullRepositoryUrl) AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error) {
	return new, nil
}

func (e NullRepositoryUrl) DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error) {
	return ModelUrl{ID: id}, nil
}

func (e NullRepositoryUrl) GetAll(ctx context.Context) []ModelUrl {
	return []ModelUrl{}
}

func (e NullRepositoryUrl) WithCache() RespositoryUrl {
	fmt.Println("Danger use Repository For DEBUG!!")
	time.Sleep(time.Second * 3)
	return &RepositoryWithCache{
		mtx:   &sync.Mutex{},
		cache: make(map[int64]ModelUrl, 50),
		db:    e,
	}
}
