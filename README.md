<div align="center">

# 📦 laravel-go-lexware-office

**Lexware Office (formerly lexoffice) API client for Laravel for Go: typed resources, rate limiting, retries, and verified webhooks.**

[![Go Reference](https://pkg.go.dev/badge/github.com/kirchDev/laravel-go-lexware-office.svg)](https://pkg.go.dev/github.com/kirchDev/laravel-go-lexware-office)
[![Release](https://img.shields.io/github/v/release/kirchDev/laravel-go-lexware-office?style=flat-square&color=4f46e5)](https://github.com/kirchDev/laravel-go-lexware-office/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/kirchDev/laravel-go-lexware-office/ci.yml?branch=main&style=flat-square&label=tests)](https://github.com/kirchDev/laravel-go-lexware-office/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/kirchDev/laravel-go-lexware-office?style=flat-square&color=8993be)](go.mod)
[![License: MIT](https://img.shields.io/github/license/kirchDev/laravel-go-lexware-office?style=flat-square&color=10b981)](LICENSE)

</div>

---

```go
invoice, err := lexwareoffice.From(ctx).Invoices.Get(ctx, invoiceID)
```

Read the exact invoice total from `invoice.TotalPrice.TotalGrossAmount` when present.

## 📦 Installation

Requires Go 1.27 or later and Laravel for Go.

```bash
go get github.com/kirchDev/laravel-go-lexware-office
```

Add the package in `bootstrap/app.go`.

```go
import (
	"github.com/kirchDev/laravel-go-lexware-office"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{lexwareoffice.New()},
	}
}
```

Set `LEXWARE_OFFICE_API_KEY` to the API key for your organization. [Create a Lexware API key](https://app.lexware.de/addons/public-api)

## 🚀 Quick start

Create a customer, then retrieve the contact by the ID in the action result. Here `ctx` is the context from your Laravel handler, command, or job.

```go
contacts := lexwareoffice.From(ctx).Contacts
result, err := contacts.Create(ctx, lexwareoffice.Contact{
	Roles:   lexwareoffice.ContactRoles{Customer: &lexwareoffice.ContactRole{}},
	Version: new(0),
	Person:  &lexwareoffice.Person{LastName: "Musterfrau", FirstName: new("Inge")},
})
if err != nil {
	return err
}

customer, err := contacts.Get(ctx, result.ID)
if err != nil {
	return err
}

matches, err := contacts.List(ctx, lexwareoffice.ContactListOptions{
	Name: new(customer.Person.LastName), Customer: new(true),
})
if err != nil {
	return err
}
for contact, err := range matches {
	if err != nil {
		return err
	}
	if contact.ID != nil {
		fmt.Println(*contact.ID)
	}
}
```

## ✨ Features

- **🧾 Sales documents** — Create draft or finalized invoices, quotations, order confirmations, delivery notes and credit notes, and dunnings for an invoice. Read down payment invoices and recurring templates. Download the PDF or supported e-invoice representation.
- **📚 Bookkeeping** — Create and update vouchers, attach receipts, search the voucherlist and read payments. [Bookkeeping guide](docs/1.guides/3.bookkeeping.md)
- **🗂️ Reference data** — Read the profile, countries, posting categories, payment conditions and print layouts.
- **📎 Files** — Upload voucher bytes as multipart data. Read the file ID and voucher ID from the accepted upload.
- **🔢 Exact decimals** — Use `lexwareoffice.Decimal("19.9900")` for amounts, tax rates and quantities. The client preserves their precision when reading and writes unquoted JSON numbers.
- **⏱️ Shared rate limiting** — Workers sharing a cache count requests per API key and wall-clock second. Adjacent windows can admit up to twice the configured rate across their boundary. The client retries upstream throttling and temporary read failures within its retry budget.
- **📡 Webhooks** — Register subscriptions and listen for signed events such as `InvoiceStatusChanged`. [Webhook setup](docs/1.guides/1.receive-webhooks.md)

## ⚙️ Configuration

The default gateway is `https://api.lexware.io`. Set `LEXWARE_OFFICE_CACHE_STORE` to a shared cache with atomic add-if-absent and increment. Workers using the same API key must share the cache, rate, and clock. For application overrides, pass a function to `lexwareoffice.New` that updates `*lexwareoffice.Config`. [Configuration settings](lexwareoffice.go)

Pacing checks the remaining timeout before each cache operation and preserves the counter's two-second expiry. When the counter expires or the wall-clock second changes between operations, pacing retries the current window within the original timeout.

Laravel for Go treats the environment literals `null`, `(null)`, `empty`, and `(empty)` as unset, so the package applies the setting’s default.

## 🤝 Contributing

Target `dev` and run the full gate locally. HTTP tests use the framework fake with shared fixtures and the official signed webhook example. [Development setup](CONTRIBUTING.md)

## 🛣️ Versioning

Releases follow [Semantic Versioning](https://semver.org/) through [bumpthis](https://github.com/kirchDev/bumpthis). Changes are recorded in the [changelog](CHANGELOG.md).

## 📄 License

[MIT](LICENSE) © [Titus Kirch](https://github.com/TitusKirch/) / [IT-Dienstleistungen Titus Kirch](https://kirch.dev)
