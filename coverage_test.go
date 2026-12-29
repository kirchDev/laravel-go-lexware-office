package lexwareoffice_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"github.com/kirchDev/laravel-go-lexware-office"
)

func TestGetAdditionalResources(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests()
	groups := []string{"order-confirmations", "delivery-notes", "dunnings", "down-payment-invoices", "recurring-templates", "vouchers"}
	for _, group := range groups {
		fake.Respond(testGateway+group+"/"+exampleID, reply(t, group+"-get", http.StatusOK))
	}
	getResource(t, ctx, "order-confirmations", c.OrderConfirmations.Get)
	getResource(t, ctx, "delivery-notes", c.DeliveryNotes.Get)
	getResource(t, ctx, "dunnings", c.Dunnings.Get)
	getResource(t, ctx, "down-payment-invoices", c.DownPaymentInvoices.Get)
	getResource(t, ctx, "recurring-templates", c.RecurringTemplates.Get)
	getResource(t, ctx, "vouchers", c.Vouchers.Get)
	fake.AssertSentCount(len(groups))
	for i, group := range groups {
		sent(t, fake, i, http.MethodGet, group+"/"+exampleID, "application/json")
	}
}

func TestCreateAdditionalVouchersFromFixtures(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests()
	options := lexwareoffice.VoucherOptions{Finalize: true, PrecedingSalesVoucherID: exampleID}
	pursued := url.Values{"finalize": {"true"}, "precedingSalesVoucherId": {exampleID}}
	for i, tc := range []struct {
		group  string
		query  url.Values
		create func() (lexwareoffice.ActionResult, error)
	}{
		{"order-confirmations", pursued, func() (lexwareoffice.ActionResult, error) {
			return c.OrderConfirmations.Create(ctx, load[lexwareoffice.OrderConfirmation](t, "order-confirmations-create-request"), options)
		}},
		{"delivery-notes", pursued, func() (lexwareoffice.ActionResult, error) {
			return c.DeliveryNotes.Create(ctx, load[lexwareoffice.DeliveryNote](t, "delivery-notes-create-request"), options)
		}},
		{"delivery-notes", url.Values{}, func() (lexwareoffice.ActionResult, error) {
			return c.DeliveryNotes.Create(ctx, load[lexwareoffice.DeliveryNote](t, "delivery-notes-create-request"))
		}},
		{"dunnings", url.Values{"precedingSalesVoucherId": {exampleID}}, func() (lexwareoffice.ActionResult, error) {
			return c.Dunnings.Create(ctx, load[lexwareoffice.Dunning](t, "dunnings-create-request"), exampleID)
		}},
		{"vouchers", url.Values{}, func() (lexwareoffice.ActionResult, error) {
			return c.Vouchers.Create(ctx, load[lexwareoffice.Voucher](t, "vouchers-create-request"))
		}},
	} {
		created := reply(t, tc.group+"-create-response", http.StatusCreated)
		fake.Respond(testGateway+tc.group, created).Respond(testGateway+tc.group+"?*", created)
		result, err := tc.create()
		if want := load[lexwareoffice.ActionResult](t, tc.group+"-create-response"); must(t, result, err) != want {
			t.Errorf("%s create = %+v, want %+v", tc.group, result, want)
		}
		want := object(t, fixture(t, tc.group+"-create-request.json"))
		delete(want, "archived")
		if tc.group == "dunnings" {
			want["totalPrice"] = map[string]any{"currency": "EUR"}
		}
		if tc.group == "delivery-notes" {
			for _, item := range want["lineItems"].([]any) {
				delete(item.(map[string]any), "unitPrice")
			}
		}
		req := sent(t, fake, i, http.MethodPost, tc.group, "application/json")
		assertJSON(t, req, want)
		if got := query(t, req); !reflect.DeepEqual(got, tc.query) {
			t.Errorf("%s query = %v, want %v", tc.group, got, tc.query)
		}
	}
}

func TestDownloadAdditionalSalesVouchers(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests().Respond("*", httpclienttest.Text("pdf"))
	for i, tc := range []struct {
		group    string
		download func(context.Context, string, ...lexwareoffice.MediaType) (lexwareoffice.DownloadedFile, error)
	}{
		{"order-confirmations", c.OrderConfirmations.Download},
		{"delivery-notes", c.DeliveryNotes.Download},
		{"dunnings", c.Dunnings.Download},
		{"down-payment-invoices", c.DownPaymentInvoices.Download},
	} {
		file, err := tc.download(ctx, exampleID, lexwareoffice.MediaTypePDF)
		if string(must(t, file, err).Contents) != "pdf" {
			t.Errorf("%s download = %+v", tc.group, file)
		}
		sent(t, fake, i, http.MethodGet, tc.group+"/"+exampleID+"/file", "application/pdf")
	}
}

func TestAdditionalVouchersRejectInvalidInputBeforeHTTP(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests()
	for _, id := range []string{"", "invalid"} {
		if _, err := c.Dunnings.Create(ctx, load[lexwareoffice.Dunning](t, "dunnings-create-request"), id); err == nil {
			t.Errorf("dunning accepted preceding invoice ID %q", id)
		}
	}
	for name, apply := range map[string]func(*lexwareoffice.LineItem){
		"subItems":           func(item *lexwareoffice.LineItem) { item.SubItems = []lexwareoffice.LineItem{} },
		"optional":           func(item *lexwareoffice.LineItem) { item.Optional = new(false) },
		"alternative":        func(item *lexwareoffice.LineItem) { item.Alternative = new(false) },
		"discountPercentage": func(item *lexwareoffice.LineItem) { item.DiscountPercentage = new(lexwareoffice.Decimal("0")) },
	} {
		note := load[lexwareoffice.DeliveryNote](t, "delivery-notes-create-request")
		apply(&note.LineItems[0])
		if _, err := c.DeliveryNotes.Create(ctx, note); err == nil {
			t.Errorf("delivery note accepted %s", name)
		}
		if name == "discountPercentage" {
			continue
		}
		confirmation := load[lexwareoffice.OrderConfirmation](t, "order-confirmations-create-request")
		apply(&confirmation.LineItems[0])
		if _, err := c.OrderConfirmations.Create(ctx, confirmation); err == nil {
			t.Errorf("order confirmation accepted %s", name)
		}
		dunning := load[lexwareoffice.Dunning](t, "dunnings-create-request")
		apply(&dunning.LineItems[0])
		if _, err := c.Dunnings.Create(ctx, dunning, exampleID); err == nil {
			t.Errorf("dunning accepted %s", name)
		}
	}
	for name, options := range map[string]lexwareoffice.VoucherlistOptions{
		"overdue combination": {Statuses: []lexwareoffice.VoucherStatus{lexwareoffice.VoucherStatusOverdue, lexwareoffice.VoucherStatusOpen}},
		"contact ID":          {ContactID: new("invalid")},
		"voucher type":        {Types: []lexwareoffice.VoucherType{"future"}},
		"status":              {Statuses: []lexwareoffice.VoucherStatus{"future"}},
		"sort":                {Sort: new(lexwareoffice.VoucherlistSort("future"))},
		"direction":           {Direction: new(lexwareoffice.SortDirection("sideways"))},
		"page size":           {Size: new(251)},
	} {
		if _, err := c.Voucherlist.List(ctx, options); err == nil {
			t.Errorf("voucherlist accepted an invalid %s", name)
		}
	}
	fake.AssertNothingSent()
}

func TestReferenceLists(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	c := lexwareoffice.From(ctx)
	fake := httpclienttest.New(app).PreventStrayRequests()
	groups := []string{"countries", "payment-conditions", "posting-categories", "print-layouts"}
	for _, group := range groups {
		fake.Respond(testGateway+group, reply(t, group+"-list", http.StatusOK))
	}
	countries, err := c.Countries.List(ctx)
	must(t, countries, err)
	conditions, err := c.PaymentConditions.List(ctx)
	must(t, conditions, err)
	categories, err := c.PostingCategories.List(ctx)
	must(t, categories, err)
	layouts, err := c.PrintLayouts.List(ctx)
	must(t, layouts, err)
	for i, size := range []int{len(countries), len(conditions), len(categories), len(layouts)} {
		var want []any
		if err := json.Unmarshal(fixture(t, groups[i]+"-list.json"), &want); err != nil {
			t.Fatal(err)
		}
		if size == 0 || size != len(want) {
			t.Errorf("%s returned %d items, want %d", groups[i], size, len(want))
		}
		if req := sent(t, fake, i, http.MethodGet, groups[i], "application/json"); strings.Contains(req.URL, "?") {
			t.Errorf("reference list was paginated: %s", req.URL)
		}
	}
	for i, want := range []lexwareoffice.CountryTaxClassification{
		lexwareoffice.CountryTaxClassificationGermany, lexwareoffice.CountryTaxClassificationIntraCommunity, lexwareoffice.CountryTaxClassificationThirdPartyCountry,
	} {
		if countries[i].TaxClassification != want {
			t.Errorf("country %d = %+v, want %s", i, countries[i], want)
		}
	}
	if *conditions[1].PaymentDiscountConditions.DiscountPercentage != "3.00" ||
		categories[0].Type != lexwareoffice.PostingCategoryTypeOutgo || !layouts[0].Default {
		t.Errorf("lost typed fields: %+v, %+v, %+v", conditions[1], categories[0], layouts[0])
	}
}

func TestMalformedReferenceListRetainsStatus(t *testing.T) {
	for _, body := range []string{"{}", "text", "null", "[1]", "[null]", "[{}]"} {
		app := boot(t)
		ctx := app.Context()
		httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"countries", httpclienttest.Text(body).WithStatus(203))
		_, err := lexwareoffice.From(ctx).Countries.List(ctx)
		if base, ok := errors.AsType[*lexwareoffice.LexwareOfficeException](err); !ok || base.Status != 203 {
			t.Errorf("list %s error = %v", body, err)
		}
	}
}

func TestProfile(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	fake := httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"profile", reply(t, "profile-get", http.StatusOK))
	profile, err := lexwareoffice.From(ctx).Profile.Get(ctx)
	must(t, profile, err)
	sent(t, fake, 0, http.MethodGet, "profile", "application/json")
	if profile.Created.UserEmail != "erika.musterfrau@testfirma.de" || profile.TaxType != lexwareoffice.TaxTypeNet ||
		profile.DistanceSalesPrinciple != nil || !reflect.DeepEqual(profile.BusinessFeatures, []string{"INVOICING", "INVOICING_PRO", "BOOKKEEPING"}) {
		t.Errorf("profile = %+v", profile)
	}
}

func TestPaymentOpenAmountAcceptsNumberAndQuotedNumber(t *testing.T) {
	body := fixture(t, "payments-get.json")
	for amount, want := range map[string]lexwareoffice.Decimal{
		`"1337.00"`: "1337.00", "200.00": "200.00", "0": "0", "-0": "-0", `"open"`: "", `""`: "", "null": "", "true": "",
	} {
		app := boot(t)
		ctx := app.Context()
		fake := httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"payments/"+exampleID,
			httpclienttest.Status(200).WithBody(bytes.Replace(body, []byte(`"1337.00"`), []byte(amount), 1)))
		payment, err := lexwareoffice.From(ctx).Payments.Get(ctx, exampleID)
		sent(t, fake, 0, http.MethodGet, "payments/"+exampleID, "application/json")
		if want == "" {
			if _, ok := errors.AsType[*lexwareoffice.LexwareOfficeException](err); !ok {
				t.Errorf("open amount %s error = %v", amount, err)
			}
			continue
		}
		must(t, payment, err)
		if payment.OpenAmount != want || payment.PaymentStatus != lexwareoffice.PaymentStatusOpenRevenue ||
			payment.VoucherType != lexwareoffice.VoucherTypeSalesInvoice || payment.PaymentItems[1].Amount != "39.99" ||
			payment.PaymentItems[1].PaymentItemType != lexwareoffice.PaymentItemTypeManualPayment {
			t.Errorf("open amount %s read as %+v", amount, payment)
		}
	}
	if _, err := lexwareoffice.FromJSON[lexwareoffice.Payment](bytes.Replace(body, []byte("39.99"), []byte(`"39.99"`), 1)); err == nil {
		t.Error("payment item accepted a quoted amount")
	}
}

func TestRecurringTemplateList(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	templates := lexwareoffice.From(ctx).RecurringTemplates
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"recurring-templates?*", reply(t, "recurring-templates-list", http.StatusOK))
	seq, err := templates.List(ctx, lexwareoffice.RecurringTemplateListOptions{
		Sort: new(lexwareoffice.RecurringTemplateSortNextExecutionDate), Direction: new(lexwareoffice.SortDirectionAscending), Size: new(1),
	})
	list := collect(t, seq, err)
	if len(list) != 2 || list[0].LineItems != nil ||
		list[0].RecurringTemplateSettings.ExecutionInterval != lexwareoffice.ExecutionIntervalQuarterly ||
		list[0].RecurringTemplateSettings.ExecutionStatus != lexwareoffice.ExecutionStatusPaused {
		t.Errorf("templates = %+v", list)
	}
	seq, err = templates.List(ctx, lexwareoffice.RecurringTemplateListOptions{Sort: new(lexwareoffice.RecurringTemplateSortCreatedDate)})
	collect(t, seq, err)
	seq, err = templates.List(ctx)
	collect(t, seq, err)
	for i, want := range []url.Values{
		{"sort": {"nextExecutionDate,ASC"}, "page": {"0"}, "size": {"1"}},
		{"sort": {"createdDate,DESC"}, "page": {"0"}, "size": {"25"}},
		{"page": {"0"}, "size": {"25"}},
	} {
		if got := query(t, sent(t, fake, i, http.MethodGet, "recurring-templates", "application/json")); !reflect.DeepEqual(got, want) {
			t.Errorf("query = %v, want %v", got, want)
		}
	}
}

func TestVoucherlistFilters(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	voucherlist := lexwareoffice.From(ctx).Voucherlist
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"voucherlist?*", reply(t, "voucherlist-list", http.StatusOK))
	seq, err := voucherlist.List(ctx)
	entries := collect(t, seq, err)
	if len(entries) != 3 || entries[0].ContactID != nil || *entries[0].OpenAmount != "80.04" || entries[2].VoucherStatus != "overdue" {
		t.Errorf("entries = %+v", entries)
	}
	seq, err = voucherlist.List(ctx, lexwareoffice.VoucherlistOptions{
		Types:    []lexwareoffice.VoucherType{lexwareoffice.VoucherTypePurchaseInvoice, lexwareoffice.VoucherTypeInvoice},
		Statuses: []lexwareoffice.VoucherStatus{lexwareoffice.VoucherStatusOpen, lexwareoffice.VoucherStatusSEPADebit},
		Archived: new(false), ContactID: new(exampleID),
		VoucherDateFrom: new("2023-01-01"), VoucherDateTo: new("2023-01-31"),
		CreatedDateFrom: new("2023-02-01"), CreatedDateTo: new("2023-02-28"),
		UpdatedDateFrom: new("2023-03-01"), UpdatedDateTo: new("2023-03-31"),
		VoucherNumber: new("A & <B>"), Sort: new(lexwareoffice.VoucherlistSortVoucherNumber),
		Direction: new(lexwareoffice.SortDirectionAscending), Size: new(250),
	})
	collect(t, seq, err)
	seq, err = voucherlist.List(ctx, lexwareoffice.VoucherlistOptions{Statuses: []lexwareoffice.VoucherStatus{lexwareoffice.VoucherStatusOverdue}})
	collect(t, seq, err)
	for i, want := range []url.Values{
		{"voucherType": {"any"}, "voucherStatus": {"any"}, "page": {"0"}, "size": {"25"}},
		{"voucherType": {"purchaseinvoice,invoice"}, "voucherStatus": {"open,sepadebit"}, "archived": {"false"}, "contactId": {exampleID},
			"voucherDateFrom": {"2023-01-01"}, "voucherDateTo": {"2023-01-31"}, "createdDateFrom": {"2023-02-01"}, "createdDateTo": {"2023-02-28"},
			"updatedDateFrom": {"2023-03-01"}, "updatedDateTo": {"2023-03-31"}, "voucherNumber": {"A &amp; &lt;B&gt;"},
			"sort": {"voucherNumber,ASC"}, "page": {"0"}, "size": {"250"}},
		{"voucherType": {"any"}, "voucherStatus": {"overdue"}, "page": {"0"}, "size": {"25"}},
	} {
		if got := query(t, sent(t, fake, i, http.MethodGet, "voucherlist", "application/json")); !reflect.DeepEqual(got, want) {
			t.Errorf("query = %v, want %v", got, want)
		}
	}
}

func TestVoucherlistKeepsFutureTypesAndStatuses(t *testing.T) {
	entry, err := lexwareoffice.FromJSON[lexwareoffice.VoucherlistEntry]([]byte(`{"id":"1","voucherType":"futuretype","voucherStatus":"futurestatus"}`))
	if must(t, entry, err).VoucherType != "futuretype" || entry.VoucherStatus != "futurestatus" {
		t.Errorf("entry = %+v", entry)
	}
}

func TestVoucherUpdateRequiresVersionAndFiles(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	vouchers := lexwareoffice.From(ctx).Vouchers
	fake := httpclienttest.New(app).PreventStrayRequests().
		Respond(testGateway+"vouchers/"+exampleID, reply(t, "vouchers-create-response", http.StatusOK))
	voucher := func(version *int, files []string) lexwareoffice.Voucher {
		return lexwareoffice.Voucher{Type: lexwareoffice.VoucherTypeSalesInvoice, TaxType: lexwareoffice.TaxTypeGross,
			Version: version, VoucherStatus: new(lexwareoffice.VoucherStatusOpen), Files: files}
	}
	for _, bad := range []lexwareoffice.Voucher{voucher(nil, []string{}), voucher(new(-1), []string{}), voucher(new(1), nil)} {
		if _, err := vouchers.Update(ctx, exampleID, bad); err == nil {
			t.Errorf("accepted update %+v", bad)
		}
	}
	if _, err := vouchers.Create(ctx, voucher(new(0), nil)); err == nil {
		t.Error("a new voucher accepted a version")
	}
	fake.AssertNothingSent()

	result, err := vouchers.Update(ctx, exampleID, voucher(new(1), []string{}))
	must(t, result, err)
	assertJSON(t, sent(t, fake, 0, http.MethodPut, "vouchers/"+exampleID, "application/json"), map[string]any{
		"type": "salesinvoice", "taxType": "gross", "version": json.Number("1"), "voucherStatus": "open", "files": []any{},
	})

	result, err = vouchers.Update(ctx, exampleID, load[lexwareoffice.Voucher](t, "vouchers-get"))
	must(t, result, err)
	want := object(t, fixture(t, "vouchers-get.json"))
	for _, name := range []string{"id", "organizationId", "createdDate", "updatedDate"} {
		delete(want, name)
	}
	assertJSON(t, sent(t, fake, 1, http.MethodPut, "vouchers/"+exampleID, "application/json"), want)
}

func TestVoucherFileUploadOmitsType(t *testing.T) {
	app := boot(t)
	ctx := app.Context()
	vouchers := lexwareoffice.From(ctx).Vouchers
	fake := httpclienttest.New(app).PreventStrayRequests().Respond(testGateway+"vouchers/"+exampleID+"/files",
		httpclienttest.Text(`{"id":"`+exampleID+`"}`).WithStatus(202))
	for _, filename := range []string{"a\r\nb.pdf", "a\x00.pdf"} {
		if _, err := vouchers.UploadFile(ctx, exampleID, filename, nil); err == nil {
			t.Errorf("accepted filename %q", filename)
		}
	}
	if _, err := vouchers.UploadFile(ctx, "invalid", "receipt.xml", nil); err == nil {
		t.Error("accepted an invalid voucher ID")
	}
	fake.AssertNothingSent()
	file, err := vouchers.UploadFile(ctx, exampleID, "/tmp/receipt.xml", []byte("<x/>"))
	if must(t, file, err).ID != exampleID {
		t.Errorf("file = %+v", file)
	}
	req := sent(t, fake, 0, http.MethodPost, "vouchers/"+exampleID+"/files", "application/json")
	if len(req.Files) != 1 || req.Files[0].Name != "receipt.xml" || req.Files[0].Field != "file" || req.Files[0].ContentType != "application/xml" ||
		string(req.Files[0].Contents) != "<x/>" || len(req.Data()) != 0 {
		t.Errorf("upload files = %+v, fields = %+v", req.Files, req.Data())
	}
}
