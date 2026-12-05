package lexwareoffice

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRetryDelayMath(t *testing.T) {
	for index, want := range []time.Duration{500, 1000, 2000, 4000, 8000, 16000, 30000, 30000} {
		if got := backoff(500, index); got != want*time.Millisecond {
			t.Errorf("backoff at retry %d = %v, want %v ms", index, got, want)
		}
	}
	now := time.Date(2026, 12, 5, 1, 0, 0, 250_000_000, time.UTC)
	for header, want := range map[string]time.Duration{
		" 4 ": 4 * time.Second, "0004": 4 * time.Second, "Sat, 05 Dec 2026 01:00:03 GMT": 3 * time.Second,
		"2147483": 2_147_483 * time.Second, "2147484": 2_147_483 * time.Second,
		"999999999999999999999999":      2_147_483 * time.Second,
		"Tue, 05 Dec 2034 01:00:03 GMT": 2_147_483 * time.Second,
		"Fri, 04 Dec 2026 01:00:03 GMT": 0, "tomorrow": 0, "-1": 0, "+1": 0, "\n4": 0,
		"Saturday, 05-Dec-26 01:00:03 GMT": 0, "Sat Dec  5 01:00:03 2026": 0,
		"Sat, 05 Dec 2026 01:00:03 UTC": 0, "Fri, 05 Dec 2026 01:00:03 GMT": 0,
		"Sat, 5 Dec 2026 01:00:03 GMT": 0, "Sat, 05 Dec 2026 01:00:03.5 GMT": 0,
	} {
		if got := retryAfter(header, now); got != want {
			t.Errorf("Retry-After %q = %v, want %v", header, got, want)
		}
	}
}

func TestEveryWebhookTypeMapsToItsTypedEvent(t *testing.T) {
	if len(webhookEvents) != 42 {
		t.Errorf("got %d webhook types, want 42", len(webhookEvents))
	}
	for wire, dispatch := range webhookEvents {
		parts := strings.FieldsFunc(string(wire), func(r rune) bool { return r == '-' || r == '.' })
		for i, part := range parts {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
		payload := WebhookPayload{EventType: string(wire)}
		event := reflect.ValueOf(dispatch(WebhookReceived{Payload: payload}))
		if want := strings.Join(parts, ""); event.Type().Name() != want || event.FieldByName("Payload").Interface() != payload {
			t.Errorf("wire type %s dispatched %v, want %s with its payload", wire, event, want)
		}
	}
}
