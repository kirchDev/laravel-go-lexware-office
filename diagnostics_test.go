package lexwareoffice_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/kirchDev/laravel-go-lexware-office"
)

func TestClientAndConfigDiagnosticsRedactAPIKey(t *testing.T) {
	const sentinel = "dummy-credential-for-redaction-test"
	app := boot(t, func(cfg *lexwareoffice.Config) { cfg.APIKey = sentinel })
	client := lexwareoffice.From(app.Context())
	cfg := client.Config()
	if cfg.APIKey != sentinel {
		t.Fatal("configured credential was discarded")
	}

	for _, value := range []any{client, *client, cfg, &cfg} {
		for _, verb := range []string{"%v", "%+v", "%#v"} {
			if strings.Contains(fmt.Sprintf(verb, value), sentinel) {
				t.Errorf("%T exposes its API key with %s", value, verb)
			}
		}
		data, err := json.Marshal(value)
		if got := must(t, data, err); bytes.Contains(got, []byte(sentinel)) || bytes.Contains(got, []byte(`"APIKey"`)) {
			t.Errorf("%T exposes its API key in JSON", value)
		}
		for _, newHandler := range []func(*bytes.Buffer) slog.Handler{
			func(out *bytes.Buffer) slog.Handler { return slog.NewTextHandler(out, nil) },
			func(out *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(out, nil) },
		} {
			var out bytes.Buffer
			slog.New(newHandler(&out)).Info("diagnostic", "value", value)
			if strings.Contains(out.String(), sentinel) {
				t.Errorf("%T exposes its API key in structured logs", value)
			}
		}
	}
}
