package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// pgx_err_code: [https://github.com/jackc/pgerrcode/blob/master/errcode.go#L494]
//
// Class 23 — Integrity Constraint Violation
var (
	IntegrityConstraintViolation = "23000"
	RestrictViolation            = "23001"
	NotNullViolation             = "23502"
	ForeignKeyViolation          = "23503"
	UniqueViolation              = "23505"
	CheckViolation               = "23514"
	ExclusionViolation           = "23P01"
)

type tableColumnName struct {
	columnName string
	typeErr    string
}

var listConstraintDB = map[string]tableColumnName{
	// constraint target_url
	"target_url_url_key":      tableColumnName{columnName: "url", typeErr: UniqueViolation},
	"target_url_url_not_null": tableColumnName{columnName: "url", typeErr: NotNullViolation},

	// constraint result_url
	"result_url_latensi_ms_not_null":    tableColumnName{columnName: "latensi_ms", typeErr: NotNullViolation},
	"result_url_status_check":           tableColumnName{columnName: "status", typeErr: CheckViolation},
	"result_url_status_not_null":        tableColumnName{columnName: "status", typeErr: NotNullViolation},
	"result_url_status_code_check":      tableColumnName{columnName: "status_code", typeErr: CheckViolation},
	"result_url_status_code_not_null":   tableColumnName{columnName: "status_code", typeErr: NotNullViolation},
	"result_url_target_url_id_not_null": tableColumnName{columnName: "target_url_id", typeErr: NotNullViolation},
	"result_url_target_url_id_fkey":     tableColumnName{columnName: "target_url_id", typeErr: ForeignKeyViolation},
}
var ErrUrlNotFound = errors.New("target url not found")

type InsertRepositoryErr struct {
	Msg string
}

func (e *InsertRepositoryErr) Error() string {
	return e.Msg
}
func ErrInsert(e error) error {
	if pgErr, ok := convertFromPgError(e); ok {
		return fromConstraintTable(pgErr)
	} else {
		return e
	}
}

func fromConstraintTable(err *pgconn.PgError) error {
	pgxErr, ok := listConstraintDB[err.ConstraintName]
	if !ok {
		return err
	}
	if pgxErr.columnName == "target_url_id" {
		if pgxErr.typeErr == NotNullViolation || pgxErr.typeErr == ForeignKeyViolation {
			return ErrUrlNotFound
		}
	}

	switch pgxErr.typeErr {
	case UniqueViolation:
		return &InsertRepositoryErr{Msg: pgxErr.columnName + " tidak boleh sama"}
	case NotNullViolation:
		return &InsertRepositoryErr{Msg: pgxErr.columnName + " tidak boleh null/kosong"}
	case CheckViolation:
		msg := ""
		switch pgxErr.columnName {
		case "status":
			msg = " tidak boleh null/kosong"
		case "status_code":
			msg = " tidak boleh pakai angka negatif"
		}
		return &InsertRepositoryErr{Msg: pgxErr.columnName + msg}
	}
	return err
}

// Error Insert Table target_url
var ErrInsertUrlExists = errors.New("target url exists")
var ErrInsertUrlEmpty = errors.New("target url tidak boleh null/kosong")

func convertFromPgError(err error) (*pgconn.PgError, bool) {
	return errors.AsType[*pgconn.PgError](err)
}

func IntoErrorPgx(e error) (*pgconn.PgError, bool) {
	return convertFromPgError(e)
}
