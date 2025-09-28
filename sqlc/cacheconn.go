package sqlc

import (
	"context"
	"errors"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/syncx"
	"gorm.io/gorm"
	"time"
)

const cacheSafeGapBetweenIndexAndPrimary = time.Second * 5

var ErrNoCache = errors.New("cache: no rows in result set")

var (
	// can't use one SingleFlight per conn, because multiple conns may share the same cache key.
	singleFlights = syncx.NewSingleFlight()
	stats         = cache.NewStat("sqlc")
)

type (
	// ExecFn defines the sql exec method.
	ExecFn       func(conn *gorm.DB) *gorm.DB
	ExecResultFn func(conn *gorm.DB) error
	// IndexQueryFn defines the query method that based on unique indexes.
	IndexQueryFn func(conn *gorm.DB, v any) (any, error)
	// PrimaryQueryFn defines the query method that based on primary keys.
	PrimaryQueryFn func(conn *gorm.DB, v, primary any) error
	// QueryFn defines the query method.
	QueryFn func(conn *gorm.DB, v any) error
)

type CachedConn struct {
	db    *gorm.DB
	cache cache.Cache
}

// NewConn returns a CachedConn with a redis cluster cache.
func NewConn(db *gorm.DB, c cache.CacheConf, opts ...cache.Option) CachedConn {
	opts = append([]cache.Option{cache.WithExpiry(time.Hour * 24)}, opts...)
	cc := cache.New(c, singleFlights, stats, ErrNoCache, opts...)
	return NewConnWithCache(db, cc)
}

// NewConnWithCache returns a CachedConn with a custom cache.
func NewConnWithCache(db *gorm.DB, c cache.Cache) CachedConn {
	return CachedConn{
		db:    db,
		cache: c,
	}
}

// NewNodeConn returns a CachedConn with a redis node cache.
func NewNodeConn(db *gorm.DB, rds *redis.Redis, opts ...cache.Option) CachedConn {
	c := cache.NewNode(rds, singleFlights, stats, ErrNoCache, opts...)
	return NewConnWithCache(db, c)
}

func (cc CachedConn) DB() *gorm.DB {
	return cc.db
}

// DelCache deletes cache with keys.
func (cc CachedConn) DelCache(keys ...string) error {
	return cc.DelCacheCtx(context.Background(), keys...)
}

// DelCacheCtx deletes cache with keys.
func (cc CachedConn) DelCacheCtx(ctx context.Context, keys ...string) error {
	return cc.cache.DelCtx(ctx, keys...)
}

// GetCache unmarshals cache with given key into v.
func (cc CachedConn) GetCache(key string, v any) error {
	return cc.GetCacheCtx(context.Background(), key, v)
}

// GetCacheCtx unmarshals cache with given key into v.
func (cc CachedConn) GetCacheCtx(ctx context.Context, key string, v any) error {
	return cc.cache.GetCtx(ctx, key, v)
}

// Exec runs given exec on given keys, and returns execution result.
func (cc CachedConn) Exec(exec ExecFn, keys ...string) (*gorm.DB, error) {
	return cc.ExecCtx(context.Background(), exec, keys...)
}

// ExecCtx runs given exec on given keys, and returns execution result.
// If DB operation succeeds, it will delete cache with given keys,
// if DB operation fails, it will return nil result and non-nil error,
// if DB operation succeeds but cache deletion fails, it will return result and non-nil error.
func (cc CachedConn) ExecCtx(ctx context.Context, exec ExecFn, keys ...string) (
	*gorm.DB, error) {
	res := exec(cc.db.WithContext(ctx))
	if res.Error != nil {
		return nil, res.Error
	}

	return res, cc.DelCacheCtx(ctx, keys...)
}

// ExecNoCache runs exec with given sql statement, without affecting cache.
func (cc CachedConn) ExecNoCache(exec ExecFn) (*gorm.DB, error) {
	return cc.ExecNoCacheCtx(context.Background(), exec)
}

// ExecNoCacheCtx runs exec with given sql statement, without affecting cache.
func (cc CachedConn) ExecNoCacheCtx(ctx context.Context, exec ExecFn) (*gorm.DB, error) {
	res := exec(cc.db.WithContext(ctx))
	return res, res.Error
}

func (cc CachedConn) TransCtx(ctx context.Context, exec ExecResultFn, keys ...string) error {
	tx := cc.db.WithContext(ctx).Begin()

	if err := exec(tx); err != nil {
		tx.Callback()
		return err
	}
	tx.Commit()

	return cc.DelCacheCtx(ctx, keys...)
}

func (cc CachedConn) TransNoCacheCtx(ctx context.Context, exec ExecResultFn) error {
	tx := cc.db.WithContext(ctx).Begin()

	if err := exec(tx); err != nil {
		tx.Callback()
		return err
	}
	tx.Commit()

	return nil
}

// QueryRow unmarshals into v with given key and query func.
func (cc CachedConn) QueryRow(v any, key string, query QueryFn) error {
	return cc.QueryRowCtx(context.Background(), v, key, query)
}

// QueryRowCtx unmarshals into v with given key and query func.
func (cc CachedConn) QueryRowCtx(ctx context.Context, v any, key string, query QueryFn) error {
	return cc.cache.TakeCtx(ctx, v, key, func(v any) error {
		return query(cc.db.WithContext(ctx), v)
	})
}

// QueryRowIndex unmarshals into v with given key.
func (cc CachedConn) QueryRowIndex(v any, key string, keyer func(primary any) string,
	indexQuery IndexQueryFn, primaryQuery PrimaryQueryFn) error {
	return cc.QueryRowIndexCtx(context.Background(), v, key, keyer, indexQuery, primaryQuery)
}

// QueryRowIndexCtx unmarshals into v with given key.
func (cc CachedConn) QueryRowIndexCtx(ctx context.Context, v any, key string,
	keyer func(primary any) string, indexQuery IndexQueryFn,
	primaryQuery PrimaryQueryFn) error {
	var primaryKey any
	var found bool

	if err := cc.cache.TakeWithExpireCtx(ctx, &primaryKey, key,
		func(val any, expire time.Duration) (err error) {
			primaryKey, err = indexQuery(cc.db.WithContext(ctx), v)
			if err != nil {
				return err
			}

			found = true
			return cc.cache.SetWithExpireCtx(ctx, keyer(primaryKey), v,
				expire+cacheSafeGapBetweenIndexAndPrimary)
		}); err != nil {
		return err
	}

	if found {
		return nil
	}

	return cc.cache.TakeCtx(ctx, v, keyer(primaryKey), func(v any) error {
		return primaryQuery(cc.db.WithContext(ctx), v, primaryKey)
	})
}

// QueryRowNoCache unmarshals into v with given statement.
func (cc CachedConn) QueryRowNoCache(v any, fn QueryFn) error {
	return cc.QueryRowNoCacheCtx(context.Background(), v, fn)
}

// QueryRowNoCacheCtx unmarshals into v with given statement.
func (cc CachedConn) QueryRowNoCacheCtx(ctx context.Context, v any, fn QueryFn) error {
	return fn(cc.db.WithContext(ctx), v)
}

// QueryRowsNoCache unmarshals into v with given statement.
// It doesn't use cache, because it might cause consistency problem.
func (cc CachedConn) QueryRowsNoCache(v any, fn QueryFn) error {
	return cc.QueryRowsNoCacheCtx(context.Background(), v, fn)
}

// QueryRowsNoCacheCtx unmarshals into v with given statement.
// It doesn't use cache, because it might cause consistency problem.
func (cc CachedConn) QueryRowsNoCacheCtx(ctx context.Context, v any, fn QueryFn) error {
	return fn(cc.db.WithContext(ctx), v)
}

// SetCache sets v into cache with given key.
func (cc CachedConn) SetCache(key string, val any) error {
	return cc.SetCacheCtx(context.Background(), key, val)
}

// SetCacheCtx sets v into cache with given key.
func (cc CachedConn) SetCacheCtx(ctx context.Context, key string, val any) error {
	return cc.cache.SetCtx(ctx, key, val)
}

// SetCacheWithExpire sets v into cache with given key with given expire.
func (cc CachedConn) SetCacheWithExpire(key string, val any, expire time.Duration) error {
	return cc.SetCacheWithExpireCtx(context.Background(), key, val, expire)
}

// SetCacheWithExpireCtx sets v into cache with given key with given expire.
func (cc CachedConn) SetCacheWithExpireCtx(ctx context.Context, key string, val any,
	expire time.Duration) error {
	return cc.cache.SetWithExpireCtx(ctx, key, val, expire)
}

// Transact runs given fn in transaction mode.
func (cc CachedConn) Transact(fn func(*gorm.DB) error) error {
	fnCtx := func(session *gorm.DB) error {
		return fn(session)
	}
	return cc.TransactCtx(context.Background(), fnCtx)
}

// TransactCtx runs given fn in transaction mode.
func (cc CachedConn) TransactCtx(ctx context.Context, fn func(*gorm.DB) error) error {
	return cc.db.WithContext(ctx).Transaction(fn)
}
