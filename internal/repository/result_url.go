package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type RepositoryResultUrl interface {
	SaveResult(ctx context.Context, new ModelResultUrl) (int64, error)

	SaveManyResult(ctx context.Context, new ...ModelResultUrl) (int64, error)

	GetResult(ctx context.Context, targetID int64, limit int) ([]ModelResultUrl, error)
}

type DBResultUrl struct {
	DB *sql.DB
}

func (db *DBResultUrl) RepositoryResultUrl() RepositoryResultUrl {
	return db
}

func FormatParamSql(l int, lenParams int) string {
	maker := make([]string, lenParams)
	args := make([]string, 0, lenParams)
	count := 0
	for i := range l {
		maker[count] = fmt.Sprintf("$%d", (i + 1))
		if ((i + 1) % lenParams) == 0 {
			args = append(args, fmt.Sprintf("(%s)", strings.Join(maker, ", ")))
			count = 0
			continue
		}
		count++
	}
	return strings.Join(args, ", ") + ";"
}

func MakerParameterResultURLSql(v ...ModelResultUrl) (string, []any) {
	params := make([]any, 0, len(v))
	for _, model := range v {
		params = append(params, model.IDTargetUrl, model.Status, model.StatusCode, model.LatensiMs, model.MsgErr)
	}
	param := FormatParamSql(len(params), 5)
	return param, params
}

func (db *DBResultUrl) SaveResult(ctx context.Context, new ModelResultUrl) (int64, error) {
	return db.SaveManyResult(ctx, new)
}

func (db *DBResultUrl) SaveManyResult(ctx context.Context, new ...ModelResultUrl) (int64, error) {
	if len(new) == 0 {
		return 0, nil
	}

	q, v := MakerParameterResultURLSql(new...)
	query := "INSERT INTO result_url (target_url_id, status, status_code, latensi_ms, msg_err) VALUES " + q
	result, err := db.DB.ExecContext(ctx, query, v...)
	if err != nil {
		return -1, err
	}
	return result.RowsAffected()
}

func (db *DBResultUrl) GetResult(ctx context.Context, targetID int64, limit int) ([]ModelResultUrl, error) {
	if limit < 10 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	query := `
		SELECT id, target_url_id, status, status_code, latensi_ms, msg_err, created_at
		FROM result_url
		WHERE target_url_id = $1 AND created_at <= NOW()
		ORDER BY created_at DESC
		LIMIT $2;
		`

	s := make([]ModelResultUrl, 0, limit)
	rows, err := db.DB.QueryContext(ctx, query, targetID, limit)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	resultUrl := ModelResultUrl{}
	for rows.Next() {
		err := rows.Scan(&resultUrl.ID, &resultUrl.IDTargetUrl, &resultUrl.Status, &resultUrl.StatusCode, &resultUrl.LatensiMs, &resultUrl.MsgErr, &resultUrl.CreatedAt)
		if err != nil {
			return s, err
		}
		s = append(s, resultUrl)
	}
	if err := rows.Err(); err != nil {
		return s, err
	}
	return s, nil
}
