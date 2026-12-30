package history

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"hello/internal/model/entity"
	"hello/internal/platform/cachekit"
)

type stubHistoryCache struct {
	mu      sync.Mutex
	data    map[string]string
	ttl     map[string]time.Duration
	failSet bool
}

func newStubHistoryCache() *stubHistoryCache {
	return &stubHistoryCache{
		data: map[string]string{},
		ttl:  map[string]time.Duration{},
	}
}

func (s *stubHistoryCache) Ping(context.Context) error { return nil }

func (s *stubHistoryCache) Get(_ context.Context, key string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.data[key]
	return v, ok, nil
}

func (s *stubHistoryCache) SetEX(_ context.Context, key, value string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failSet {
		return errors.New("redis write failed")
	}
	s.data[key] = value
	s.ttl[key] = ttl
	return nil
}

func (s *stubHistoryCache) Del(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
	delete(s.ttl, key)
	return nil
}

func (s *stubHistoryCache) getRaw(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.data[key]
	return v, ok
}

func (s *stubHistoryCache) MGet(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}
func (s *stubHistoryCache) Set(context.Context, string, string) error { return nil }
func (s *stubHistoryCache) SetNXEX(context.Context, string, string, time.Duration) (bool, error) {
	return true, nil
}
func (s *stubHistoryCache) Exists(context.Context, string) (bool, error) { return false, nil }
func (s *stubHistoryCache) Incr(context.Context, string) (int64, error)  { return 0, nil }
func (s *stubHistoryCache) Decr(context.Context, string) (int64, error)  { return 0, nil }
func (s *stubHistoryCache) IncrBy(context.Context, string, int64) (int64, error) {
	return 0, nil
}
func (s *stubHistoryCache) Expire(context.Context, string, time.Duration) error { return nil }
func (s *stubHistoryCache) TTL(context.Context, string) (int, error)            { return 0, nil }
func (s *stubHistoryCache) Persist(context.Context, string) error               { return nil }
func (s *stubHistoryCache) HashIncrBy(context.Context, string, string, int64) (int64, error) {
	return 0, nil
}
func (s *stubHistoryCache) HashSet(context.Context, string, string, string) error { return nil }
func (s *stubHistoryCache) HashGet(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}
func (s *stubHistoryCache) HashGetAll(context.Context, string) (map[string]string, error) {
	return map[string]string{}, nil
}
func (s *stubHistoryCache) ListPush(context.Context, string, string) error  { return nil }
func (s *stubHistoryCache) ListLPush(context.Context, string, string) error { return nil }
func (s *stubHistoryCache) ListTrim(context.Context, string, int64, int64) error {
	return nil
}
func (s *stubHistoryCache) ListLen(context.Context, string) (int64, error) { return 0, nil }
func (s *stubHistoryCache) ListRange(context.Context, string, int64, int64) ([]string, error) {
	return nil, nil
}
func (s *stubHistoryCache) ListIndex(context.Context, string, int64) (string, error) {
	return "", nil
}
func (s *stubHistoryCache) ListSet(context.Context, string, int64, string) error { return nil }
func (s *stubHistoryCache) SetAdd(context.Context, string, ...string) error      { return nil }
func (s *stubHistoryCache) SetIsMember(context.Context, string, string) (bool, error) {
	return false, nil
}
func (s *stubHistoryCache) SetMembers(context.Context, string) ([]string, error) { return nil, nil }
func (s *stubHistoryCache) SetRemove(context.Context, string, ...string) error   { return nil }
func (s *stubHistoryCache) SortedSetAdd(context.Context, string, float64, string) error {
	return nil
}
func (s *stubHistoryCache) GeoAdd(context.Context, string, string, float64, float64) error {
	return nil
}
func (s *stubHistoryCache) GeoRemove(context.Context, string, ...string) error { return nil }
func (s *stubHistoryCache) GeoSearchByRadiusWithDist(context.Context, string, float64, float64, float64, int) ([]cachekit.GeoMemberDist, error) {
	return nil, nil
}
func (s *stubHistoryCache) GeoPosBatch(context.Context, string, []string) (map[string]struct{}, error) {
	return map[string]struct{}{}, nil
}
func (s *stubHistoryCache) SortedSetRemove(context.Context, string, ...string) error { return nil }
func (s *stubHistoryCache) SortedSetScores(context.Context, string, []string) (map[string]float64, error) {
	return map[string]float64{}, nil
}
func (s *stubHistoryCache) SortedSetRevRangeWithScores(context.Context, string, int64, int64) ([]cachekit.ZSetMemberScore, error) {
	return nil, nil
}
func (s *stubHistoryCache) SortedSetRange(context.Context, string, int64, int64) ([]string, error) {
	return nil, nil
}
func (s *stubHistoryCache) SortedSetCard(context.Context, string) (int64, error) { return 0, nil }
func (s *stubHistoryCache) SetIsMemberBatch(context.Context, string, []string) (map[string]bool, error) {
	return map[string]bool{}, nil
}
func (s *stubHistoryCache) SetAddWithExpire(context.Context, string, time.Duration, ...string) error {
	return nil
}
func (s *stubHistoryCache) Eval(context.Context, string, []string, []string) (string, error) {
	return "", nil
}

func withStubHistoryCache(t *testing.T) *stubHistoryCache {
	t.Helper()
	stub := newStubHistoryCache()
	prev := historyCache
	historyCache = &cacheRepo{cache: stub}
	t.Cleanup(func() {
		historyCache = prev
	})
	return stub
}

func TestHistoryRebuildTruthy(t *testing.T) {
	for _, raw := range []string{"1", "true", "YES", " True "} {
		if !HistoryRebuildTruthy(raw) {
			t.Fatalf("want true for %q", raw)
		}
	}
	for _, raw := range []string{"", "0", "false", "no", "rebuild"} {
		if HistoryRebuildTruthy(raw) {
			t.Fatalf("want false for %q", raw)
		}
	}
}

func TestRebuildHistoryReadModelOverwritesStaleCache(t *testing.T) {
	stub := withStubHistoryCache(t)
	ctx := context.Background()
	deviceNo := "DEVREBUILD1"
	listKey, err := cachekit.HistoryListKey(deviceNo)
	if err != nil {
		t.Fatal(err)
	}
	latestKey, err := cachekit.HistoryLatestKey(deviceNo)
	if err != nil {
		t.Fatal(err)
	}
	stale := []entity.History{{Id: 1, DeviceNo: deviceNo, EventId: 9, StartTime: 10}}
	if err = historyCache.setHistoryList(ctx, deviceNo, stale); err != nil {
		t.Fatal(err)
	}
	if err = historyCache.setLatestHistory(ctx, deviceNo, stale[0]); err != nil {
		t.Fatal(err)
	}

	fresh := []entity.History{
		{Id: 3, DeviceNo: deviceNo, EventId: 2, StartTime: 30},
		{Id: 2, DeviceNo: deviceNo, EventId: 1, StartTime: 20},
	}
	prevQuery := queryDeviceHistoryFromDB
	queryDeviceHistoryFromDB = func(context.Context, string) ([]entity.History, error) {
		return fresh, nil
	}
	t.Cleanup(func() { queryDeviceHistoryFromDB = prevQuery })

	got, err := ListDeviceHistoryPageV2(ctx, deviceNo, 1, 20, 0, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || len(got.List) != 2 || got.List[0].Id != 3 {
		t.Fatalf("rebuild page got=%+v", got)
	}

	raw, ok := stub.getRaw(listKey)
	if !ok {
		t.Fatal("list cache missing after rebuild")
	}
	var cached []entity.History
	if err = json.Unmarshal([]byte(raw), &cached); err != nil {
		t.Fatal(err)
	}
	if len(cached) != 2 || cached[0].Id != 3 {
		t.Fatalf("list cache=%v", cached)
	}
	if stub.ttl[listKey] != historyListCacheTTL {
		t.Fatalf("list ttl=%v", stub.ttl[listKey])
	}
	latestRaw, ok := stub.getRaw(latestKey)
	if !ok {
		t.Fatal("latest cache missing after rebuild")
	}
	var latest entity.History
	if err = json.Unmarshal([]byte(latestRaw), &latest); err != nil {
		t.Fatal(err)
	}
	if latest.Id != 3 {
		t.Fatalf("latest=%+v", latest)
	}
}

func TestRebuildSkipsEmptyDeviceAndClearsLatestWhenEmpty(t *testing.T) {
	stub := withStubHistoryCache(t)
	ctx := context.Background()
	if items, err := rebuildHistoryReadModelFromDB(ctx, "  "); err != nil || len(items) != 0 {
		t.Fatalf("empty device items=%v err=%v", items, err)
	}
	if len(stub.data) != 0 {
		t.Fatalf("empty device wrote cache: %v", stub.data)
	}

	deviceNo := "DEVREBUILD2"
	latestKey, err := cachekit.HistoryLatestKey(deviceNo)
	if err != nil {
		t.Fatal(err)
	}
	if err = historyCache.setLatestHistory(ctx, deviceNo, entity.History{Id: 8, DeviceNo: deviceNo}); err != nil {
		t.Fatal(err)
	}
	prevQuery := queryDeviceHistoryFromDB
	queryDeviceHistoryFromDB = func(context.Context, string) ([]entity.History, error) {
		return []entity.History{}, nil
	}
	t.Cleanup(func() { queryDeviceHistoryFromDB = prevQuery })
	if _, err = rebuildHistoryReadModelFromDB(ctx, deviceNo); err != nil {
		t.Fatal(err)
	}
	if _, ok := stub.getRaw(latestKey); ok {
		t.Fatal("latest should be deleted when history is empty")
	}
}

func TestRebuildCacheWriteFailureStillReturnsDBPage(t *testing.T) {
	stub := withStubHistoryCache(t)
	stub.failSet = true
	ctx := context.Background()
	deviceNo := "DEVREBUILD3"
	listKey, err := cachekit.HistoryListKey(deviceNo)
	if err != nil {
		t.Fatal(err)
	}
	staleBody, _ := json.Marshal([]entity.History{{Id: 1, DeviceNo: deviceNo}})
	stub.data[listKey] = string(staleBody)

	prevQuery := queryDeviceHistoryFromDB
	queryDeviceHistoryFromDB = func(context.Context, string) ([]entity.History, error) {
		return []entity.History{{Id: 9, DeviceNo: deviceNo, EventId: 4, StartTime: 40}}, nil
	}
	t.Cleanup(func() { queryDeviceHistoryFromDB = prevQuery })

	got, err := ListDeviceHistoryPageFiltered(ctx, deviceNo, 1, 20, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 1 || len(got.List) != 1 || got.List[0].Id != 9 {
		t.Fatalf("want db page, got=%+v", got)
	}
	if _, ok := stub.getRaw(listKey); ok {
		t.Fatal("stale list key should be deleted after write failure")
	}
}

func TestRebuildMySQLFailureDoesNotReturnStaleCache(t *testing.T) {
	stub := withStubHistoryCache(t)
	ctx := context.Background()
	deviceNo := "DEVREBUILD4"
	if err := historyCache.setHistoryList(ctx, deviceNo, []entity.History{{Id: 1, DeviceNo: deviceNo}}); err != nil {
		t.Fatal(err)
	}
	prevQuery := queryDeviceHistoryFromDB
	queryDeviceHistoryFromDB = func(context.Context, string) ([]entity.History, error) {
		return nil, fmt.Errorf("mysql down")
	}
	t.Cleanup(func() { queryDeviceHistoryFromDB = prevQuery })

	if _, err := ListDeviceHistoryPageV2(ctx, deviceNo, 1, 20, 0, 0, 0, true); err == nil {
		t.Fatal("want mysql error")
	}
	_ = stub
}

func TestUnrebuiltListStillPrefersCache(t *testing.T) {
	withStubHistoryCache(t)
	ctx := context.Background()
	deviceNo := "DEVREBUILD5"
	cached := []entity.History{{Id: 1, DeviceNo: deviceNo, EventId: 1, StartTime: 10}}
	if err := historyCache.setHistoryList(ctx, deviceNo, cached); err != nil {
		t.Fatal(err)
	}
	queried := false
	prevQuery := queryDeviceHistoryFromDB
	queryDeviceHistoryFromDB = func(context.Context, string) ([]entity.History, error) {
		queried = true
		return []entity.History{{Id: 2, DeviceNo: deviceNo}}, nil
	}
	t.Cleanup(func() { queryDeviceHistoryFromDB = prevQuery })

	got, err := ListDeviceHistoryPageV2(ctx, deviceNo, 1, 20, 0, 0, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if queried {
		t.Fatal("cache hit should not query mysql")
	}
	if got.Total != 1 || got.List[0].Id != 1 {
		t.Fatalf("got=%+v", got)
	}
}
