package lexwareoffice

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Contacts struct{ transport *transport }
type Articles struct{ transport *transport }
type Files struct{ transport *transport }
type EventSubscriptions struct{ transport *transport }

var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func resourceRequest(method, group, id string) (request, error) {
	if !uuid.MatchString(id) {
		return request{}, fmt.Errorf("expected a resource UUID, got %q", id)
	}
	return request{method: method, path: group + "/" + id}, nil
}

func getRecord[T any](ctx context.Context, t *transport, group, id string) (T, error) {
	req, err := resourceRequest(http.MethodGet, group, id)
	if err != nil {
		var zero T
		return zero, err
	}
	return jsonResponse[T](ctx, t, req, nil)
}

func updateRecord(ctx context.Context, t *transport, group, id string, value any) (ActionResult, error) {
	req, err := resourceRequest(http.MethodPut, group, id)
	if err != nil {
		return ActionResult{}, err
	}
	return jsonResponse[ActionResult](ctx, t, req, value)
}

func deleteRecord(ctx context.Context, t *transport, group, id string) error {
	req, err := resourceRequest(http.MethodDelete, group, id)
	if err != nil {
		return err
	}
	req.accept = "application/json"
	_, err = t.send(ctx, req)
	return err
}

func (r Contacts) Get(ctx context.Context, id string) (Contact, error) {
	return getRecord[Contact](ctx, r.transport, "contacts", id)
}

func (r Contacts) Create(ctx context.Context, contact Contact) (ActionResult, error) {
	if contact.Version == nil || *contact.Version != 0 {
		return ActionResult{}, fmt.Errorf("a new contact starts at version 0")
	}
	return jsonResponse[ActionResult](ctx, r.transport, request{method: http.MethodPost, path: "contacts"}, contact)
}

func (r Contacts) Update(ctx context.Context, id string, contact Contact) (ActionResult, error) {
	if err := requireVersion(contact.Version); err != nil {
		return ActionResult{}, err
	}
	return updateRecord(ctx, r.transport, "contacts", id, contact)
}

func (r Articles) Get(ctx context.Context, id string) (Article, error) {
	return getRecord[Article](ctx, r.transport, "articles", id)
}

func (r Articles) Create(ctx context.Context, article Article) (ActionResult, error) {
	if article.Version != nil && *article.Version != 0 {
		return ActionResult{}, fmt.Errorf("a new article starts at version 0")
	}
	return jsonResponse[ActionResult](ctx, r.transport, request{method: http.MethodPost, path: "articles"}, article)
}

func (r Articles) Update(ctx context.Context, id string, article Article) (ActionResult, error) {
	if err := requireVersion(article.Version); err != nil {
		return ActionResult{}, err
	}
	return updateRecord(ctx, r.transport, "articles", id, article)
}

func (r Articles) Delete(ctx context.Context, id string) error {
	return deleteRecord(ctx, r.transport, "articles", id)
}

func requireVersion(version *int) error {
	if version == nil || *version < 0 {
		return fmt.Errorf("supply the version from the latest read")
	}
	return nil
}

// VoucherOptions controls sales voucher creation. Omit it to create a draft.
type VoucherOptions struct {
	Finalize                bool
	PrecedingSalesVoucherID string
}

type Invoices struct{ salesVouchers[Invoice] }
type Quotations struct{ salesVouchers[Quotation] }
type CreditNotes struct{ salesVouchers[CreditNote] }

type salesVouchers[T any] struct {
	transport *transport
	group     string
}

func (r salesVouchers[T]) Get(ctx context.Context, id string) (T, error) {
	return getRecord[T](ctx, r.transport, r.group, id)
}

func (r Invoices) Create(ctx context.Context, invoice Invoice, options ...VoucherOptions) (ActionResult, error) {
	if err := validateLineItems(invoice.LineItems, false); err != nil {
		return ActionResult{}, err
	}
	return r.create(ctx, invoice, options)
}

func (r Quotations) Create(ctx context.Context, quotation Quotation, finalize ...bool) (ActionResult, error) {
	value, err := oneOption(finalize)
	if err != nil {
		return ActionResult{}, err
	}
	return r.create(ctx, quotation, []VoucherOptions{{Finalize: value}})
}

func (r CreditNotes) Create(ctx context.Context, creditNote CreditNote, options ...VoucherOptions) (ActionResult, error) {
	if err := validateLineItems(creditNote.LineItems, true); err != nil {
		return ActionResult{}, err
	}
	return r.create(ctx, creditNote, options)
}

func validateLineItems(items []LineItem, creditNote bool) error {
	for i, item := range items {
		if item.SubItems != nil || item.Optional != nil || item.Alternative != nil {
			return fmt.Errorf("line item %d: subItems, optional and alternative require a quotation", i)
		}
		if creditNote && item.DiscountPercentage != nil {
			return fmt.Errorf("line item %d: discountPercentage is unsupported on credit notes", i)
		}
	}
	return nil
}

func (r salesVouchers[T]) create(ctx context.Context, voucher T, options []VoucherOptions) (ActionResult, error) {
	option, err := oneOption(options)
	if err != nil {
		return ActionResult{}, err
	}
	query := make(url.Values)
	if option.Finalize {
		query.Set("finalize", "true")
	}
	if option.PrecedingSalesVoucherID != "" {
		if !uuid.MatchString(option.PrecedingSalesVoucherID) {
			return ActionResult{}, fmt.Errorf("expected a preceding sales voucher UUID, got %q", option.PrecedingSalesVoucherID)
		}
		query.Set("precedingSalesVoucherId", option.PrecedingSalesVoucherID)
	}
	return jsonResponse[ActionResult](ctx, r.transport, request{method: http.MethodPost, path: r.group, query: query}, voucher)
}

func (r salesVouchers[T]) RenderDocument(ctx context.Context, id string) (Document, error) {
	req, err := resourceRequest(http.MethodGet, r.group, id)
	if err != nil {
		return Document{}, err
	}
	req.path += "/document"
	return jsonResponse[Document](ctx, r.transport, req, nil)
}

func (r salesVouchers[T]) Download(ctx context.Context, id string, accept ...MediaType) (DownloadedFile, error) {
	req, err := resourceRequest(http.MethodGet, r.group, id)
	if err != nil {
		return DownloadedFile{}, err
	}
	req.path += "/file"
	return download(ctx, r.transport, req, accept)
}

func (r Files) Download(ctx context.Context, id string, accept ...MediaType) (DownloadedFile, error) {
	req, err := resourceRequest(http.MethodGet, "files", id)
	if err != nil {
		return DownloadedFile{}, err
	}
	return download(ctx, r.transport, req, accept)
}

func download(ctx context.Context, t *transport, req request, accepts []MediaType) (DownloadedFile, error) {
	accept := MediaTypeAny
	if len(accepts) > 0 {
		var err error
		accept, err = oneOption(accepts)
		if err != nil {
			return DownloadedFile{}, err
		}
		if err := checkEnum(accept); err != nil {
			return DownloadedFile{}, err
		}
	}
	req.accept = string(accept)
	res, err := t.send(ctx, req)
	if err != nil {
		return DownloadedFile{}, err
	}
	return DownloadedFile{
		Contents:           res.Body,
		ContentType:        res.Header.Get("Content-Type"),
		ContentDisposition: res.Header.Get("Content-Disposition"),
	}, nil
}

func (r Files) Upload(ctx context.Context, filename string, contents []byte) (UploadResult, error) {
	if strings.ContainsAny(filename, "\r\n") {
		return UploadResult{}, fmt.Errorf("filename contains a line break")
	}
	// A caller may supply a path from either platform.
	filename = strings.TrimRight(filename, `/\`)
	filename = filename[strings.LastIndexAny(filename, `/\`)+1:]
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", multipart.FileContentDisposition("file", filename))
	header.Set("Content-Type", uploadMediaType(filename))
	file, err := writer.CreatePart(header)
	if err != nil {
		return UploadResult{}, err
	}
	if _, err := file.Write(contents); err != nil {
		return UploadResult{}, err
	}
	if err := writer.WriteField("type", "voucher"); err != nil {
		return UploadResult{}, err
	}
	if err := writer.Close(); err != nil {
		return UploadResult{}, err
	}
	req := request{method: http.MethodPost, path: "files", body: body.Bytes(), contentType: writer.FormDataContentType()}
	return jsonResponse[UploadResult](ctx, r.transport, req, nil)
}

func uploadMediaType(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".pdf":
		return string(MediaTypePDF)
	case ".xml":
		return string(MediaTypeXML)
	case ".jpg", ".jpeg":
		return string(MediaTypeJPEG)
	case ".png":
		return string(MediaTypePNG)
	default:
		return "application/octet-stream"
	}
}

func (r EventSubscriptions) Get(ctx context.Context, id string) (EventSubscription, error) {
	return getRecord[EventSubscription](ctx, r.transport, "event-subscriptions", id)
}

func (r EventSubscriptions) List(ctx context.Context) ([]EventSubscription, error) {
	type response struct {
		Content []EventSubscription `json:"content" lexware:"required"`
	}
	result, err := jsonResponse[response](ctx, r.transport, request{method: http.MethodGet, path: "event-subscriptions"}, nil)
	return result.Content, err
}

func (r EventSubscriptions) Create(ctx context.Context, subscription SubscriptionInput) (ActionResult, error) {
	if err := subscription.validate(); err != nil {
		return ActionResult{}, err
	}
	return r.create(ctx, subscription)
}

func (r EventSubscriptions) create(ctx context.Context, subscription SubscriptionInput) (ActionResult, error) {
	return jsonResponse[ActionResult](ctx, r.transport, request{method: http.MethodPost, path: "event-subscriptions"}, subscription)
}

func (r EventSubscriptions) Delete(ctx context.Context, id string) error {
	return deleteRecord(ctx, r.transport, "event-subscriptions", id)
}

func (r EventSubscriptions) Update(ctx context.Context, id string, subscription SubscriptionInput) (ActionResult, error) {
	if err := subscription.validate(); err != nil {
		return ActionResult{}, err
	}
	if err := r.Delete(ctx, id); err != nil {
		return ActionResult{}, err
	}
	result, err := r.create(ctx, subscription)
	if err != nil {
		return ActionResult{}, replacementFailure(id, err)
	}
	return result, nil
}

func (s SubscriptionInput) validate() error {
	u, err := url.Parse(s.CallbackURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || !utf8.ValidString(s.CallbackURL) ||
		strings.ContainsAny(s.CallbackURL, " \t\r\n") {
		return fmt.Errorf("a subscription callback requires an absolute HTTPS URL")
	}
	if !validURLPort(u) {
		return fmt.Errorf("a subscription callback port must be between 1 and 65535")
	}
	return checkEnum(s.EventType)
}

func oneOption[T any](options []T) (T, error) {
	var zero T
	switch len(options) {
	case 0:
		return zero, nil
	case 1:
		return options[0], nil
	default:
		return zero, fmt.Errorf("expected at most one options argument")
	}
}
