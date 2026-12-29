package lexwareoffice

import (
	"context"
	"crypto/sha256"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

type transport struct {
	config     Config
	gateway    string
	cacheStore string
}

type request struct {
	method      string
	path        string
	query       url.Values
	accept      string
	body        []byte
	contentType string
}

func (t *transport) send(ctx context.Context, req request) (*httpclient.Response, error) {
	if strings.TrimSpace(t.config.APIKey) == "" {
		return nil, &Unauthorized{exception("Configure LEXWARE_OFFICE_API_KEY.", 0, nil)}
	}
	timeout := time.Duration(t.config.Timeout) * time.Second
	client := httpclient.Token(t.config.APIKey).
		Accept(req.accept).
		Query(req.query).
		Timeout(timeout).
		TotalTimeout(0).
		Retry(1).
		CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse })
	if req.body != nil {
		client = client.Body(req.body, req.contentType)
	}
	paceKey := fmt.Sprintf("lexware-office:rate:%x", sha256.Sum256([]byte(t.config.APIKey)))
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := pace(ctx, t.cacheStore, paceKey, t.config.RequestsPerSecond, timeout); err != nil {
			return nil, err
		}
		response, err := client.Send(ctx, req.method, t.gateway+req.path)
		if err == nil {
			return response, nil
		}
		var status *httpclient.StatusError
		if !errors.As(err, &status) {
			return nil, &Connection{exception("Unable to reach Lexware Office.", 0, err)}
		}
		response = status.Response
		retry := response.Status == http.StatusTooManyRequests ||
			(response.ServerError() && (req.method == http.MethodGet || t.config.RetryWrites))
		if !retry || attempt >= t.config.MaxRetries {
			return nil, httpFailure(response)
		}
		delay := max(backoff(t.config.RetryDelayMS, attempt), retryAfter(response.Header.Get("Retry-After"), date.Now(ctx)))
		if err := wait(ctx, delay); err != nil {
			return nil, err
		}
	}
}

func wait(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}

func backoff(initialMS, attempt int) time.Duration {
	const limit = 30_000
	delay := min(initialMS, limit)
	for i := 0; i < attempt && delay > 0 && delay < limit; i++ {
		delay = min(2*delay, limit)
	}
	return time.Duration(delay) * time.Millisecond
}

func retryAfter(value string, now time.Time) time.Duration {
	value = strings.Trim(value, " \t")
	if value == "" {
		return 0
	}
	const maxSeconds = 2_147_483
	const imfFixdate = "Mon, 02 Jan 2006 15:04:05 GMT"
	if strings.Trim(value, "0123456789") == "" {
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil || seconds > maxSeconds {
			return maxSeconds * time.Second
		}
		return time.Duration(seconds) * time.Second
	}
	when, err := time.Parse(imfFixdate, value)
	if err != nil || when.Format(imfFixdate) != value {
		return 0
	}
	seconds := max(0, min(maxSeconds, when.Unix()-now.Unix()))
	return time.Duration(seconds) * time.Second
}

func jsonList[T any](ctx context.Context, t *transport, path string) ([]T, error) {
	response, err := t.send(ctx, request{method: http.MethodGet, path: path, accept: "application/json"})
	if err != nil {
		return nil, err
	}
	var items []jsontext.Value
	if err := json.Unmarshal(response.Body, &items); err != nil || items == nil {
		return nil, exception("Expected a JSON array in a successful Lexware Office response.", response.Status, err)
	}
	list := make([]T, len(items))
	for i, item := range items {
		if list[i], err = FromJSON[T](item); err != nil {
			return nil, exception("Invalid item in a Lexware Office list.", response.Status, err)
		}
	}
	return list, nil
}

func jsonResponse[T any](ctx context.Context, t *transport, req request, write any) (T, error) {
	var zero T
	req.accept = "application/json"
	if write != nil {
		body, err := writeJSON(write)
		if err != nil {
			return zero, err
		}
		req.body, req.contentType = body, "application/json"
	}
	response, err := t.send(ctx, req)
	if err != nil {
		return zero, err
	}
	result, err := FromJSON[T](response.Body)
	if err != nil {
		return zero, exception("Invalid JSON in a successful Lexware Office response.", response.Status, err)
	}
	return result, nil
}
