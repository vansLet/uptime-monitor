package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// pgx_err_code: [https://github.com/jackc/pgerrcode/blob/master/errcode.go#L494]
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

var ErrUrlNotFound = errors.New("target url not found")

var ErrUrlExists = errors.New("target url exists")

func convertFromPgError(err error) (*pgconn.PgError, bool) {
	return errors.AsType[*pgconn.PgError](err)
}

func IsErrUniqueConstraint(err error) bool {
	if pgErr, ok := convertFromPgError(err); ok {
		if pgErr.Code == UniqueViolation {
			return true
		}
	}
	return false
}
