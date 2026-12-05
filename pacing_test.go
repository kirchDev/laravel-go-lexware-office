package lexwareoffice_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/kirchDev/laravel-go-lexware-office"
)

type counterInitialization struct {
	key   string
	value string
	ttl   time.Duration
}

type counterStore struct {
	*cache.MemoryStore
	mu    sync.Mutex
	added []counterInitialization
}

func (s *counterStore) CompareAndSwap(ctx context.Context, key string, old, value []byte, ttl time.Duration) (bool, error) {
	if old != nil {
		return false, errors.New("counter must be initialized only when absent")
	}
	added, err := s.MemoryStore.CompareAndSwap(ctx, key, old, value, ttl)
	if added {
		s.mu.Lock()
		s.added = append(s.added, counterInitialization{key, string(value), ttl})
		s.mu.Unlock()
	}
	return added, err
}

func pacedApp(t *testing.T, store cache.Store, rate, timeout int) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages:    []laravel.Package{lexwareoffice.New()},
		CacheStores: map[string]cache.Store{"shared": store},
	}, laraveltest.Env(map[string]string{
		"CACHE_STORE":                        "memory",
		"CACHE_PREFIX":                       "lexware-test:",
		"LEXWARE_OFFICE_CACHE_STORE":         "shared",
		"LEXWARE_OFFICE_API_KEY":             "test-key",
		"LEXWARE_OFFICE_REQUESTS_PER_SECOND": strconv.Itoa(rate),
		"LEXWARE_OFFICE_TIMEOUT":             strconv.Itoa(timeout),
		"LEXWARE_OFFICE_RETRY_DELAY_MS":      "0",
	}))
}

func getArticle(ctx context.Context) error {
	_, err := lexwareoffice.From(ctx).Articles.Get(ctx, exampleID)
	return err
}

func counterKey(second int64) string {
	return fmt.Sprintf("lexware-test:lexware-office:rate:%x:%d", sha256.Sum256([]byte("test-key")), second)
}

func TestPacingSharesFixedWindowsAcrossClients(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &counterStore{MemoryStore: cache.NewMemoryStore()}
		apps := []*laraveltest.Client{pacedApp(t, store, 2, 5), pacedApp(t, store, 2, 5)}
		response := reply(t, "articles-get", http.StatusOK)
		sentAt := make(chan time.Time, 5)
		for _, app := range apps {
			httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"articles/"+exampleID,
				httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
					sentAt <- time.Now()
					return response
				}))
		}

		start := time.Now().Unix()
		results := make(chan error, cap(sentAt))
		for i := range cap(sentAt) {
			ctx := apps[i%len(apps)].Context()
			go func() { results <- getArticle(ctx) }()
		}
		synctest.Wait()
		if got := len(sentAt); got != 2 {
			t.Errorf("first window sent %d requests, want 2", got)
		}
		raw, err := store.Get(apps[0].Context(), counterKey(start))
		if got := string(must(t, raw, err)); got != "5" {
			t.Errorf("counter = %q, want the plain integer 5", got)
		}
		for range cap(results) {
			if err := <-results; err != nil {
				t.Fatal(err)
			}
		}

		windows := make(map[int64]int)
		for range cap(sentAt) {
			sent := <-sentAt
			second := sent.Unix()
			windows[second]++
			if second > start && sent.Nanosecond() > int(50*time.Millisecond) {
				t.Errorf("request sent at %v, outside the boundary jitter", sent)
			}
		}
		if len(windows) != 3 || windows[start] != 2 || windows[start+1] != 2 || windows[start+2] != 1 {
			t.Errorf("window counts = %v, want 2, 2, 1", windows)
		}
		if len(store.added) != 3 {
			t.Fatalf("initialized %d counters, want 3", len(store.added))
		}
		for i, entry := range store.added {
			if entry.key != counterKey(start+int64(i)) || entry.value != "0" || entry.ttl != 2*time.Second {
				t.Errorf("unexpected counter initialization %+v", entry)
			}
		}
	})
}

func TestPacingCountsUploadRetriesInEachWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := cache.NewMemoryStore()
		app := pacedApp(t, store, 1, 5)
		start := time.Now().Unix()
		response := reply(t, "files-upload", http.StatusAccepted)
		var seconds []int64
		fake := httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"files",
			httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
				seconds = append(seconds, time.Now().Unix())
				if len(seconds) == 1 {
					return httpclienttest.Status(http.StatusTooManyRequests)
				}
				return response
			}))
		ctx := app.Context()
		result, err := lexwareoffice.From(ctx).Files.Upload(ctx, "sample.pdf", []byte("voucher bytes"))
		must(t, result, err)
		fake.AssertSentCount(2)
		if len(seconds) != 2 || seconds[0] != start || seconds[1] != start+1 {
			t.Fatalf("upload attempts reached HTTP in seconds %v, want %d and %d", seconds, start, start+1)
		}
		for second, want := range map[int64]string{start: "2", start + 1: "1"} {
			raw, err := store.Get(ctx, counterKey(second))
			if got := string(must(t, raw, err)); got != want {
				t.Errorf("counter for second %d = %q, want %q", second, got, want)
			}
		}
	})
}

func TestPacingTimeoutReturnsRateLimitedWithoutHTTP(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := cache.NewMemoryStore()
		app := pacedApp(t, store, 2, 1)
		ctx := app.Context()
		fake := httpclienttest.New(app).PreventStrayRequests()
		start := time.Now()
		// Saturate both windows so even a zero-jitter retry cannot send.
		for second := start.Unix(); second <= start.Unix()+1; second++ {
			if err := store.Put(ctx, counterKey(second), []byte("2"), 2*time.Second); err != nil {
				t.Fatal(err)
			}
		}
		err := getArticle(ctx)
		if rateLimit, ok := errors.AsType[*lexwareoffice.RateLimited](err); !ok || rateLimit.Status != 0 {
			t.Errorf("pacing timeout error = %v, want a local RateLimited error", err)
		}
		if elapsed := time.Since(start); elapsed != time.Second {
			t.Errorf("pacing bound expired after %v, want 1s", elapsed)
		}
		fake.AssertNothingSent()
	})
}

func TestPacingHonorsCallerCancellationWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := cache.NewMemoryStore()
		app := pacedApp(t, store, 2, 5)
		fake := httpclienttest.New(app).PreventStrayRequests()
		ctx, cancel := context.WithCancel(app.Context())
		defer cancel()
		if err := store.Put(ctx, counterKey(time.Now().Unix()), []byte("2"), 2*time.Second); err != nil {
			t.Fatal(err)
		}
		result := make(chan error, 1)
		go func() { result <- getArticle(ctx) }()
		synctest.Wait()
		cancel()
		if err := <-result; !errors.Is(err, context.Canceled) {
			t.Errorf("pacing error = %v, want context.Canceled", err)
		}
		fake.AssertNothingSent()
	})
}

func TestPacingRejectsDiscardStoreWhenExplicitOrDefault(t *testing.T) {
	for _, tc := range []struct{ defaultStore, selectedStore string }{{"memory", "discard"}, {"discard", ""}} {
		app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{lexwareoffice.New()}},
			laraveltest.Env(map[string]string{
				"CACHE_STORE":                tc.defaultStore,
				"LEXWARE_OFFICE_CACHE_STORE": tc.selectedStore,
				"LEXWARE_OFFICE_API_KEY":     "test-key",
			}))
		fake := httpclienttest.New(app).PreventStrayRequests()
		if _, ok := errors.AsType[*lexwareoffice.LexwareOfficeException](getArticle(app.Context())); !ok {
			t.Error("discard store did not produce a pacing configuration error")
		}
		fake.AssertNothingSent()
	}
}

func TestZeroRateBypassesCache(t *testing.T) {
	app := boot(t, func(cfg *lexwareoffice.Config) {
		cfg.CacheStore = "unavailable-store"
		cfg.RequestsPerSecond = 0
	})
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"articles/"+exampleID, reply(t, "articles-get", http.StatusOK))
	if err := getArticle(app.Context()); err != nil {
		t.Fatal(err)
	}
	fake.AssertSentCount(1)
}

type delayedCounterStore struct {
	*cache.MemoryStore
	addDelay          time.Duration
	incrementDelay    time.Duration
	expireOnIncrement bool
	adds              []string
	increments        []string
}

func (s *delayedCounterStore) CompareAndSwap(ctx context.Context, key string, old, value []byte, ttl time.Duration) (bool, error) {
	s.adds = append(s.adds, key)
	added, err := s.MemoryStore.CompareAndSwap(ctx, key, old, value, ttl)
	if len(s.adds) == 1 && s.addDelay > 0 {
		time.Sleep(s.addDelay)
	}
	return added, err
}

func (s *delayedCounterStore) Increment(ctx context.Context, key string, by int64) (int64, bool, error) {
	s.increments = append(s.increments, key)
	if len(s.increments) == 1 {
		if s.incrementDelay > 0 {
			time.Sleep(s.incrementDelay)
		}
		if s.expireOnIncrement {
			if err := s.Forget(ctx, key); err != nil {
				return 0, false, err
			}
		}
	}
	return s.MemoryStore.Increment(ctx, key, by)
}

func TestPacingRetriesWhenAddCrossesWindowBoundary(t *testing.T) {
	for _, delay := range []time.Duration{1100 * time.Millisecond, 2200 * time.Millisecond} {
		t.Run(delay.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				store := &delayedCounterStore{MemoryStore: cache.NewMemoryStore(), addDelay: delay}
				app := pacedApp(t, store, 2, 10)
				fake := httpclienttest.New(app).PreventStrayRequests().
					Respond(testGateway+"articles/"+exampleID, reply(t, "articles-get", http.StatusOK))
				ctx := app.Context()
				start := time.Now()
				if err := getArticle(ctx); err != nil {
					t.Fatal(err)
				}
				first, current := counterKey(start.Unix()), counterKey(start.Add(delay).Unix())
				if !slices.Equal(store.adds, []string{first, current}) || !slices.Equal(store.increments, []string{current}) {
					t.Errorf("adds = %v, increments = %v, want the increment only for %s", store.adds, store.increments, current)
				}
				fake.AssertSentCount(1)

				raw, err := store.Get(ctx, current)
				if got := string(must(t, raw, err)); got != "1" {
					t.Errorf("current window counter = %q, want 1", got)
				}
				time.Sleep(2 * time.Second)
				raw, err = store.Get(ctx, current)
				if got := must(t, raw, err); got != nil {
					t.Errorf("counter lost its TTL and survived for 2s: %q", got)
				}
			})
		})
	}
}

func TestPacingRetriesAfterCounterExpiryOrWindowChange(t *testing.T) {
	for _, elapsed := range []time.Duration{0, 1100 * time.Millisecond, 2200 * time.Millisecond} {
		t.Run(elapsed.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				store := &delayedCounterStore{
					MemoryStore: cache.NewMemoryStore(), incrementDelay: elapsed, expireOnIncrement: elapsed == 0,
				}
				app := pacedApp(t, store, 2, 10)
				fake := httpclienttest.New(app).PreventStrayRequests().
					Respond(testGateway+"articles/"+exampleID, reply(t, "articles-get", http.StatusOK))
				ctx := app.Context()
				start := time.Now()
				if err := getArticle(ctx); err != nil {
					t.Fatal(err)
				}
				first, current := counterKey(start.Unix()), counterKey(start.Add(elapsed).Unix())
				want := []string{first, current}
				if !slices.Equal(store.adds, want) || !slices.Equal(store.increments, want) {
					t.Errorf("adds = %v, increments = %v, want %v", store.adds, store.increments, want)
				}
				fake.AssertSentCount(1)
			})
		})
	}
}

func TestPacingDoesNotIncrementAfterAddExhaustsDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &delayedCounterStore{MemoryStore: cache.NewMemoryStore(), addDelay: 2200 * time.Millisecond}
		app := pacedApp(t, store, 2, 1)
		// Expire the monotonic pacing deadline without changing the wall-clock key.
		app.TravelTo(time.Now())
		fake := httpclienttest.New(app).PreventStrayRequests()
		err := getArticle(app.Context())
		if rateLimit, ok := errors.AsType[*lexwareoffice.RateLimited](err); !ok || rateLimit.Status != 0 {
			t.Errorf("pacing timeout error = %v, want a local RateLimited error", err)
		}
		if len(store.adds) != 1 || len(store.increments) != 0 {
			t.Errorf("started cache operations after expiry: adds = %v, increments = %v", store.adds, store.increments)
		}
		fake.AssertNothingSent()
	})
}
