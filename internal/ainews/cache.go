package ainews

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/bailicode/baili-desk/internal/memcache"
)

const cacheSchemaSQL = `
CREATE TABLE IF NOT EXISTS ainews_cache (
    cache_key   TEXT PRIMARY KEY,
    body        BLOB NOT NULL,
    etag        TEXT NOT NULL DEFAULT '',
    fetched_at  INTEGER NOT NULL,
    expires_at  INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ainews_cache_fetched ON ainews_cache(fetched_at DESC);
`

const (
	maxCacheEntries    = 240
	maxMemCacheEntries = 48
	maxMemCacheBytes   = 1 << 20 // 1 MiB L1 budget; SQLite L2 retains up to maxCacheEntries.
)

type cacheEntry struct {
	Body      []byte
	ETag      string
	FetchedAt time.Time
	ExpiresAt time.Time
}

// responseCache 提供字节受限的内存 LRU L1 + 工作台库 SQLite L2 两级缓存。
// db 为 nil 时自动降级为纯内存缓存，不影响模块可用性。
type responseCache struct {
	db  *sql.DB
	mem *memcache.Cache[string, cacheEntry]
}

func newResponseCache(db *sql.DB) (*responseCache, error) {
	if db != nil {
		if _, err := db.Exec(cacheSchemaSQL); err != nil {
			return nil, fmt.Errorf("初始化 AI 新闻缓存表失败: %w", err)
		}
	}
	return &responseCache{
		db: db,
		mem: memcache.New[string, cacheEntry](memcache.Options{
			MaxBytes:   maxMemCacheBytes,
			MaxEntries: maxMemCacheEntries,
		}),
	}, nil
}

func entrySize(key string, e cacheEntry) int64 {
	return int64(len(key) + len(e.Body) + len(e.ETag) + 64)
}

func (c *responseCache) get(key string) (cacheEntry, bool) {
	if e, _, ok := c.mem.GetStale(key); ok {
		return e, true
	}

	if c.db == nil {
		return cacheEntry{}, false
	}

	var (
		body      []byte
		etag      string
		fetchedAt int64
		expiresAt int64
	)
	err := c.db.QueryRow(
		`SELECT body, etag, fetched_at, expires_at FROM ainews_cache WHERE cache_key = ?`,
		key,
	).Scan(&body, &etag, &fetchedAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) || err != nil || len(body) == 0 {
		return cacheEntry{}, false
	}

	e := cacheEntry{
		Body:      body,
		ETag:      etag,
		FetchedAt: time.Unix(fetchedAt, 0).UTC(),
		ExpiresAt: time.Unix(expiresAt, 0).UTC(),
	}

	c.mem.Put(key, e, entrySize(key, e), 0)
	return e, true
}

func (c *responseCache) put(key string, e cacheEntry) {
	cp := cloneEntry(e)
	c.mem.Put(key, cp, entrySize(key, cp), 0)

	if c.db == nil {
		return
	}
	_, _ = c.db.Exec(
		`INSERT INTO ainews_cache(cache_key, body, etag, fetched_at, expires_at)
		 VALUES(?, ?, ?, ?, ?)
		 ON CONFLICT(cache_key) DO UPDATE SET
		     body = excluded.body,
		     etag = excluded.etag,
		     fetched_at = excluded.fetched_at,
		     expires_at = excluded.expires_at`,
		key, cp.Body, cp.ETag, cp.FetchedAt.UTC().Unix(), cp.ExpiresAt.UTC().Unix(),
	)
	c.pruneDB()
}

func (c *responseCache) touch(key string, fetchedAt, expiresAt time.Time, etag string) (cacheEntry, bool) {
	existing, ok := c.get(key)
	if !ok {
		return cacheEntry{}, false
	}
	existing.FetchedAt = fetchedAt.UTC()
	existing.ExpiresAt = expiresAt.UTC()
	if etag != "" {
		existing.ETag = etag
	}
	c.put(key, existing)
	return existing, true
}

// ClearMemCache releases L1 in-memory entries while keeping SQLite L2 intact.
func (c *responseCache) ClearMemCache() {
	c.mem.Clear()
}

func (c *responseCache) pruneDB() {
	if c.db == nil {
		return
	}
	_, _ = c.db.Exec(
		`DELETE FROM ainews_cache
		 WHERE cache_key NOT IN (
		     SELECT cache_key FROM ainews_cache ORDER BY fetched_at DESC LIMIT ?
		 )`,
		maxCacheEntries,
	)
}

func cloneEntry(e cacheEntry) cacheEntry {
	cp := make([]byte, len(e.Body))
	copy(cp, e.Body)
	e.Body = cp
	return e
}
