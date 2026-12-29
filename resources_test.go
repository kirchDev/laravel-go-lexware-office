package lexwareoffice_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/kirchDev/laravel-go-lexware-office"
)

const exampleID = "9bb7c7c5-c7f9-41c1-abf9-82023f08bc43"
const testGateway = "https://api.lexware.io/v1/"

func boot(t *testing.T, change ...func(*lexwareoffice.Config)) *laraveltest.Client {
	t.Helper()
	return testApplication(t, laravel.Options{Packages: []laravel.Package{lexwareoffice.New(change...)}})
}

func testApplication(t *testing.T, options laravel.Options) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, options, laraveltest.Env(map[string]string{
		"CACHE_STORE":                        "memory",
		"LEXWARE_OFFICE_API_KEY":             "test-key",
		"LEXWARE_OFFICE_REQUESTS_PER_SECOND": "0",
		"LEXWARE_OFFICE_RETRY_DELAY_MS":      "0",
	}))
}

func fixture(t *testing.T, file string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/fixtures/" + file)
	return must(t, data, err)
}

func must[T any](t *testing.T, value T, err error) T {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func load[T any](t *testing.T, name string) T {
	t.Helper()
	value, err := lexwareoffice.FromJSON[T](fixture(t, name+".json"))
	return must(t, value, err)
}

func reply(t *testing.T, name string, status int) httpclienttest.Response {
	t.Helper()
	return httpclienttest.Status(status).WithBody(fixture(t, name+".json"))
}

func sent(t *testing.T, fake *httpclienttest.Fake, index int, method, path, accept string) *httpclienttest.Request {
	t.Helper()
	requests := fake.Sent()
	if len(requests) <= index {
		t.Fatalf("want request %d, got %d requests", index, len(requests))
	}
	req := requests[index]
	u, err := url.Parse(req.URL)
	if err != nil || u.Scheme+"://"+u.Host+u.Path != testGateway+path || req.Method != method {
		t.Fatalf("request %d = %s %s, want %s %s", index, req.Method, req.URL, method, testGateway+path)
	}
	if req.Header.Get("Authorization") != "Bearer test-key" || req.Header.Get("Accept") != accept {
		t.Errorf("request headers = %v", req.Header)
	}
	return req
}

func object(t *testing.T, data []byte) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var fields map[string]any
	if err := decoder.Decode(&fields); err != nil {
		t.Fatal(err)
	}
	return fields
}

func assertJSON(t *testing.T, req *httpclienttest.Request, want map[string]any) {
	t.Helper()
	got := object(t, req.Body)
	if !reflect.DeepEqual(got, want) || req.Header.Get("Content-Type") != "application/json" {
		t.Errorf("body = %s\nwant fields %#v and application/json", req.Body, want)
	}
}

func TestGetResources(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	if c != lexwareoffice.From(ctx) {
		t.Fatal("package did not register a shared client")
	}
	fake := httpclienttest.New(app).PreventStrayRequests()
	groups := []string{"contacts", "articles", "invoices", "quotations", "credit-notes", "event-subscriptions"}
	for _, group := range groups {
		fake.Respond(testGateway+group+"/"+exampleID, reply(t, group+"-get", http.StatusOK))
	}
	getResource(t, ctx, "contacts", c.Contacts.Get)
	getResource(t, ctx, "articles", c.Articles.Get)
	getResource(t, ctx, "invoices", c.Invoices.Get)
	getResource(t, ctx, "quotations", c.Quotations.Get)
	getResource(t, ctx, "credit-notes", c.CreditNotes.Get)
	getResource(t, ctx, "event-subscriptions", c.EventSubscriptions.Get)
	fake.AssertSentCount(len(groups))
	for i, group := range groups {
		sent(t, fake, i, http.MethodGet, group+"/"+exampleID, "application/json")
	}
}

func getResource[T any](t *testing.T, ctx context.Context, group string, get func(context.Context, string) (T, error)) {
	t.Helper()
	value, err := get(ctx, exampleID)
	if got, want := must(t, value, err), load[T](t, group+"-get"); !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %#v, want %#v", group, got, want)
	}
}

func TestCreateResourcesFromFixtures(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests()
	cases := []struct {
		group  string
		create func() (lexwareoffice.ActionResult, error)
	}{
		{"contacts", func() (lexwareoffice.ActionResult, error) {
			return c.Contacts.Create(ctx, load[lexwareoffice.Contact](t, "contacts-create-request"))
		}},
		{"articles", func() (lexwareoffice.ActionResult, error) {
			return c.Articles.Create(ctx, load[lexwareoffice.Article](t, "articles-create-request"))
		}},
		{"invoices", func() (lexwareoffice.ActionResult, error) {
			return c.Invoices.Create(ctx, load[lexwareoffice.Invoice](t, "invoices-create-request"))
		}},
		{"quotations", func() (lexwareoffice.ActionResult, error) {
			return c.Quotations.Create(ctx, load[lexwareoffice.Quotation](t, "quotations-create-request"))
		}},
		{"credit-notes", func() (lexwareoffice.ActionResult, error) {
			return c.CreditNotes.Create(ctx, load[lexwareoffice.CreditNote](t, "credit-notes-create-request"))
		}},
		{"event-subscriptions", func() (lexwareoffice.ActionResult, error) {
			return c.EventSubscriptions.Create(ctx, load[lexwareoffice.SubscriptionInput](t, "event-subscriptions-create-request"))
		}},
	}
	for i, tc := range cases {
		fake.Respond(testGateway+tc.group, reply(t, tc.group+"-create-response", http.StatusCreated))
		result, err := tc.create()
		if got, want := must(t, result, err), load[lexwareoffice.ActionResult](t, tc.group+"-create-response"); got != want {
			t.Errorf("%s create = %+v, want %+v", tc.group, got, want)
		}
		want := object(t, fixture(t, tc.group+"-create-request.json"))
		delete(want, "archived")
		delete(want, "organizationId")
		if tc.group == "quotations" {
			delete(want, "version")
			delete(want, "taxAmounts")
			total := want["totalPrice"].(map[string]any)
			for _, name := range []string{"totalNetAmount", "totalGrossAmount", "totalTaxAmount"} {
				delete(total, name)
			}
			for _, value := range want["lineItems"].([]any) {
				item := value.(map[string]any)
				delete(item, "lineItemAmount")
				children, _ := item["subItems"].([]any)
				for _, child := range children {
					delete(child.(map[string]any), "lineItemAmount")
				}
			}
		}
		req := sent(t, fake, i, http.MethodPost, tc.group, "application/json")
		if strings.Contains(req.URL, "?") {
			t.Errorf("draft creation included query: %s", req.URL)
		}
		assertJSON(t, req, want)
	}
	fake.AssertSentCount(len(cases))
}

func TestContactAndArticleUpdates(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"contacts/"+exampleID, reply(t, "contacts-create-response", http.StatusOK)).
		Respond(testGateway+"articles/"+exampleID, reply(t, "articles-update-response", http.StatusOK))

	contact := load[lexwareoffice.Contact](t, "contacts-company")
	contact.EmailAddresses.Office = []string{}
	contact.Company.AllowTaxFreeInvoices = new(false)
	contact.Note = new("")
	result, err := c.Contacts.Update(ctx, exampleID, contact)
	if want := load[lexwareoffice.ActionResult](t, "contacts-create-response"); must(t, result, err) != want {
		t.Errorf("contact update = %+v, want %+v", result, want)
	}
	want := object(t, fixture(t, "contacts-company.json"))
	for _, name := range []string{"id", "organizationId", "archived"} {
		delete(want, name)
	}
	want["roles"] = map[string]any{"customer": map[string]any{}, "vendor": map[string]any{}}
	want["emailAddresses"].(map[string]any)["office"] = []any{}
	want["company"].(map[string]any)["allowTaxFreeInvoices"] = false
	want["note"] = ""
	assertJSON(t, sent(t, fake, 0, http.MethodPut, "contacts/"+exampleID, "application/json"), want)

	result, err = c.Articles.Update(ctx, exampleID, load[lexwareoffice.Article](t, "articles-update-request"))
	if want := load[lexwareoffice.ActionResult](t, "articles-update-response"); must(t, result, err) != want {
		t.Errorf("article update = %+v, want %+v", result, want)
	}
	req := sent(t, fake, 1, http.MethodPut, "articles/"+exampleID, "application/json")
	assertJSON(t, req, object(t, fixture(t, "articles-update-request.json")))
	if !bytes.Contains(req.Body, []byte(`"netPrice":61.90`)) {
		t.Errorf("lost decimal scale: %s", req.Body)
	}
	fake.AssertSentCount(2)
}

func TestRenderAndDownloadSalesVouchers(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests()
	options := lexwareoffice.VoucherOptions{Finalize: true, PrecedingSalesVoucherID: exampleID}
	contents := []byte("%PDF-\x00\xff")
	const disposition = `attachment; filename="office.pdf"`
	fileReply := httpclienttest.Status(http.StatusOK).WithBody(contents).
		WithHeader("Content-Type", "application/pdf").WithHeader("Content-Disposition", disposition)
	cases := []struct {
		group    string
		create   func() (lexwareoffice.ActionResult, error)
		render   func(context.Context, string) (lexwareoffice.Document, error)
		download func(context.Context, string, ...lexwareoffice.MediaType) (lexwareoffice.DownloadedFile, error)
	}{
		{"invoices", func() (lexwareoffice.ActionResult, error) {
			return c.Invoices.Create(ctx, load[lexwareoffice.Invoice](t, "invoices-create-request"), options)
		}, c.Invoices.RenderDocument, c.Invoices.Download},
		{"quotations", func() (lexwareoffice.ActionResult, error) {
			return c.Quotations.Create(ctx, load[lexwareoffice.Quotation](t, "quotations-create-request"), true)
		}, c.Quotations.RenderDocument, c.Quotations.Download},
		{"credit-notes", func() (lexwareoffice.ActionResult, error) {
			return c.CreditNotes.Create(ctx, load[lexwareoffice.CreditNote](t, "credit-notes-create-request"), options)
		}, c.CreditNotes.RenderDocument, c.CreditNotes.Download},
	}
	for i, tc := range cases {
		fake.Respond(testGateway+tc.group+"?*", reply(t, tc.group+"-create-response", http.StatusCreated)).
			Respond(testGateway+tc.group+"/"+exampleID+"/document", reply(t, tc.group+"-document", http.StatusOK)).
			Respond(testGateway+tc.group+"/"+exampleID+"/file", fileReply)
		result, err := tc.create()
		must(t, result, err)
		req := sent(t, fake, i*3, http.MethodPost, tc.group, "application/json")
		u, err := url.Parse(req.URL)
		query := must(t, u, err).Query()
		want := url.Values{"finalize": {"true"}}
		if tc.group != "quotations" {
			want.Set("precedingSalesVoucherId", exampleID)
		}
		if !reflect.DeepEqual(query, want) {
			t.Errorf("%s query = %v, want %v", tc.group, query, want)
		}
		doc, err := tc.render(ctx, exampleID)
		if want := load[lexwareoffice.Document](t, tc.group+"-document"); must(t, doc, err) != want {
			t.Errorf("document = %+v, want %+v", doc, want)
		}
		sent(t, fake, i*3+1, http.MethodGet, tc.group+"/"+exampleID+"/document", "application/json")
		file, err := tc.download(ctx, exampleID, lexwareoffice.MediaTypePDF)
		if got := must(t, file, err); !bytes.Equal(got.Contents, contents) || got.ContentType != "application/pdf" || got.ContentDisposition != disposition {
			t.Errorf("download = %+v", got)
		}
		sent(t, fake, i*3+2, http.MethodGet, tc.group+"/"+exampleID+"/file", "application/pdf")
	}
	fake.AssertSentCount(9)
}

func TestUploadAndDownloadFiles(t *testing.T) {
	var multipartBodies [][]byte
	app := testApplication(t, laravel.Options{
		Packages: []laravel.Package{lexwareoffice.New()},
		HTTP: func(client *httpclient.Client) *httpclient.Client {
			return client.BeforeSending(func(req *http.Request) error {
				if req.Method != http.MethodPost {
					return nil
				}
				body, err := req.GetBody()
				if err != nil {
					return err
				}
				raw, readErr := io.ReadAll(body)
				if err := errors.Join(readErr, body.Close()); err != nil {
					return err
				}
				multipartBodies = append(multipartBodies, raw)
				return nil
			})
		},
	})
	ctx := app.Context()
	files := lexwareoffice.From(ctx).Files
	contents := []byte("%PDF-\x00\xff")
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"files/"+exampleID, httpclienttest.Status(200).WithBody(contents)).
		Respond(testGateway+"files", httpclienttest.NewSequence(httpclienttest.Status(429), reply(t, "files-upload", http.StatusAccepted)))
	result, err := files.Upload(ctx, "reports/sample.pdf", contents)
	if want := load[lexwareoffice.UploadResult](t, "files-upload"); must(t, result, err) != want {
		t.Errorf("upload = %+v, want %+v", result, want)
	}
	first := sent(t, fake, 0, http.MethodPost, "files", "application/json")
	second := sent(t, fake, 1, http.MethodPost, "files", "application/json")
	for _, req := range []*httpclienttest.Request{first, second} {
		form := req.Data()
		if len(req.Files) != 1 || req.Files[0].Name != "sample.pdf" || req.Files[0].Field != "file" ||
			req.Files[0].ContentType != "application/pdf" || !bytes.Equal(req.Files[0].Contents, contents) || form["type"] != "voucher" {
			t.Errorf("upload files = %+v, fields = %+v", req.Files, form)
		}
	}
	if first.Header.Get("Content-Type") != second.Header.Get("Content-Type") ||
		len(multipartBodies) != 2 || !bytes.Equal(multipartBodies[0], multipartBodies[1]) {
		t.Error("multipart retry changed the boundary or encoded bytes")
	}
	if len(multipartBodies) == 2 && !bytes.Contains(multipartBodies[0], []byte(`filename="sample.pdf"`)) {
		t.Error("multipart header did not send just the basename")
	}

	file, err := files.Download(ctx, exampleID)
	if got := must(t, file, err); !bytes.Equal(got.Contents, contents) || got.ContentType != "" || got.ContentDisposition != "" {
		t.Errorf("download = %+v", got)
	}
	sent(t, fake, 2, http.MethodGet, "files/"+exampleID, "*/*")
	fake.AssertSentCount(3)
}

func TestUploadSelectsContentTypeFromFilenameExtension(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"files", reply(t, "files-upload", http.StatusAccepted))
	for i, tc := range []struct{ input, name, mime string }{
		{"reports/quarter.PDF", "quarter.PDF", "application/pdf"},
		{`C:\reports\quarter.jpg`, "quarter.jpg", "image/jpeg"},
		{"reports/quarter.jpeg", "quarter.jpeg", "image/jpeg"},
		{"reports/quarter.png", "quarter.png", "image/png"},
		{"reports/quarter.xml", "quarter.xml", "application/xml"},
		{"reports/quarter.txt", "quarter.txt", "application/octet-stream"},
		{"reports/quarter", "quarter", "application/octet-stream"},
	} {
		result, err := lexwareoffice.From(ctx).Files.Upload(ctx, tc.input, []byte("voucher bytes"))
		must(t, result, err)
		req := sent(t, fake, i, http.MethodPost, "files", "application/json")
		if len(req.Files) != 1 || req.Files[0].Name != tc.name || req.Files[0].ContentType != tc.mime {
			t.Errorf("upload %q has parts %+v, want filename %q and type %s", tc.input, req.Files, tc.name, tc.mime)
		}
	}
	fake.AssertSentCount(7)
}

func TestDeleteAndListSubscriptions(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"articles/"+exampleID, httpclienttest.Status(204)).
		Respond(testGateway+"event-subscriptions/"+exampleID, httpclienttest.Status(204)).
		Respond(testGateway+"event-subscriptions", reply(t, "event-subscriptions-list", http.StatusOK))
	for _, remove := range []func(context.Context, string) error{c.Articles.Delete, c.EventSubscriptions.Delete} {
		if err := remove(ctx, exampleID); err != nil {
			t.Fatal(err)
		}
	}
	list, err := c.EventSubscriptions.List(ctx)
	if got, want := must(t, list, err), load[lexwareoffice.EventSubscription](t, "event-subscriptions-get"); len(got) != 1 || got[0] != want {
		t.Errorf("subscription list = %+v, want [%+v]", got, want)
	}
	sent(t, fake, 0, http.MethodDelete, "articles/"+exampleID, "application/json")
	sent(t, fake, 1, http.MethodDelete, "event-subscriptions/"+exampleID, "application/json")
	req := sent(t, fake, 2, http.MethodGet, "event-subscriptions", "application/json")
	if strings.Contains(req.URL, "?") {
		t.Errorf("subscription list was paginated: %s", req.URL)
	}
	fake.AssertSentCount(3)
}

func TestReplaceSubscription(t *testing.T) {
	for _, status := range []int{201, 406, 409} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			app := boot(t)
			ctx := app.Context()
			subscriptions := lexwareoffice.From(ctx).EventSubscriptions
			data := load[lexwareoffice.SubscriptionInput](t, "event-subscriptions-create-request")
			fake := httpclienttest.New(app).PreventStrayRequests()
			if status == 409 {
				fake.Respond(testGateway+"event-subscriptions/"+exampleID, httpclienttest.Status(status))
			} else {
				fake.Respond(testGateway+"event-subscriptions/"+exampleID, httpclienttest.Status(204))
			}
			if status == 201 {
				fake.Respond(testGateway+"event-subscriptions", reply(t, "event-subscriptions-create-response", status))
			} else {
				fake.Respond(testGateway+"event-subscriptions", reply(t, "error-codes-regular-error-response", status))
			}

			bad := data
			bad.CallbackURL = "http://example.org/callback"
			if _, err := subscriptions.Update(ctx, exampleID, bad); err == nil {
				t.Fatal("accepted an insecure callback URL")
			}
			fake.AssertNothingSent()
			result, err := subscriptions.Update(ctx, exampleID, data)
			sent(t, fake, 0, http.MethodDelete, "event-subscriptions/"+exampleID, "application/json")
			if status == 409 {
				if _, ok := errors.AsType[*lexwareoffice.Conflict](err); !ok {
					t.Fatalf("delete failure = %v", err)
				}
				fake.AssertSentCount(1)
				return
			}
			req := sent(t, fake, 1, http.MethodPost, "event-subscriptions", "application/json")
			assertJSON(t, req, object(t, fixture(t, "event-subscriptions-create-request.json")))
			fake.AssertSentCount(2)
			if status == 201 {
				want := load[lexwareoffice.ActionResult](t, "event-subscriptions-create-response")
				if got := must(t, result, err); got != want || got.ID == exampleID {
					t.Errorf("replacement = %+v, want %+v", got, want)
				}
				return
			}
			replaced, ok := errors.AsType[*lexwareoffice.SubscriptionReplacementFailed](err)
			validation, wrapped := errors.AsType[*lexwareoffice.Validation](err)
			if !ok || !wrapped || replaced.DeletedID != exampleID || replaced.Status != 406 ||
				validation.Issues()[0]["violation"] != "NOTNULL" {
				t.Errorf("replacement error = %+v", err)
			}
		})
	}
}

func TestLazyPagesRestartAndKeepFilters(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests()
	for _, group := range []string{"contacts", "articles"} {
		last := object(t, fixture(t, group+"-list.json"))
		first := object(t, fixture(t, group+"-list.json"))
		first["last"] = false
		last["number"], last["last"] = 1, true
		fake.Respond(testGateway+group+"?*page=0*", httpclienttest.JSON(first)).
			Respond(testGateway+group+"?*page=1*", httpclienttest.JSON(last))
	}
	contacts, err := c.Contacts.List(ctx, lexwareoffice.ContactListOptions{
		Name: new("A & B"), Email: new("a+b@example.org"), Number: new(0), Customer: new(false), Vendor: new(true), Size: new(2),
	})
	contactSeq := must(t, contacts, err)
	articles, err := c.Articles.List(ctx, lexwareoffice.ArticleListOptions{
		ArticleNumber: new(""), GTIN: new("12345"), Type: new(lexwareoffice.ArticleTypeProduct),
	})
	articleSeq := must(t, articles, err)
	fake.AssertNothingSent()
	for item, err := range contactSeq {
		if must(t, item, err).ID == nil {
			t.Fatal("first contact has no ID")
		}
		break
	}
	fake.AssertSentCount(1)
	for range 2 {
		var n int
		for item, err := range contactSeq {
			if must(t, item, err).ID == nil {
				t.Fatal("contact has no ID")
			}
			n++
		}
		if n != 4 {
			t.Fatalf("contacts yielded %d items", n)
		}
	}
	var n int
	for item, err := range articleSeq {
		if must(t, item, err).ID == nil {
			t.Fatal("article has no ID")
		}
		n++
	}
	if n != 4 {
		t.Fatalf("articles yielded %d items", n)
	}
	fake.AssertSentCount(7)
	for i, page := range []int{0, 0, 1, 0, 1, 0, 1} {
		group := "contacts"
		want := url.Values{"name": {"A &amp; B"}, "email": {"a+b@example.org"}, "number": {"0"}, "customer": {"false"}, "vendor": {"true"}, "size": {"2"}}
		if i >= 5 {
			group = "articles"
			want = url.Values{"articleNumber": {""}, "gtin": {"12345"}, "type": {"PRODUCT"}, "size": {"25"}}
		}
		want.Set("page", strconv.Itoa(page))
		req := sent(t, fake, i, http.MethodGet, group, "application/json")
		u, err := url.Parse(req.URL)
		if query := must(t, u, err).Query(); !reflect.DeepEqual(query, want) {
			t.Errorf("page %d query = %v, want %v", page, query, want)
		}
	}
}

func TestInvalidArgumentsAndMalformedPages(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"articles?*", httpclienttest.Text(`{"number":1,"last":true,"content":[{}]}`)).
		Respond(testGateway+"articles/"+exampleID, httpclienttest.Text(`{"title":"missing fields"}`))
	for _, size := range []int{0, 251} {
		if _, err := c.Contacts.List(ctx, lexwareoffice.ContactListOptions{Size: new(size)}); err == nil {
			t.Errorf("accepted page size %d", size)
		}
	}
	for _, call := range []func() error{
		func() error { _, err := c.Articles.Get(ctx, "not-a-uuid"); return err },
		func() error { _, err := c.Articles.Update(ctx, exampleID, lexwareoffice.Article{}); return err },
		func() error { _, err := c.Contacts.Update(ctx, exampleID, lexwareoffice.Contact{}); return err },
		func() error { _, err := c.Contacts.Create(ctx, lexwareoffice.Contact{Version: new(1)}); return err },
	} {
		if err := call(); err == nil {
			t.Error("accepted a locally invalid argument")
		}
	}
	fake.AssertNothingSent()
	articles, err := c.Articles.List(ctx)
	count := 0
	for _, err := range must(t, articles, err) {
		count++
		if base, ok := errors.AsType[*lexwareoffice.LexwareOfficeException](err); !ok || base.Status != 200 {
			t.Fatalf("page error = %v", err)
		}
	}
	if count != 1 {
		t.Fatalf("malformed page yielded %d items, want one error", count)
	}
	if _, err := c.Articles.Get(ctx, exampleID); err == nil {
		t.Fatal("accepted malformed success payload")
	}
	fake.AssertSentCount(2)
}

func TestSubscriptionReplacementRejectsUnusablePortsBeforeHTTP(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	subscriptions := lexwareoffice.From(ctx).EventSubscriptions
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"event-subscriptions/"+exampleID, httpclienttest.Status(http.StatusNoContent)).
		Respond(testGateway+"event-subscriptions", httpclienttest.Status(http.StatusNotAcceptable))
	for _, callback := range []string{"https://example.org:65536/cb", "https://example.org:0/cb", "https://example.org:/cb"} {
		input := lexwareoffice.SubscriptionInput{EventType: lexwareoffice.EventTypeContactCreated, CallbackURL: callback}
		_, err := subscriptions.Update(ctx, exampleID, input)
		if err == nil {
			t.Errorf("replacement accepted callback %s", callback)
		}
		if _, ok := errors.AsType[*lexwareoffice.SubscriptionReplacementFailed](err); ok {
			t.Errorf("replacement attempted HTTP with callback %s", callback)
		}
	}
	fake.AssertNothingSent()
}

func query(t *testing.T, req *httpclienttest.Request) url.Values {
	t.Helper()
	u, err := url.Parse(req.URL)
	return must(t, u, err).Query()
}

func collect[T any](t *testing.T, seq iter.Seq2[T, error], err error) []T {
	t.Helper()
	var items []T
	for item, err := range must(t, seq, err) {
		items = append(items, must(t, item, err))
	}
	return items
}

func TestSearchFiltersEncodeHTMLOnlyWhereLexwareNeedsIt(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond("*", httpclienttest.Text(`{"number":0,"last":true,"content":[]}`))
	for i, tc := range [][2]string{
		{"johnson & partner", "johnson &amp; partner"}, {"a<b>c", "a&lt;b&gt;c"}, {"johnson &amp; partner", "johnson &amp; partner"},
		{"&lt;&&gt;", "&lt;&amp;&gt;"}, {`Müller "x"`, `Müller "x"`},
	} {
		contacts, err := c.Contacts.List(ctx, lexwareoffice.ContactListOptions{Name: &tc[0], Email: &tc[0]})
		collect(t, contacts, err)
		articles, err := c.Articles.List(ctx, lexwareoffice.ArticleListOptions{ArticleNumber: &tc[0]})
		collect(t, articles, err)
		got := query(t, sent(t, fake, 2*i, http.MethodGet, "contacts", "application/json"))
		if got.Get("name") != tc[1] || got.Get("email") != tc[1] {
			t.Errorf("contact search %q sent %v, want %q", tc[0], got, tc[1])
		}
		if got := query(t, sent(t, fake, 2*i+1, http.MethodGet, "articles", "application/json")); got.Get("articleNumber") != tc[0] {
			t.Errorf("article filter %q sent %v", tc[0], got)
		}
	}
}
