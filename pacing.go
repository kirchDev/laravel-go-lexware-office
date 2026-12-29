package lexwareoffice

import (
	"context"
	"errors"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
)

func pace(ctx context.Context, storeName, keyPrefix string, rate int, timeout time.Duration) error {
	if rate == 0 {
		return nil
	}
	deadline := time.Now().Add(timeout)
	pacingCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	store, err := resolveCache(pacingCtx, storeName)
	if err != nil {
		return exception(err.Error(), 0, err)
	}
	switch store.Store().(type) {
	case cache.DiscardStore, *cache.DiscardStore:
		return exception("Pacing requires a stateful cache with shared atomic increment.", 0, nil)
	}

	err = awaitCounter(pacingCtx, store, keyPrefix, int64(rate))
	if callerErr := pacingContextErr(ctx); callerErr != nil {
		return callerErr
	}
	if pacingContextErr(pacingCtx) != nil {
		return &RateLimited{exception("Timed out waiting for the local rate limit.", 0, context.DeadlineExceeded)}
	}
	if err != nil {
		return exception("Unable to increment the Lexware Office pacing counter.", 0, err)
	}
	return nil
}

func awaitCounter(ctx context.Context, store *cache.Cache, keyPrefix string, rate int64) error {
	for {
		second := date.Now(ctx).Unix()
		key := keyPrefix + ":" + strconv.FormatInt(second, 10)
		if err := pacingContextErr(ctx); err != nil {
			return err
		}
		if _, err := store.Add(ctx, key, 0, 2*time.Second); err != nil {
			return err
		}
		if date.Now(ctx).Unix() != second {
			continue
		}
		if err := pacingContextErr(ctx); err != nil {
			return err
		}
		// Cache.Increment only updates an existing integer and preserves its TTL.
		count, present, err := store.Increment(ctx, key, 1)
		if err != nil {
			return err
		}
		if !present || date.Now(ctx).Unix() != second {
			continue
		}
		if count < 1 {
			return errors.New("pacing store returned no positive counter")
		}
		if count <= rate {
			return nil
		}

		jitter := time.Duration(rand.Int64N(50_001)) * time.Microsecond
		next := time.Unix(second+1, 0).Add(jitter)
		if err := wait(ctx, next.Sub(date.Now(ctx))); err != nil {
			return err
		}
	}
}

func pacingContextErr(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	return nil
}

// resolveCache converts the framework's named-cache lookup errors into Go
// errors. The framework panics with a string that starts with "laravel: ".
func resolveCache(ctx context.Context, name string) (store *cache.Cache, err error) {
	defer func() {
		if failure := recover(); failure != nil {
			if message, ok := failure.(string); ok && strings.HasPrefix(message, "laravel: ") {
				err = errors.New(message)
				return
			}
			panic(failure)
		}
	}()
	return cache.Use(name).Resolve(ctx), nil
}
