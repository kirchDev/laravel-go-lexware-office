package lexwareoffice_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/kirchDev/laravel-go-lexware-office"
)

func TestOffDisablesWebhookRegistrationAndWriteReplay(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{lexwareoffice.New()}},
		laraveltest.Env(map[string]string{
			"LEXWARE_OFFICE_API_KEY":             "test-key",
			"LEXWARE_OFFICE_REQUESTS_PER_SECOND": "02",
			"LEXWARE_OFFICE_CACHE_STORE":         " ",
			"LEXWARE_OFFICE_RETRY_WRITES":        "OFf",
			"LEXWARE_OFFICE_WEBHOOK_ENABLED":     "' off '",
		}))
	app.Head(webhookPath).AssertStatus(http.StatusNotFound)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	if cfg := c.Config(); cfg.RetryWrites || cfg.WebhookEnabled || cfg.CacheStore != "" || cfg.RequestsPerSecond != 2 {
		t.Errorf("unexpected config: %+v", cfg)
	}
	fake := httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"articles",
		httpclienttest.NewSequence(httpclienttest.Status(504), reply(t, "articles-create-response", 201)))
	_, err := c.Articles.Create(ctx, load[lexwareoffice.Article](t, "articles-create-request"))
	if _, ok := errors.AsType[*lexwareoffice.Server](err); !ok {
		t.Errorf("write error = %v, want an HTTP 504 Server error", err)
	}
	fake.AssertSentCount(1)
}

func TestRejectsInvalidEnvironmentSettingsAtStartup(t *testing.T) {
	for _, tc := range [][2]string{
		{"RETRY_WRITES", "sometimes"}, {"WEBHOOK_ENABLED", "(true)"}, {"WEBHOOK_ENABLED", "2"},
		{"MAX_RETRIES", "2147483648"}, {"MAX_RETRIES", "-1"}, {"MAX_RETRIES", "+1"},
		{"REQUESTS_PER_SECOND", "fast"}, {"RETRY_DELAY_MS", "1.5"}, {"TIMEOUT", "0"},
		{"TIMEOUT", strings.Repeat("9", 25)}, {"BASE_URL", "https://example.test/x?q=v"},
	} {
		key := "LEXWARE_OFFICE_" + tc[0]
		t.Run(tc[0]+"/"+tc[1], func(t *testing.T) {
			app, err := laravel.New(laravel.Options{
				Env:      config.NewEnv(map[string]string{key: tc[1]}),
				Packages: []laravel.Package{lexwareoffice.New()},
			})
			if err == nil {
				must(t, struct{}{}, app.Close())
				t.Fatalf("booted with invalid %s=%q", key, tc[1])
			}
			if !strings.Contains(err.Error(), key) && tc[0] != "BASE_URL" {
				t.Errorf("error does not identify %s: %v", key, err)
			}
		})
	}
}

func TestPortableIntegerLimitAndFrameworkUnsetSentinels(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{lexwareoffice.New()}},
		laraveltest.Env(map[string]string{
			"LEXWARE_OFFICE_WEBHOOK_ENABLED":     "null",
			"LEXWARE_OFFICE_RETRY_WRITES":        "(null)",
			"LEXWARE_OFFICE_REQUESTS_PER_SECOND": "EMPTY",
			"LEXWARE_OFFICE_MAX_RETRIES":         "(empty)",
			"LEXWARE_OFFICE_TIMEOUT":             "2147483647",
			"LEXWARE_OFFICE_RETRY_DELAY_MS":      "2147483647",
		}))
	cfg := lexwareoffice.From(app.Context()).Config()
	if cfg.WebhookEnabled || cfg.RetryWrites || cfg.RequestsPerSecond != 2 || cfg.MaxRetries != 3 ||
		cfg.Timeout != 2_147_483_647 || cfg.RetryDelayMS != 2_147_483_647 {
		t.Errorf("config = %+v, want framework defaults and portable integer maxima", cfg)
	}
}

func TestGatewayStripsAtMostOneFinalVersion(t *testing.T) {
	const prefix = "https://example.org/lexware"
	for _, tc := range []struct{ input, base string }{
		{prefix, prefix},
		{prefix + "/", prefix},
		{prefix + "/v1", prefix},
		{prefix + "/v1///", prefix},
		{prefix + "/v1/v1/", prefix + "/v1"},
		{"https://v1/", "https://v1"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			app := boot(t, func(c *lexwareoffice.Config) { c.BaseURL = tc.input })
			ctx := app.Context()
			c := lexwareoffice.From(ctx)
			fake := httpclienttest.New(app).PreventStrayRequests().
				Respond(tc.base+"/v1/articles/"+exampleID, reply(t, "articles-get", http.StatusOK))
			article, err := c.Articles.Get(ctx, exampleID)
			must(t, article, err)
			fake.AssertSentCount(1)
			if got := c.Config().BaseURL; got != tc.input {
				t.Errorf("configured base URL = %q, want %q", got, tc.input)
			}
		})
	}
}

func TestGatewayConfigCanBeReused(t *testing.T) {
	const configured = "https://example.org/prefix/v1/v1/"
	const endpoint = configured + "articles/" + exampleID
	first := boot(t, func(cfg *lexwareoffice.Config) { cfg.BaseURL = configured })
	configuredClient := lexwareoffice.From(first.Context())
	settings := configuredClient.Config()
	second := boot(t, func(cfg *lexwareoffice.Config) { *cfg = settings })

	for _, app := range []*laraveltest.Client{first, second} {
		fake := httpclienttest.New(app).PreventStrayRequests().
			Respond(endpoint, reply(t, "articles-get", http.StatusOK))
		if err := getArticle(app.Context()); err != nil {
			t.Errorf("client could not request the configured gateway: %v", err)
		}
		fake.AssertSentCount(1)
	}
	if settings.BaseURL != configured {
		t.Errorf("Config().BaseURL = %q, want %q", settings.BaseURL, configured)
	}
}

func TestRejectsUnsupportedLineItemFieldsBeforeSending(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests()
	options := []struct {
		name  string
		apply func(*lexwareoffice.LineItem)
	}{
		{"subItems", func(item *lexwareoffice.LineItem) { item.SubItems = []lexwareoffice.LineItem{} }},
		{"optional", func(item *lexwareoffice.LineItem) { item.Optional = new(false) }},
		{"alternative", func(item *lexwareoffice.LineItem) { item.Alternative = new(false) }},
	}
	for _, option := range options {
		invoice := load[lexwareoffice.Invoice](t, "invoices-create-request")
		option.apply(&invoice.LineItems[0])
		if _, err := c.Invoices.Create(ctx, invoice); err == nil {
			t.Errorf("invoice accepted %s", option.name)
		}
		creditNote := load[lexwareoffice.CreditNote](t, "credit-notes-create-request")
		option.apply(&creditNote.LineItems[0])
		if _, err := c.CreditNotes.Create(ctx, creditNote); err == nil {
			t.Errorf("credit note accepted %s", option.name)
		}
	}
	creditNote := load[lexwareoffice.CreditNote](t, "credit-notes-create-request")
	creditNote.LineItems[0].DiscountPercentage = new(lexwareoffice.Decimal("0"))
	if _, err := c.CreditNotes.Create(ctx, creditNote); err == nil {
		t.Error("credit note accepted a line-item discount")
	}
	fake.AssertNothingSent()
}

func TestCreditNoteRetainsZeroVoucherLevelDiscount(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"credit-notes", reply(t, "credit-notes-create-response", http.StatusCreated))
	creditNote := load[lexwareoffice.CreditNote](t, "credit-notes-create-request")
	creditNote.TotalPrice.TotalDiscountPercentage = new(lexwareoffice.Decimal("0"))
	action, err := lexwareoffice.From(ctx).CreditNotes.Create(ctx, creditNote)
	must(t, action, err)
	req := sent(t, fake, 0, http.MethodPost, "credit-notes", "application/json")
	if !bytes.Contains(req.Body, []byte(`"totalDiscountPercentage":0`)) {
		t.Errorf("credit note lost voucher-level discount: %s", req.Body)
	}
}

func TestPrecedingVoucherIDRejectsInvalidAndOmitsEmpty(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"invoices", reply(t, "invoices-create-response", http.StatusCreated)).
		Respond(testGateway+"credit-notes", reply(t, "credit-notes-create-response", http.StatusCreated))
	invoice := load[lexwareoffice.Invoice](t, "invoices-create-request")
	creditNote := load[lexwareoffice.CreditNote](t, "credit-notes-create-request")
	for _, bad := range []string{"invalid", " ", strings.ReplaceAll(exampleID, "-", "")} {
		options := lexwareoffice.VoucherOptions{PrecedingSalesVoucherID: bad}
		if _, err := c.Invoices.Create(ctx, invoice, options); err == nil {
			t.Errorf("invoice accepted preceding voucher ID %q", bad)
		}
		if _, err := c.CreditNotes.Create(ctx, creditNote, options); err == nil {
			t.Errorf("credit note accepted preceding voucher ID %q", bad)
		}
	}
	fake.AssertNothingSent()
	options := lexwareoffice.VoucherOptions{PrecedingSalesVoucherID: ""}
	invoiceResult, err := c.Invoices.Create(ctx, invoice, options)
	must(t, invoiceResult, err)
	creditNoteResult, err := c.CreditNotes.Create(ctx, creditNote, options)
	must(t, creditNoteResult, err)
	fake.AssertSentCount(2)
	for _, req := range fake.Sent() {
		if strings.Contains(req.URL, "?") {
			t.Errorf("empty preceding voucher ID appeared in %s", req.URL)
		}
	}
}

func TestPaginationStopsOnEmptyPages(t *testing.T) {
	for _, last := range []bool{false, true} {
		t.Run(fmt.Sprint(last), func(t *testing.T) {
			app := boot(t)
			ctx := app.Context()
			fake := httpclienttest.New(app).PreventStrayRequests().
				Respond(testGateway+"contacts?*page=0*", httpclienttest.Text(fmt.Sprintf(`{"number":0,"last":%t,"content":[]}`, last)).WithStatus(203)).
				Respond(testGateway+"contacts?*page=1*", httpclienttest.Text(`{"number":1,"last":true,"content":[]}`))
			seq, err := lexwareoffice.From(ctx).Contacts.List(ctx)
			var results int
			for _, err := range must(t, seq, err) {
				results++
				if base, ok := errors.AsType[*lexwareoffice.LexwareOfficeException](err); !ok || base.Status != 203 {
					t.Errorf("empty nonterminal page error = %v", err)
				}
			}
			if last && results != 0 || !last && results != 1 {
				t.Errorf("last=%t yielded %d items", last, results)
			}
			fake.AssertSentCount(1)
		})
	}
}

func TestMalformedSuccessPreservesResponseStatus(t *testing.T) {
	cases := []struct {
		path, body string
		status     int
		operation  string
	}{
		{"contacts/" + exampleID, "{}", 200, "contact"},
		{"articles?*", "{}", 203, "page"},
		{"articles?*", `{"number":0,"last":true,"content":[{}]}`, 200, "page"},
		{"event-subscriptions", "{}", 202, "subscriptions"},
		{"event-subscriptions", `{"content":[false]}`, 200, "subscriptions"},
		{"files", "{}", 202, "upload"},
	}
	for _, tc := range cases {
		app := boot(t)
		ctx := app.Context()
		c := lexwareoffice.From(ctx)
		fake := httpclienttest.New(app).PreventStrayRequests().
			Respond(testGateway+tc.path, httpclienttest.Status(tc.status).WithBody([]byte(tc.body)))
		var err error
		switch tc.operation {
		case "contact":
			_, err = c.Contacts.Get(ctx, exampleID)
		case "page":
			seq, listErr := c.Articles.List(ctx)
			for _, itemErr := range must(t, seq, listErr) {
				err = itemErr
			}
		case "subscriptions":
			_, err = c.EventSubscriptions.List(ctx)
		case "upload":
			_, err = c.Files.Upload(ctx, "sample.pdf", []byte("pdf"))
		}
		if base, ok := errors.AsType[*lexwareoffice.LexwareOfficeException](err); !ok || base.Status != tc.status {
			t.Errorf("%s %s did not retain status %d: %v", tc.operation, tc.body, tc.status, err)
		}
		fake.AssertSentCount(1)
	}
}

func TestErrorResponseRetainsObjectListAndNumericIdentity(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	const body = `{"traceId":"trace","IssueList":[[],1,"text",null,{"additionalData":{},"args":[],"amount":9007199254740993.125,"signedZero":-0}]}`
	httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"articles/"+exampleID, httpclienttest.Text(body).WithStatus(406))
	_, err := lexwareoffice.From(ctx).Articles.Get(ctx, exampleID)
	failure, ok := errors.AsType[*lexwareoffice.Validation](err)
	if !ok {
		t.Fatalf("error = %v", err)
	}
	raw, _ := failure.Response["IssueList"].([]any)
	issues := failure.Issues()
	if len(raw) != 5 || len(issues) != 1 || failure.Response["traceId"] != "trace" {
		t.Fatalf("unexpected validation response: %+v", failure.Response)
	}
	issue := issues[0]
	additionalData, isObject := issue["additionalData"].(map[string]any)
	args, isList := issue["args"].([]any)
	if !isObject || len(additionalData) != 0 || !isList || len(args) != 0 ||
		issue["amount"] != json.Number("9007199254740993.125") || issue["signedZero"] != json.Number("-0") {
		t.Errorf("validation issue lost JSON types or number spelling: %#v", issue)
	}
}

func TestDTOsKeepNumberTokensAndStringsDistinct(t *testing.T) {
	if _, err := lexwareoffice.FromJSON[lexwareoffice.Person]([]byte(`{"lastName":3.15}`)); err == nil {
		t.Error("number was accepted for a string")
	}
	person, err := lexwareoffice.FromJSON[lexwareoffice.Person]([]byte(`{"lastName":"3.15"}`))
	if must(t, person, err).LastName != "3.15" {
		t.Error("numeric-looking text did not remain text")
	}
	input := fixture(t, "articles-create-request.json")
	quoted := bytes.Replace(input, []byte("61.90"), []byte(`"61.90"`), 1)
	if _, err := lexwareoffice.FromJSON[lexwareoffice.Article](quoted); err == nil {
		t.Error("quoted number was accepted for a decimal")
	}
	signed := bytes.Replace(input, []byte("61.90"), []byte("-0"), 1)
	article, err := lexwareoffice.FromJSON[lexwareoffice.Article](signed)
	data := must(t, article, err)
	app := boot(t)
	ctx := app.Context()
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"articles", reply(t, "articles-create-response", http.StatusCreated))
	result, err := lexwareoffice.From(ctx).Articles.Create(ctx, data)
	must(t, result, err)
	req := sent(t, fake, 0, http.MethodPost, "articles", "application/json")
	if !bytes.Contains(req.Body, []byte(`"netPrice":-0`)) {
		t.Errorf("encoded decimal lost signed zero: %s", req.Body)
	}
}

func TestSalesDownloadGuideMarksTwoStepFlowDeprecated(t *testing.T) {
	file, err := os.ReadFile("docs/1.guides/2.download-documents.md")
	guide := must(t, file, err)
	for _, phrase := range []string{"Deprecated sales voucher rendering", "/{group}/{id}/file", "/{group}/{id}/document", "File downloads for bookkeeping vouchers remain supported"} {
		if !bytes.Contains(guide, []byte(phrase)) {
			t.Errorf("sales download guide is missing %q", phrase)
		}
	}
}
