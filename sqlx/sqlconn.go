package sqlx

import (
	"context"
	"gorm.io/gorm"
)

type (
	// ExecFn defines the sql exec method.
	ExecFn func(db *gorm.DB) *gorm.DB
	// IndexQueryFn defines the query method that based on unique indexes.
	IndexQueryFn func(db *gorm.DB, v any) (*gorm.DB, error)
	// PrimaryQueryFn defines the query method that based on primary keys.
	PrimaryQueryFn func(db *gorm.DB, v, primary any) error
	// QueryFn defines the query method.
	QueryFn func(db *gorm.DB, v any) error
)

type SqlConn struct {
	db *gorm.DB
}

// NewConn returns a CachedConn with a redis cluster cache.
func NewConn(db *gorm.DB) SqlConn {
	return SqlConn{db: db}
}

func (conn *SqlConn) DB() *gorm.DB {
	return conn.db
}

// Exec runs given exec on given keys, and returns execution result.
func (conn *SqlConn) Exec(exec ExecFn) (*gorm.DB, error) {
	return conn.ExecCtx(context.Background(), exec)
}

// ExecCtx runs given exec on given keys, and returns execution result.
// If DB operation succeeds, it will delete cache with given keys,
// if DB operation fails, it will return nil result and non-nil error,
// if DB operation succeeds but cache deletion fails, it will return result and non-nil error.
func (conn *SqlConn) ExecCtx(ctx context.Context, exec ExecFn) (
	*gorm.DB, error) {
	res := exec(conn.db.WithContext(ctx))
	if res.Error != nil {
		return nil, res.Error
	}

	return res, nil
}

// QueryRow unmarshals into v with given key and query func.
func (conn *SqlConn) QueryRow(v any, query QueryFn) error {
	return conn.QueryRowCtx(context.Background(), v, query)
}

// QueryRowCtx unmarshals into v with given key and query func.
func (conn *SqlConn) QueryRowCtx(ctx context.Context, v any, query QueryFn) error {
	return query(conn.db.WithContext(ctx), v)
}

// QueryRowIndex unmarshals into v with given key.
func (conn *SqlConn) QueryRowIndex(v any, indexQuery IndexQueryFn, primaryQuery PrimaryQueryFn) error {
	return conn.QueryRowIndexCtx(context.Background(), v, indexQuery, primaryQuery)
}

// QueryRowIndexCtx unmarshals into v with given key.
func (conn *SqlConn) QueryRowIndexCtx(ctx context.Context, v any, indexQuery IndexQueryFn,
	primaryQuery PrimaryQueryFn) error {
	primaryKey, err := indexQuery(conn.db.WithContext(ctx), v)
	if err != nil {
		return err
	}

	return primaryQuery(conn.db.WithContext(ctx), v, primaryKey)
}

// QueryRowNoCache unmarshals into v with given statement.
func (conn *SqlConn) QueryRowNoCache(v any, fn QueryFn) error {
	return conn.QueryRowNoCacheCtx(context.Background(), v, fn)
}

// QueryRowNoCacheCtx unmarshals into v with given statement.
func (conn *SqlConn) QueryRowNoCacheCtx(ctx context.Context, v any, fn QueryFn) error {
	return fn(conn.db.WithContext(ctx), v)
}

// QueryRowsNoCache unmarshals into v with given statement.
// It doesn't use cache, because it might cause consistency problem.
func (conn *SqlConn) QueryRowsNoCache(v any, fn QueryFn) error {
	return conn.QueryRowsNoCacheCtx(context.Background(), v, fn)
}

// QueryRowsNoCacheCtx unmarshals into v with given statement.
// It doesn't use cache, because it might cause consistency problem.
func (conn *SqlConn) QueryRowsNoCacheCtx(ctx context.Context, v any, fn QueryFn) error {
	return fn(conn.db.WithContext(ctx), v)
}

// Transact runs given fn in transaction mode.
func (conn *SqlConn) Transact(fn func(*gorm.DB) error) error {
	fnCtx := func(session *gorm.DB) error {
		return fn(session)
	}
	return conn.TransactCtx(context.Background(), fnCtx)
}

// TransactCtx runs given fn in transaction mode.
func (conn *SqlConn) TransactCtx(ctx context.Context, fn func(*gorm.DB) error) error {
	return conn.db.WithContext(ctx).Transaction(fn)
}
