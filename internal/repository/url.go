package repository

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
)

const TABLE_NAME = "target_url"

const TABLE_TARGET_URL = `
	CREATE TABLE IF NOT EXISTS target_url(
		id SERIAL PRIMARY KEY,
		url TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE (url)
	);
`

var ErrUrlNotFound = errors.New("target url not found")

type RespositoryUrl interface {
	AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error)

	DeleteUrl(ctx context.Context, id int) error

	GetAll(ctx context.Context) []ModelUrl
}

type UrlDB struct {
	sLog *slog.Logger
	db   *sql.DB
}

func (db *UrlDB) AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error) {
	query := `INSERT INTO targer_url(url) VALUES ($1) RETRUNING id, created_at;`
	r := ModelUrl{
		Url: new.Url,
	}

	err := db.db.QueryRowContext(ctx, query, new.Url).Scan(&r.ID, &r.CreateAt)
	if err != nil {
		db.sLog.Error("repository-url-AddUrl error", "msg_err", err)
		return new, err
	}
	return r, nil
}

func (db *UrlDB) DeleteUrl(ctx context.Context, id int) error {
	query := `DELETE FROM target_url WHERE id = $1;`
	re, err := db.db.ExecContext(ctx, query, id)
	if err != nil {
		db.sLog.Error("repository-url-DeleteUrl error", "msg_err", err)
		return err
	}
	effect, err := re.RowsAffected()
	if err != nil {
		db.sLog.Error("repository-url-DeleteUrl error", "msg_err", err)
		return err
	}
	if effect < 1 {
		return ErrUrlNotFound
	}
	return nil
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
