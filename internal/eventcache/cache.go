// Package eventcache 提供前台活動展示用的本地與 Redis 快取。
package eventcache

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	randv2 "math/rand/v2"
	"slices"
	"strconv"
	"sync"
	"time"

	"buy-ticket/internal/domain"
	"buy-ticket/internal/repository"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const (
	versionKey      = "cache:events:v1:version"
	maxLocalEntries = 1024
)

type redisStore interface {
	Get(context.Context, string) *redis.StringCmd
	Set(context.Context, string, any, time.Duration) *redis.StatusCmd
}

type entry struct {
	value   any
	expires time.Time
}

// Cache 在同一個程序內合併相同查詢，並以 Redis 共用展示資料。
type Cache struct {
	redis redisStore
	group singleflight.Group
	mu    sync.RWMutex
	local map[string]entry
}

// New 建立具有容量上限的活動快取。
func New(client *redis.Client) *Cache {
	return &Cache{redis: client.WithTimeout(150 * time.Millisecond), local: make(map[string]entry)}
}

// Invalidate 切換共用版本，讓更新前尚未完成的查詢只能回寫舊版本。
func (c *Cache) Invalidate(ctx context.Context) {
	if c == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := c.redis.Set(ctx, versionKey, rand.Text(), 0).Err(); err != nil {
		slog.WarnContext(ctx, "event cache invalidation failed", "error", err)
	}
	c.mu.Lock()
	clear(c.local)
	c.mu.Unlock()
}

// Event 取得活動詳情，並複製可變欄位以免修改到快取。
func (c *Cache) Event(ctx context.Context, repo repository.EventRepository, id int64) (*domain.Event, error) {
	if c == nil {
		return repo.FindByID(ctx, id)
	}
	event, err := load(ctx, c, "event:"+strconv.FormatInt(id, 10), 5*time.Second, 5*time.Minute,
		func(ctx context.Context) (*domain.Event, error) { return repo.FindByID(ctx, id) })
	if err != nil || event == nil {
		return nil, err
	}
	copy := cloneEvent(*event)
	return &copy, nil
}

func cloneEvent(event domain.Event) domain.Event {
	if event.Organizer != nil {
		organizer := *event.Organizer
		event.Organizer = &organizer
	}
	event.Sections = slices.Clone(event.Sections)
	return event
}

// List 取得前台活動列表。
func (c *Cache) List(ctx context.Context, repo repository.EventRepository) ([]domain.Event, error) {
	if c == nil {
		return repo.List(ctx)
	}
	events, err := load(ctx, c, "list", 3*time.Second, time.Minute, repo.List)
	result := slices.Clone(events)
	for i := range result {
		result[i] = cloneEvent(result[i])
	}
	return result, err
}

// Sections 共用票區及餘票快照，兩層各最多保留半秒。
func (c *Cache) Sections(ctx context.Context, repo repository.SectionRepository, id int64) ([]domain.Section, error) {
	if c == nil {
		return repo.ListByEventID(ctx, id)
	}
	sections, err := load(ctx, c, "sections:"+strconv.FormatInt(id, 10), 500*time.Millisecond, 500*time.Millisecond,
		func(ctx context.Context) ([]domain.Section, error) { return repo.ListByEventID(ctx, id) })
	return slices.Clone(sections), err
}

func (c *Cache) getLocal(key string) (any, bool) {
	c.mu.RLock()
	item, ok := c.local[key]
	c.mu.RUnlock()
	return item.value, ok && time.Now().Before(item.expires)
}

func (c *Cache) setLocal(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.local) >= maxLocalEntries {
		now := time.Now()
		for k, item := range c.local {
			if !now.Before(item.expires) {
				delete(c.local, k)
			}
		}
		if len(c.local) >= maxLocalEntries {
			for k := range c.local {
				delete(c.local, k)
				break
			}
		}
	}
	c.local[key] = entry{value: value, expires: time.Now().Add(ttl)}
}

// readRedis 取得展示資料和回寫鍵。Redis 異常時回傳空鍵，讓本次查詢直接使用資料庫。
func readRedis[T any](ctx context.Context, c *Cache, key string) (T, string, bool) {
	var zero T
	ctx, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
	defer cancel()
	version, err := c.redis.Get(ctx, versionKey).Result()
	if errors.Is(err, redis.Nil) {
		version = "initial"
	} else if err != nil {
		return zero, "", false
	}
	redisKey := "cache:events:v1:" + version + ":" + key
	data, err := c.redis.Get(ctx, redisKey).Bytes()
	if errors.Is(err, redis.Nil) {
		return zero, redisKey, false
	}
	if err != nil {
		return zero, "", false
	}
	var value T
	if string(data) == "null" || json.Unmarshal(data, &value) != nil {
		return zero, redisKey, false
	}
	return value, redisKey, true
}

func load[T any](ctx context.Context, c *Cache, key string, localTTL, redisTTL time.Duration, query func(context.Context) (T, error)) (T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if value, ok := c.getLocal(key); ok {
		return value.(T), nil
	}
	result := c.group.DoChan(key, func() (any, error) {
		if value, ok := c.getLocal(key); ok {
			return value, nil
		}
		// 共用查詢不受第一位請求者斷線影響，各呼叫者仍可自行停止等待。
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		value, redisKey, hit := readRedis[T](loadCtx, c, key)
		if hit {
			c.setLocal(key, value, localTTL)
			return value, nil
		}

		value, queryErr := query(loadCtx)
		if queryErr != nil {
			return nil, queryErr
		}
		c.setLocal(key, value, localTTL)
		if redisKey != "" {
			if data, marshalErr := json.Marshal(value); marshalErr == nil {
				// 將過期時間隨機縮短最多一成，分散同時回源的流量。
				ttl := redisTTL - randv2.N(redisTTL/10)
				_ = c.redis.Set(loadCtx, redisKey, data, ttl).Err()
			}
		}
		return value, nil
	})
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case r := <-result:
		if r.Err != nil {
			return zero, r.Err
		}
		return r.Val.(T), nil
	}
}
