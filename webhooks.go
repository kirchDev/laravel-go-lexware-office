package lexwareoffice

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha512"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/event"
)

//go:embed resources/webhook-public.pem
var webhookPublicKey []byte

// WebhookReceived is dispatched for each verified delivery, including future
// event types. Known types dispatch a second event with the same payload.
type WebhookReceived struct{ Payload WebhookPayload }

type ArticleCreated WebhookReceived
type ArticleChanged WebhookReceived
type ArticleDeleted WebhookReceived
type ContactCreated WebhookReceived
type ContactChanged WebhookReceived
type ContactDeleted WebhookReceived
type CreditNoteCreated WebhookReceived
type CreditNoteChanged WebhookReceived
type CreditNoteDeleted WebhookReceived
type CreditNoteStatusChanged WebhookReceived
type DeliveryNoteCreated WebhookReceived
type DeliveryNoteChanged WebhookReceived
type DeliveryNoteDeleted WebhookReceived
type DeliveryNoteStatusChanged WebhookReceived
type DownPaymentInvoiceCreated WebhookReceived
type DownPaymentInvoiceChanged WebhookReceived
type DownPaymentInvoiceDeleted WebhookReceived
type DownPaymentInvoiceStatusChanged WebhookReceived
type DunningCreated WebhookReceived
type DunningChanged WebhookReceived
type DunningDeleted WebhookReceived
type InvoiceCreated WebhookReceived
type InvoiceChanged WebhookReceived
type InvoiceDeleted WebhookReceived
type InvoiceStatusChanged WebhookReceived
type OrderConfirmationCreated WebhookReceived
type OrderConfirmationChanged WebhookReceived
type OrderConfirmationDeleted WebhookReceived
type OrderConfirmationStatusChanged WebhookReceived
type PaymentChanged WebhookReceived
type QuotationCreated WebhookReceived
type QuotationChanged WebhookReceived
type QuotationDeleted WebhookReceived
type QuotationStatusChanged WebhookReceived
type RecurringTemplateCreated WebhookReceived
type RecurringTemplateChanged WebhookReceived
type RecurringTemplateDeleted WebhookReceived
type TokenRevoked WebhookReceived
type VoucherCreated WebhookReceived
type VoucherChanged WebhookReceived
type VoucherDeleted WebhookReceived
type VoucherStatusChanged WebhookReceived

var webhookEvents = map[EventType]func(WebhookReceived) any{
	EventTypeArticleCreated:                  typedWebhook[ArticleCreated],
	EventTypeArticleChanged:                  typedWebhook[ArticleChanged],
	EventTypeArticleDeleted:                  typedWebhook[ArticleDeleted],
	EventTypeContactCreated:                  typedWebhook[ContactCreated],
	EventTypeContactChanged:                  typedWebhook[ContactChanged],
	EventTypeContactDeleted:                  typedWebhook[ContactDeleted],
	EventTypeCreditNoteCreated:               typedWebhook[CreditNoteCreated],
	EventTypeCreditNoteChanged:               typedWebhook[CreditNoteChanged],
	EventTypeCreditNoteDeleted:               typedWebhook[CreditNoteDeleted],
	EventTypeCreditNoteStatusChanged:         typedWebhook[CreditNoteStatusChanged],
	EventTypeDeliveryNoteCreated:             typedWebhook[DeliveryNoteCreated],
	EventTypeDeliveryNoteChanged:             typedWebhook[DeliveryNoteChanged],
	EventTypeDeliveryNoteDeleted:             typedWebhook[DeliveryNoteDeleted],
	EventTypeDeliveryNoteStatusChanged:       typedWebhook[DeliveryNoteStatusChanged],
	EventTypeDownPaymentInvoiceCreated:       typedWebhook[DownPaymentInvoiceCreated],
	EventTypeDownPaymentInvoiceChanged:       typedWebhook[DownPaymentInvoiceChanged],
	EventTypeDownPaymentInvoiceDeleted:       typedWebhook[DownPaymentInvoiceDeleted],
	EventTypeDownPaymentInvoiceStatusChanged: typedWebhook[DownPaymentInvoiceStatusChanged],
	EventTypeDunningCreated:                  typedWebhook[DunningCreated],
	EventTypeDunningChanged:                  typedWebhook[DunningChanged],
	EventTypeDunningDeleted:                  typedWebhook[DunningDeleted],
	EventTypeInvoiceCreated:                  typedWebhook[InvoiceCreated],
	EventTypeInvoiceChanged:                  typedWebhook[InvoiceChanged],
	EventTypeInvoiceDeleted:                  typedWebhook[InvoiceDeleted],
	EventTypeInvoiceStatusChanged:            typedWebhook[InvoiceStatusChanged],
	EventTypeOrderConfirmationCreated:        typedWebhook[OrderConfirmationCreated],
	EventTypeOrderConfirmationChanged:        typedWebhook[OrderConfirmationChanged],
	EventTypeOrderConfirmationDeleted:        typedWebhook[OrderConfirmationDeleted],
	EventTypeOrderConfirmationStatusChanged:  typedWebhook[OrderConfirmationStatusChanged],
	EventTypePaymentChanged:                  typedWebhook[PaymentChanged],
	EventTypeQuotationCreated:                typedWebhook[QuotationCreated],
	EventTypeQuotationChanged:                typedWebhook[QuotationChanged],
	EventTypeQuotationDeleted:                typedWebhook[QuotationDeleted],
	EventTypeQuotationStatusChanged:          typedWebhook[QuotationStatusChanged],
	EventTypeRecurringTemplateCreated:        typedWebhook[RecurringTemplateCreated],
	EventTypeRecurringTemplateChanged:        typedWebhook[RecurringTemplateChanged],
	EventTypeRecurringTemplateDeleted:        typedWebhook[RecurringTemplateDeleted],
	EventTypeTokenRevoked:                    typedWebhook[TokenRevoked],
	EventTypeVoucherCreated:                  typedWebhook[VoucherCreated],
	EventTypeVoucherChanged:                  typedWebhook[VoucherChanged],
	EventTypeVoucherDeleted:                  typedWebhook[VoucherDeleted],
	EventTypeVoucherStatusChanged:            typedWebhook[VoucherStatusChanged],
}

func typedWebhook[T ~struct{ Payload WebhookPayload }](received WebhookReceived) any {
	return T(received)
}

type webhookReceiver struct {
	key            *rsa.PublicKey
	organizationID string
}

func newWebhookReceiver(cfg Config) (webhookReceiver, error) {
	data := webhookPublicKey
	if cfg.WebhookPublicKeyPath != "" {
		var err error
		data, err = os.ReadFile(cfg.WebhookPublicKeyPath)
		if err != nil {
			return webhookReceiver{}, fmt.Errorf("read webhook public key: %w", err)
		}
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return webhookReceiver{}, fmt.Errorf("webhook public key is not PEM")
	}
	var key *rsa.PublicKey
	if block.Type == "RSA PUBLIC KEY" {
		var err error
		key, err = x509.ParsePKCS1PublicKey(block.Bytes)
		if err != nil {
			return webhookReceiver{}, fmt.Errorf("parse webhook public key: %w", err)
		}
	} else {
		parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return webhookReceiver{}, fmt.Errorf("parse webhook public key: %w", err)
		}
		key, _ = parsed.(*rsa.PublicKey)
	}
	if key == nil {
		return webhookReceiver{}, fmt.Errorf("webhook public key must use RSA")
	}
	return webhookReceiver{key: key, organizationID: cfg.WebhookOrganizationID}, nil
}

func (w webhookReceiver) ServeHTTP(response http.ResponseWriter, r *http.Request) {
	headers := r.Header.Values("X-Lxo-Signature")
	if len(headers) != 1 {
		http.Error(response, "Invalid webhook signature", http.StatusUnauthorized)
		return
	}
	signature, err := base64.StdEncoding.Strict().DecodeString(headers[0])
	if err != nil || len(signature) != w.key.Size() || base64.StdEncoding.EncodeToString(signature) != headers[0] {
		http.Error(response, "Invalid webhook signature", http.StatusUnauthorized)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(response, "Unable to read webhook body", http.StatusBadRequest)
		return
	}
	hash := sha512.Sum512(compactWebhook(body))
	if err := rsa.VerifyPKCS1v15(w.key, crypto.SHA512, hash[:], signature); err != nil {
		http.Error(response, "Invalid webhook signature", http.StatusUnauthorized)
		return
	}
	payload, err := FromJSON[WebhookPayload](body)
	if err != nil {
		http.Error(response, "Invalid webhook payload", http.StatusBadRequest)
		return
	}
	if w.organizationID != "" && w.organizationID != payload.OrganizationID {
		http.Error(response, "Unexpected webhook organization", http.StatusForbidden)
		return
	}
	if err := dispatchWebhook(r, payload); err != nil {
		laravel.Report(r.Context(), err)
		http.Error(response, "Unable to dispatch webhook", http.StatusInternalServerError)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

func dispatchWebhook(r *http.Request, payload WebhookPayload) error {
	ctx := r.Context()
	received := WebhookReceived{Payload: payload}
	if err := event.Dispatch(ctx, received); err != nil {
		return err
	}
	if typed, ok := webhookEvents[EventType(payload.EventType)]; ok {
		return event.Dispatch(ctx, typed(received))
	}
	return nil
}

// compactWebhook removes the four JSON whitespace bytes outside strings.
// It leaves escape sequences, UTF-8 bytes and field order intact.
func compactWebhook(body []byte) []byte {
	compact := make([]byte, 0, len(body))
	var inside, escaped bool
	for _, b := range body {
		if inside {
			switch {
			case escaped:
				escaped = false
			case b == '\\':
				escaped = true
			case b == '"':
				inside = false
			}
		} else {
			switch b {
			case ' ', '\t', '\r', '\n':
				continue
			case '"':
				inside = true
			}
		}
		compact = append(compact, b)
	}
	return compact
}
