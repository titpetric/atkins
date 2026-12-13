package storage

import (
	"context"
	"database/sql"

	"github.com/titpetric/pdo"
)

// rowQuery holds a statement, its arguments and any error that built it.
type rowQuery struct {
	statement string
	args      []any
	err       error
}

// selectRows returns the rows the query selects, or the error of building or running it.
func selectRows[T any](ctx context.Context, db *sql.DB, query rowQuery) ([]T, error) {
	if query.err != nil {
		return nil, query.err
	}
	client := pdo.New(db)
	defer client.Close()
	return client.Select[T](ctx, query.statement, query.args...)
}

// selectRow returns the first row the query selects, or the error of building or running it.
func selectRow[T any](ctx context.Context, db *sql.DB, query rowQuery) (*T, error) {
	if query.err != nil {
		return nil, query.err
	}
	client := pdo.New(db)
	defer client.Close()
	return client.Get[T](ctx, query.statement, query.args...)
}

// selectFound returns the first row the query selects, ErrNotFound when there is none.
func selectFound[T any](ctx context.Context, db *sql.DB, query rowQuery) (*T, error) {
	value, err := selectRow[T](ctx, db, query)
	return value, notFound(err)
}

// foldRows returns the folded rows, or the error of the query that read them.
func foldRows[T, U any](rows []T, err error, fn func([]T) []U) ([]U, error) {
	if err != nil {
		return nil, err
	}
	return fn(rows), nil
}

// deref returns the value the query points at and its error.
func deref[T any](value *T, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, err
	}
	return *value, nil
}
