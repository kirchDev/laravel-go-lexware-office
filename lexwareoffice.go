// Lexware Office (formerly lexoffice) API client for Laravel for Go: typed resources, rate limiting, retries, and verified webhooks.
//
// Install the package with New in laravel.Options.Packages. From retrieves the
// client from a Laravel handler, job, or command context.
package lexwareoffice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// Config contains the Lexware Office settings. Timeout and RetryDelayMS
// use seconds and milliseconds respectively.
type Config struct {
	APIKey                string `json:"-"`
	BaseURL               string
	Timeout               int
	CacheStore            string
	RequestsPerSecond     int
	MaxRetries            int
	RetryDelayMS          int
	RetryWrites           bool
	WebhookEnabled        bool
	WebhookPath           string
	WebhookPublicKeyPath  string
	WebhookOrganizationID string
}

// diagnosticConfig keeps the settings visible without applying Config's
// formatting methods recursively.
type diagnosticConfig Config

func (c Config) diagnostic() diagnosticConfig {
	c.APIKey = "<redacted>"
	return diagnosticConfig(c)
}

func (c Config) String() string { return fmt.Sprintf("%+v", c.diagnostic()) }

func (c Config) GoString() string { return fmt.Sprintf("%#v", c.diagnostic()) }

func (c Config) LogValue() slog.Value { return slog.AnyValue(c.diagnostic()) }

// Client exposes the Lexware Office resource groups. Install it with
// laravel.Options.Packages and obtain it with From.
type Client struct {
	Contacts            Contacts
	Articles            Articles
	Invoices            Invoices
	Quotations          Quotations
	CreditNotes         CreditNotes
	OrderConfirmations  OrderConfirmations
	DeliveryNotes       DeliveryNotes
	Dunnings            Dunnings
	DownPaymentInvoices DownPaymentInvoices
	RecurringTemplates  RecurringTemplates
	Voucherlist         Voucherlist
	Vouchers            Vouchers
	Payments            Payments
	Files               Files
	Profile             Profiles
	Countries           ReferenceList[Country]
	PaymentConditions   ReferenceList[PaymentCondition]
	PostingCategories   ReferenceList[PostingCategory]
	PrintLayouts        ReferenceList[PrintLayout]
	EventSubscriptions  EventSubscriptions

	configure []func(*Config)
	settings  Config
}

// New returns the Laravel package. Configuration callbacks override the environment.
func New(configure ...func(*Config)) *Client {
	return &Client{configure: configure}
}

// From returns the client registered with the application carried by ctx.
func From(ctx context.Context) *Client {
	return laravel.ServicesOf[*Client](ctx)
}

// Config returns a copy of the active settings with BaseURL as configured.
func (c *Client) Config() Config { return c.settings }

func (c Client) String() string { return fmt.Sprintf("lexwareoffice.Client{Config: %v}", c.settings) }

func (c Client) GoString() string {
	return fmt.Sprintf("lexwareoffice.Client{Config: %#v}", c.settings)
}

func (c Client) LogValue() slog.Value { return slog.GroupValue(slog.Any("config", c.settings)) }

// Register installs the client service and, when enabled, the webhook receiver.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	settings := Config{
		APIKey:                optionalEnv(env, "LEXWARE_OFFICE_API_KEY", ""),
		BaseURL:               optionalEnv(env, "LEXWARE_OFFICE_BASE_URL", "https://api.lexware.io"),
		Timeout:               intSetting(env, "LEXWARE_OFFICE_TIMEOUT", 30, 1),
		CacheStore:            optionalEnv(env, "LEXWARE_OFFICE_CACHE_STORE", ""),
		RequestsPerSecond:     intSetting(env, "LEXWARE_OFFICE_REQUESTS_PER_SECOND", 2, 0),
		MaxRetries:            intSetting(env, "LEXWARE_OFFICE_MAX_RETRIES", 3, 0),
		RetryDelayMS:          intSetting(env, "LEXWARE_OFFICE_RETRY_DELAY_MS", 500, 0),
		RetryWrites:           env.Value("LEXWARE_OFFICE_RETRY_WRITES", false, parseFlag),
		WebhookEnabled:        env.Value("LEXWARE_OFFICE_WEBHOOK_ENABLED", false, parseFlag),
		WebhookPath:           optionalEnv(env, "LEXWARE_OFFICE_WEBHOOK_PATH", "webhooks/lexware-office"),
		WebhookPublicKeyPath:  optionalEnv(env, "LEXWARE_OFFICE_WEBHOOK_PUBLIC_KEY_PATH", ""),
		WebhookOrganizationID: optionalEnv(env, "LEXWARE_OFFICE_WEBHOOK_ORGANIZATION_ID", ""),
	}
	for _, change := range c.configure {
		change(&settings)
	}
	gateway, err := gatewayURL(settings.BaseURL)
	if err != nil {
		return err
	}
	if !validInteger(settings.Timeout, 1) || !validInteger(settings.RequestsPerSecond, 0) ||
		!validInteger(settings.MaxRetries, 0) || !validInteger(settings.RetryDelayMS, 0) {
		return fmt.Errorf("lexwareoffice: timeout must be positive and other numeric settings nonnegative, with a maximum of 2147483647")
	}

	store := settings.CacheStore
	if store == "" {
		store = app.Config().Cache.Store
	}
	httpTransport := &transport{config: settings, gateway: gateway, cacheStore: store}
	c.Contacts = Contacts{httpTransport}
	c.Articles = Articles{httpTransport}
	c.Invoices = Invoices{salesVouchers[Invoice]{httpTransport, "invoices"}}
	c.Quotations = Quotations{salesVouchers[Quotation]{httpTransport, "quotations"}}
	c.CreditNotes = CreditNotes{salesVouchers[CreditNote]{httpTransport, "credit-notes"}}
	c.OrderConfirmations = OrderConfirmations{salesVouchers[OrderConfirmation]{httpTransport, "order-confirmations"}}
	c.DeliveryNotes = DeliveryNotes{salesVouchers[DeliveryNote]{httpTransport, "delivery-notes"}}
	c.Dunnings = Dunnings{salesVouchers[Dunning]{httpTransport, "dunnings"}}
	c.DownPaymentInvoices = DownPaymentInvoices{salesVouchers[DownPaymentInvoice]{httpTransport, "down-payment-invoices"}}
	c.RecurringTemplates = RecurringTemplates{httpTransport}
	c.Voucherlist = Voucherlist{httpTransport}
	c.Vouchers = Vouchers{httpTransport}
	c.Payments = Payments{httpTransport}
	c.Files = Files{httpTransport}
	c.Profile = Profiles{httpTransport}
	c.Countries = ReferenceList[Country]{httpTransport, "countries"}
	c.PaymentConditions = ReferenceList[PaymentCondition]{httpTransport, "payment-conditions"}
	c.PostingCategories = ReferenceList[PostingCategory]{httpTransport, "posting-categories"}
	c.PrintLayouts = ReferenceList[PrintLayout]{httpTransport, "print-layouts"}
	c.EventSubscriptions = EventSubscriptions{httpTransport}
	c.settings = settings

	if settings.WebhookEnabled {
		receiver, err := newWebhookReceiver(settings)
		if err != nil {
			return err
		}
		app.Bare(func(router *routing.Router, _ *config.Config) {
			path := "/" + strings.Trim(settings.WebhookPath, "/")
			router.Handle("HEAD "+path, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			// A standard handler reads the original body before Laravel parses it.
			router.Handle("POST "+path, receiver).Name("lexware-office.webhook")
		})
	}
	app.Services(c)
	return nil
}

func optionalEnv(env *config.Env, name, fallback string) string {
	value := env.String(name, fallback)
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func intSetting(env *config.Env, name string, fallback, minimum int) int {
	return env.Value(name, fallback, func(value string) (int, error) {
		value = strings.TrimSpace(value)
		if value == "" {
			return fallback, nil
		}
		number, err := strconv.ParseUint(value, 10, 31)
		if err != nil || !validInteger(int(number), minimum) {
			return 0, fmt.Errorf("must be an integer from %d to 2147483647", minimum)
		}
		return int(number), nil
	})
}

func validInteger(value, minimum int) bool {
	return value >= minimum && value <= 2_147_483_647
}

func parseFlag(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "on", "yes", "1":
		return true, nil
	case "", "false", "off", "no", "0":
		return false, nil
	default:
		return false, errors.New("must be true/false, on/off, yes/no or 1/0")
	}
}

func validURLPort(u *url.URL) bool {
	port := u.Port()
	if port == "" {
		return !strings.HasSuffix(u.Host, ":")
	}
	number, err := strconv.ParseUint(port, 10, 16)
	return err == nil && number > 0
}

func gatewayURL(base string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
		!validURLPort(u) || u.User != nil || u.ForceQuery || u.RawQuery != "" || strings.Contains(base, "#") {
		return "", fmt.Errorf("lexwareoffice: base URL must be an absolute HTTP or HTTPS URL without credentials, query or fragment")
	}
	clean := strings.TrimRight(u.String(), "/")
	if !strings.HasSuffix(strings.TrimRight(u.EscapedPath(), "/"), "/v1") {
		clean += "/v1"
	}
	return clean + "/", nil
}
