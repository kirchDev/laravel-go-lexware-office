package lexwareoffice_test

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"

	"github.com/kirchDev/laravel-go-lexware-office"
)

const webhookPath = "/webhooks/lexware-office"

func enableWebhooks(cfg *lexwareoffice.Config) { cfg.WebhookEnabled = true }

func sendWebhook(app *laraveltest.Client, path string, body []byte, signature string, status int) {
	app.WithHeader("X-Lxo-Signature", signature).PostBody(path, "application/json", body).AssertStatus(status)
}

func officialWebhook(t *testing.T) ([]byte, string) {
	t.Helper()
	return fixture(t, "webhook-signed.json"), strings.Join(strings.Fields(string(fixture(t, "webhook-signature.txt"))), "")
}

func TestWebhookRoutesAreOptionalAndProbeIsUnsigned(t *testing.T) {
	disabled := boot(t)
	disabled.Head(webhookPath).AssertStatus(http.StatusNotFound)
	sendWebhook(disabled, webhookPath, []byte("{}"), "", http.StatusNotFound)

	enabled := boot(t, enableWebhooks)
	events := eventtest.New(enabled)
	enabled.Head(webhookPath).AssertStatus(http.StatusNoContent)
	events.AssertNothingDispatched()
}

func TestVerifiesOfficialSignatureWithBundledKey(t *testing.T) {
	app := boot(t, enableWebhooks)
	events := eventtest.New(app)
	payload, signature := officialWebhook(t)
	want, err := lexwareoffice.FromJSON[lexwareoffice.WebhookPayload](payload)
	must(t, want, err)
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, payload, "", "\t"); err != nil {
		t.Fatal(err)
	}
	for _, body := range [][]byte{payload, pretty.Bytes()} {
		sendWebhook(app, webhookPath, body, signature, http.StatusNoContent)
	}
	dispatched := events.Dispatched[any]()
	if len(dispatched) != 4 {
		t.Fatalf("events = %+v", dispatched)
	}
	for i := 0; i < len(dispatched); i += 2 {
		if dispatched[i] != (lexwareoffice.WebhookReceived{Payload: want}) ||
			dispatched[i+1] != (lexwareoffice.ContactCreated{Payload: want}) {
			t.Errorf("generic and typed deliveries = %+v", dispatched[i:i+2])
		}
	}
}

func TestWebhookRejectionsNeverDispatch(t *testing.T) {
	app := boot(t, enableWebhooks)
	events := eventtest.New(app)
	body, signature := officialWebhook(t)
	for _, tc := range []struct {
		body      []byte
		signature string
	}{
		{body, ""},
		{body, "not-valid!"},
		{body, signature + "="},
		{fixture(t, "webhook-contact.json"), signature},
		{[]byte("{ malformed"), ""},
	} {
		sendWebhook(app, webhookPath, tc.body, tc.signature, http.StatusUnauthorized)
	}
	events.AssertNothingDispatched()

	tenant := boot(t, enableWebhooks, func(cfg *lexwareoffice.Config) { cfg.WebhookOrganizationID = "another-org" })
	tenantEvents := eventtest.New(tenant)
	sendWebhook(tenant, webhookPath, body, signature, http.StatusForbidden)
	tenantEvents.AssertNothingDispatched()
}

func TestWebhookOverridePreservesUnknownEventAndOriginalJSON(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	privateKey := must(t, key, err)
	encoded, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	publicKey := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: must(t, encoded, err)})
	path := filepath.Join(t.TempDir(), "public.pem")
	if err := os.WriteFile(path, publicKey, 0o600); err != nil {
		t.Fatal(err)
	}
	const customWebhook = "/hooks/lexware"
	app := boot(t, enableWebhooks, func(cfg *lexwareoffice.Config) {
		cfg.WebhookPublicKeyPath = path
		cfg.WebhookPath = customWebhook
		cfg.WebhookOrganizationID = "tenant"
	})
	eventFake := eventtest.New(app)
	app.Head(webhookPath).AssertStatus(http.StatusNotFound)
	app.Head(customWebhook).AssertStatus(http.StatusNoContent)
	for _, body := range [][]byte{[]byte(`{malformed}`), []byte(`{"organizationId":"other"}`), []byte(`[]`)} {
		sendWebhook(app, customWebhook, body, signWebhook(t, privateKey, body), http.StatusBadRequest)
	}
	eventFake.AssertNothingDispatched()

	const eventName = "future.évent"
	original := []byte(`{"resourceId":"one \"two\" \\ three  four","eventType":"future.évent","organizationId":"tenant","eventDate":"2026-07-26T14:00:00.123400+02:00","unknown":"\u0061"}`)
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, original, "", "  "); err != nil {
		t.Fatal(err)
	}
	sig := signWebhook(t, privateKey, original)
	sendWebhook(app, customWebhook, pretty.Bytes(), sig, http.StatusNoContent)
	sendWebhook(app, customWebhook, bytes.ReplaceAll(original, []byte("three  four"), []byte("three four")), sig, http.StatusUnauthorized)
	want := lexwareoffice.WebhookReceived{Payload: lexwareoffice.WebhookPayload{
		OrganizationID: "tenant", EventType: eventName, ResourceID: "one \"two\" \\ three  four", EventDate: "2026-07-26T14:00:00.123400+02:00",
	}}
	if got := eventFake.Dispatched[any](); !reflect.DeepEqual(got, []any{want}) {
		t.Errorf("unknown event dispatch = %+v, want only %+v", got, want)
	}
}

func signWebhook(t *testing.T, key *rsa.PrivateKey, compact []byte) string {
	t.Helper()
	hash := sha512.Sum512(compact)
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA512, hash[:])
	return base64.StdEncoding.EncodeToString(must(t, signature, err))
}

func TestWebhookRequiresOneCanonicalStandardBase64Header(t *testing.T) {
	app := boot(t, enableWebhooks)
	events := eventtest.New(app)
	payload, signature := officialWebhook(t)
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	i := len(signature) - 2
	char := strings.IndexByte(alphabet, signature[i])
	badPadBits := signature[:i] + string(alphabet[char|1]) + "="
	for _, headers := range [][]string{
		{strings.TrimRight(signature, "=")},
		{badPadBits},
		{strings.NewReplacer("+", "-", "/", "_").Replace(signature)},
		{signature[:20] + "\n" + signature[20:]},
		{signature + " "},
		{signature, signature},
		{signature, ""},
	} {
		req, err := http.NewRequest(http.MethodPost, webhookPath, bytes.NewReader(payload))
		request := must(t, req, err)
		request.Header.Set("Content-Type", "application/json")
		for _, header := range headers {
			request.Header.Add("X-Lxo-Signature", header)
		}
		app.Do(request).AssertStatus(http.StatusUnauthorized)
	}
	events.AssertNothingDispatched()
}

func TestWebhookBlankOptionalSettingsUseDefaults(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{lexwareoffice.New()}},
		laraveltest.Env(map[string]string{
			"LEXWARE_OFFICE_WEBHOOK_ENABLED":         "YeS",
			"LEXWARE_OFFICE_WEBHOOK_ORGANIZATION_ID": "'  '",
			"LEXWARE_OFFICE_WEBHOOK_PUBLIC_KEY_PATH": "'  '",
			"LEXWARE_OFFICE_WEBHOOK_PATH":            "'  '",
		}))
	events := eventtest.New(app)
	body, signature := officialWebhook(t)
	sendWebhook(app, webhookPath, body, signature, http.StatusNoContent)
	events.AssertDispatchedTimes[lexwareoffice.ContactCreated](1)
}

func TestWebhookRejectsNonRSAPublicKeyAtStartup(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	encoded, err := x509.MarshalPKIXPublicKey(&must(t, key, err).PublicKey)
	path := filepath.Join(t.TempDir(), "public.pem")
	data := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: must(t, encoded, err)})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"LEXWARE_OFFICE_WEBHOOK_ENABLED":         "true",
			"LEXWARE_OFFICE_WEBHOOK_PUBLIC_KEY_PATH": path,
		}),
		Packages: []laravel.Package{lexwareoffice.New()},
	})
	if err == nil {
		must(t, struct{}{}, app.Close())
		t.Fatal("booted with a non-RSA webhook key")
	}
	if !strings.Contains(err.Error(), "must use RSA") {
		t.Errorf("wrong error for non-RSA webhook key: %v", err)
	}
}
