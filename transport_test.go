package lexwareoffice_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/kirchDev/laravel-go-lexware-office"
)

func TestHTTPFailureMapping(t *testing.T) {
	cases := []struct {
		status int
		kind   error
	}{
		{302, &lexwareoffice.LexwareOfficeException{}},
		{400, &lexwareoffice.Validation{}},
		{401, &lexwareoffice.Unauthorized{}},
		{403, &lexwareoffice.Unauthorized{}},
		{404, &lexwareoffice.NotFound{}},
		{406, &lexwareoffice.Validation{}},
		{409, &lexwareoffice.Conflict{}},
		{418, &lexwareoffice.LexwareOfficeException{}},
		{422, &lexwareoffice.Validation{}},
		{429, &lexwareoffice.RateLimited{}},
		{504, &lexwareoffice.Server{}},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.status), func(t *testing.T) {
			app := boot(t, func(c *lexwareoffice.Config) { c.MaxRetries = 0 })
			ctx := app.Context()
			res := httpclienttest.Status(tc.status).WithBody([]byte("not JSON"))
			if tc.status == 302 {
				res = res.WithHeader("Location", "https://elsewhere.example/")
			}
			fake := httpclienttest.New(app).PreventStrayRequests().
				Respond(testGateway+"articles/"+exampleID, res).
				Respond("elsewhere.example/*", httpclienttest.Status(202))
			_, err := lexwareoffice.From(ctx).Articles.Get(ctx, exampleID)
			base, ok := errors.AsType[*lexwareoffice.LexwareOfficeException](err)
			if !ok || reflect.TypeOf(err) != reflect.TypeOf(tc.kind) || base.Status != tc.status || len(base.Response) != 0 {
				t.Errorf("error = %T %v, base = %+v", err, err, base)
			}
			fake.AssertSentCount(1)
		})
	}
}

func TestValidationIssuesPreserveServerObjects(t *testing.T) {
	for _, name := range []string{"regular", "legacy"} {
		t.Run(name, func(t *testing.T) {
			app := boot(t)
			ctx := app.Context()
			fixtureName := "error-codes-" + name + "-error-response"
			fake := httpclienttest.New(app).PreventStrayRequests().
				Respond(testGateway+"articles/"+exampleID, reply(t, fixtureName, http.StatusNotAcceptable))
			_, err := lexwareoffice.From(ctx).Articles.Get(ctx, exampleID)
			got, ok := errors.AsType[*lexwareoffice.Validation](err)
			if !ok {
				t.Fatalf("error = %T %v", err, err)
			}
			want := object(t, fixture(t, fixtureName+".json"))
			issueKey := "IssueList"
			if name == "regular" {
				issueKey = "details"
				if got.Error() != want["message"] || got.Response["traceId"] != "90d78d0777be" {
					t.Errorf("lost details from error: %+v", got)
				}
			}
			if !reflect.DeepEqual(got.Response, want) ||
				!reflect.DeepEqual(got.Issues(), []map[string]any{want[issueKey].([]any)[0].(map[string]any)}) {
				t.Errorf("error body = %#v and issues = %#v, want %#v", got.Response, got.Issues(), want)
			}
			fake.AssertSentCount(1)
		})
	}
}

func TestMissingAPIKeyAndConfiguredGateway(t *testing.T) {
	t.Run("missing key", func(t *testing.T) {
		app := boot(t, func(c *lexwareoffice.Config) { c.APIKey = " " })
		fake := httpclienttest.New(app).PreventStrayRequests()
		ctx := app.Context()
		_, err := lexwareoffice.From(ctx).Articles.Get(ctx, exampleID)
		if unauthorized, ok := errors.AsType[*lexwareoffice.Unauthorized](err); !ok || unauthorized.Status != 0 {
			t.Errorf("missing key error = %v", err)
		}
		fake.AssertNothingSent()
	})
	t.Run("gateway override", func(t *testing.T) {
		app := boot(t, func(c *lexwareoffice.Config) { c.BaseURL = "https://example.org/lexware/v1/" })
		const gateway = "https://example.org/lexware/v1/articles/"
		fake := httpclienttest.New(app).PreventStrayRequests().
			Respond(gateway+exampleID, reply(t, "articles-get", http.StatusOK))
		ctx := app.Context()
		article, err := lexwareoffice.From(ctx).Articles.Get(ctx, exampleID)
		must(t, article, err)
		fake.AssertSentCount(1)
	})
}

func TestEnvironmentSettingsAndOverrides(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{lexwareoffice.New(func(c *lexwareoffice.Config) { c.Timeout = 12 })},
	}, laraveltest.Env(map[string]string{
		"LEXWARE_OFFICE_API_KEY":                 "env-key",
		"LEXWARE_OFFICE_BASE_URL":                "https://example.org",
		"LEXWARE_OFFICE_TIMEOUT":                 "11",
		"LEXWARE_OFFICE_CACHE_STORE":             "memory",
		"LEXWARE_OFFICE_REQUESTS_PER_SECOND":     "8",
		"LEXWARE_OFFICE_MAX_RETRIES":             "9",
		"LEXWARE_OFFICE_RETRY_DELAY_MS":          "10",
		"LEXWARE_OFFICE_RETRY_WRITES":            "true",
		"LEXWARE_OFFICE_WEBHOOK_ENABLED":         "false",
		"LEXWARE_OFFICE_WEBHOOK_PATH":            "callbacks",
		"LEXWARE_OFFICE_WEBHOOK_PUBLIC_KEY_PATH": "key.pem",
		"LEXWARE_OFFICE_WEBHOOK_ORGANIZATION_ID": "tenant",
	}))
	want := lexwareoffice.Config{
		APIKey: "env-key", BaseURL: "https://example.org", Timeout: 12, CacheStore: "memory",
		RequestsPerSecond: 8, MaxRetries: 9, RetryDelayMS: 10, RetryWrites: true, WebhookPath: "callbacks",
		WebhookPublicKeyPath: "key.pem", WebhookOrganizationID: "tenant",
	}
	if got := lexwareoffice.From(app.Context()).Config(); got != want {
		t.Errorf("config = %+v, want %+v", got, want)
	}
}

func TestRetryBudgetAndConnectionFailures(t *testing.T) {
	for _, tc := range []struct {
		name      string
		answer    httpclienttest.Answer
		wantType  error
		wantSends int
	}{
		{"GET server", httpclienttest.Status(504), &lexwareoffice.Server{}, 3},
		{"GET rate limit", httpclienttest.Status(429), &lexwareoffice.RateLimited{}, 3},
		{"connection", httpclienttest.FailedConnection(), &lexwareoffice.Connection{}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := boot(t, func(c *lexwareoffice.Config) { c.MaxRetries = 2 })
			fake := httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"articles/"+exampleID, tc.answer)
			ctx := app.Context()
			_, err := lexwareoffice.From(ctx).Articles.Get(ctx, exampleID)
			if reflect.TypeOf(err) != reflect.TypeOf(tc.wantType) {
				t.Errorf("error = %T %v", err, err)
			}
			if tc.name == "connection" {
				if _, ok := errors.AsType[*httpclient.ConnectionError](err); !ok {
					t.Errorf("connection error lost cause: %v", err)
				}
			}
			fake.AssertSentCount(tc.wantSends)
		})
	}
}

func TestWriteRetriesRespectPolicyAndReplayJSON(t *testing.T) {
	for _, tc := range []struct {
		status int
		optIn  bool
		replay bool
	}{{504, false, false}, {504, true, true}, {429, false, true}} {
		t.Run(fmt.Sprintf("%d with retry_writes=%t", tc.status, tc.optIn), func(t *testing.T) {
			app := boot(t, func(c *lexwareoffice.Config) { c.RetryWrites = tc.optIn })
			fake := httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"invoices?*",
				httpclienttest.NewSequence(httpclienttest.Status(tc.status), reply(t, "invoices-create-response", http.StatusCreated)))
			ctx := app.Context()
			data := load[lexwareoffice.Invoice](t, "invoices-create-request")
			opts := lexwareoffice.VoucherOptions{Finalize: true, PrecedingSalesVoucherID: exampleID}
			result, err := lexwareoffice.From(ctx).Invoices.Create(ctx, data, opts)
			if !tc.replay {
				if _, ok := errors.AsType[*lexwareoffice.Server](err); !ok {
					t.Errorf("write error = %v", err)
				}
				fake.AssertSentCount(1)
				return
			}
			if got, want := must(t, result, err), load[lexwareoffice.ActionResult](t, "invoices-create-response"); got != want {
				t.Errorf("result = %+v, want %+v", got, want)
			}
			fake.AssertSentCount(2)
			first, second := fake.Sent()[0], fake.Sent()[1]
			if first.URL != second.URL || !bytes.Equal(first.Body, second.Body) {
				t.Error("retry changed query or JSON body")
			}
		})
	}
}

func TestRetryWaitHonorsContextAndRetryAfter(t *testing.T) {
	for _, after := range []string{"2", time.Now().Add(2 * time.Minute).UTC().Format(http.TimeFormat)} {
		app := boot(t)
		started := make(chan struct{})
		fake := httpclienttest.New(app).PreventStrayRequests().
			Respond(testGateway+"articles/"+exampleID, httpclienttest.NewSequence(
				httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
					close(started)
					return httpclienttest.Status(429).WithHeader("Retry-After", after)
				}), reply(t, "articles-get", http.StatusOK)))
		ctx, cancel := context.WithCancel(app.Context())
		c := lexwareoffice.From(ctx)
		result := make(chan error, 1)
		go func() {
			_, err := c.Articles.Get(ctx, exampleID)
			result <- err
		}()
		<-started
		select {
		case err := <-result:
			cancel()
			t.Fatalf("returned during Retry-After: %v", err)
		case <-time.After(25 * time.Millisecond):
		}
		cancel()
		select {
		case err := <-result:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("retry wait error = %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("cancellation did not interrupt Retry-After")
		}
		fake.AssertSentCount(1)
	}
}

func TestExactDecimalRoundTrip(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	base := testGateway + "articles"
	body := []byte(`{"title":"61.90","type":"PRODUCT","unitName":"piece","price":{"leadingPrice":"NET","taxRate":19,"netPrice":123456789012345678901234567890.00900,"grossPrice":4.25E+12},"unknown":[1,2]}`)
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(base+"/"+exampleID, httpclienttest.Status(200).WithBody(body)).
		Respond(base, reply(t, "articles-create-response", http.StatusCreated))
	result, err := c.Articles.Get(ctx, exampleID)
	article := must(t, result, err)
	if string(*article.Price.NetPrice) != "123456789012345678901234567890.00900" ||
		string(*article.Price.GrossPrice) != "4.25E+12" || string(article.Price.TaxRate) != "19" {
		t.Errorf("decoded decimal fields = %+v", article.Price)
	}
	action, err := c.Articles.Create(ctx, article)
	must(t, action, err)
	want := object(t, body)
	delete(want, "unknown")
	assertJSON(t, sent(t, fake, 1, http.MethodPost, "articles", "application/json"), want)
	for _, bad := range []string{"", "1.", "01", "1e", "NaN", " 42"} {
		if _, err := lexwareoffice.ParseDecimal(bad); err == nil {
			t.Errorf("accepted invalid decimal %q", bad)
		}
	}
}

func TestPacingReturnsAnErrorForUnknownCacheStore(t *testing.T) {
	const sentinel = "dummy-pacing-credential"
	app := boot(t, func(cfg *lexwareoffice.Config) {
		cfg.APIKey = sentinel
		cfg.CacheStore = "lexware-unknown-cache"
		cfg.RequestsPerSecond = 2
	})
	fake := httpclienttest.New(app).PreventStrayRequests()
	ctx := app.Context()
	_, err := lexwareoffice.From(ctx).Articles.Get(ctx, exampleID)
	if _, ok := errors.AsType[*lexwareoffice.LexwareOfficeException](err); !ok {
		t.Errorf("unknown cache store error = %v", err)
	}
	for cause := err; cause != nil; cause = errors.Unwrap(cause) {
		if strings.Contains(fmt.Sprintf("%+v %#v", cause, cause), sentinel) {
			t.Error("pacing error exposed its API key")
		}
	}
	fake.AssertNothingSent()
}
