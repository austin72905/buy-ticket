package eventcache

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"buy-ticket/internal/domain"
	"buy-ticket/internal/repository"

	"github.com/redis/go-redis/v9"
)

type testRedis struct {
	data  map[string]string
	ttl   map[string]time.Duration
	reads int
	err   error
}

func (r *testRedis) Get(_ context.Context, key string) *redis.StringCmd {
	r.reads++
	if r.err != nil {
		return redis.NewStringResult("", r.err)
	}
	if v, ok := r.data[key]; ok {
		return redis.NewStringResult(v, nil)
	}
	return redis.NewStringResult("", redis.Nil)
}

func (r *testRedis) Set(_ context.Context, key string, value any, ttl time.Duration) *redis.StatusCmd {
	if r.ttl != nil {
		r.ttl[key] = ttl
	}
	if b, ok := value.([]byte); ok {
		value = string(b)
	}
	r.data[key] = value.(string)
	return redis.NewStatusResult("OK", nil)
}

func newTestCache(r *testRedis) *Cache {
	return &Cache{redis: r, local: make(map[string]entry)}
}

type eventRepo struct {
	repository.EventRepository
	calls atomic.Int32
	block chan struct{}
	err   error
}

func (r *eventRepo) FindByID(ctx context.Context, id int64) (*domain.Event, error) {
	r.calls.Add(1)
	if r.block != nil {
		select {
		case <-r.block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if r.err != nil {
		return nil, r.err
	}
	return &domain.Event{ID: id, Organizer: &domain.Organizer{Name: "主辦方"}}, nil
}

func (r *eventRepo) List(context.Context) ([]domain.Event, error) {
	return []domain.Event{{ID: 7, Name: "活動"}}, nil
}

type sectionRepo struct {
	repository.SectionRepository
}

func (sectionRepo) ListByEventID(_ context.Context, id int64) ([]domain.Section, error) {
	return []domain.Section{{EventID: id, TotalQuantity: 10, ReservedQuantity: 2}}, nil
}

func TestDisplayCachePolicies(t *testing.T) {
	ctx := context.Background()
	r := &testRedis{data: map[string]string{}, ttl: map[string]time.Duration{}}
	c := newTestCache(r)
	repo := &eventRepo{}
	if _, err := c.Event(ctx, repo, 7); err != nil {
		t.Fatal(err)
	}
	list, err := c.List(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	list[0].Name = "改名"
	sections, err := c.Sections(ctx, sectionRepo{}, 7)
	if err != nil {
		t.Fatal(err)
	}
	sections[0].ReservedQuantity++
	list, err = c.List(ctx, repo)
	if err != nil || list[0].Name != "活動" {
		t.Fatal("修改列表副本不應影響快取")
	}
	sections, err = c.Sections(ctx, sectionRepo{}, 7)
	if err != nil || sections[0].AvailableQuantity() != 8 {
		t.Fatal("修改票區副本不應影響快取")
	}
	for key, limit := range map[string]time.Duration{
		"event:7": 5 * time.Minute, "list": time.Minute, "sections:7": 500 * time.Millisecond,
	} {
		ttl := r.ttl["cache:events:v1:initial:"+key]
		if ttl > limit || ttl < limit*9/10 {
			t.Fatalf("%s 的 Redis 到期時間異常：%v", key, ttl)
		}
	}
}

func TestRedisHitFillsLocal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		r := &testRedis{data: map[string]string{}}
		repo := &eventRepo{}
		first, second := newTestCache(r), newTestCache(r)
		read := func(c *Cache) {
			t.Helper()
			event, err := c.Event(ctx, repo, 7)
			if err != nil || event.ID != 7 || event.Organizer.Name != "主辦方" {
				t.Fatalf("活動內容錯誤：%v，%v", event, err)
			}
			event.Organizer.Name = "修改副本"
		}
		read(first)
		read(second)
		reads := r.reads
		read(second)
		if r.reads != reads || repo.calls.Load() != 1 {
			t.Fatal("第二個實例應由 Redis 回填本地快取")
		}
		time.Sleep(5 * time.Second)
		read(second)
		if r.reads == reads || repo.calls.Load() != 1 {
			t.Fatal("本地過期後應從 Redis 重新載入")
		}
		first.Invalidate(ctx)
		time.Sleep(5 * time.Second)
		read(second)
		if repo.calls.Load() != 2 {
			t.Fatal("版本切換後應重新讀取資料庫")
		}
	})
}

func TestSingleflightSurvivesCallerCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newTestCache(&testRedis{data: map[string]string{}})
		repo := &eventRepo{block: make(chan struct{})}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 21)
		read := func(ctx context.Context) {
			_, err := c.Event(ctx, repo, 10)
			done <- err
		}
		go read(ctx)
		synctest.Wait()
		for range 20 {
			go read(context.Background())
		}
		synctest.Wait()
		cancel()
		if !errors.Is(<-done, context.Canceled) {
			t.Fatal("首位使用者應能取消等待")
		}
		close(repo.block)
		for range 20 {
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		}
		if repo.calls.Load() != 1 {
			t.Fatal("同一活動的併發查詢應只讀取一次資料庫")
		}
	})
}

func TestRedisFallbackAndDatabaseRetry(t *testing.T) {
	c := newTestCache(&testRedis{err: errors.New("Redis 無法連線")})
	repo := &eventRepo{err: repository.ErrEventNotFound}
	ctx := context.Background()
	if _, err := c.Event(ctx, repo, 1); !errors.Is(err, repository.ErrEventNotFound) {
		t.Fatal(err)
	}
	repo.err = nil
	for _, id := range []int64{1, 1, 2} {
		if event, err := c.Event(ctx, repo, id); err != nil || event.ID != id {
			t.Fatalf("查詢活動 %d 失敗：%v", id, err)
		}
	}
	if repo.calls.Load() != 3 {
		t.Fatal("不應快取錯誤，Redis 異常時本地快取仍應生效")
	}
}
