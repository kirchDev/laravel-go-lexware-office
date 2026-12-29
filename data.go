package lexwareoffice

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
)

// ActionResult identifies the record returned by a successful write.
type ActionResult struct {
	ID          string `json:"id"`
	ResourceURI string `json:"resourceUri"`
	CreatedDate string `json:"createdDate"`
	UpdatedDate string `json:"updatedDate"`
	Version     int    `json:"version"`
}

type UploadResult struct {
	ID        string `json:"id"`
	VoucherID string `json:"voucherId"`
}

type EventSubscription struct {
	SubscriptionID string    `json:"subscriptionId"`
	OrganizationID string    `json:"organizationId"`
	CreatedDate    string    `json:"createdDate"`
	EventType      EventType `json:"eventType"`
	CallbackURL    string    `json:"callbackUrl"`
}

type WebhookPayload struct {
	OrganizationID string `json:"organizationId"`
	EventType      string `json:"eventType"`
	ResourceID     string `json:"resourceId"`
	EventDate      string `json:"eventDate"`
}

type TaxAmount struct {
	TaxRatePercentage Decimal `json:"taxRatePercentage"`
	TaxAmount         Decimal `json:"taxAmount"`
	NetAmount         Decimal `json:"netAmount"`
}

type DownPaymentDeduction struct {
	ID                  string   `json:"id"`
	VoucherType         *string  `json:"voucherType,omitzero"`
	Title               *string  `json:"title,omitzero"`
	VoucherNumber       *string  `json:"voucherNumber,omitzero"`
	VoucherDate         *string  `json:"voucherDate,omitzero"`
	ReceivedGrossAmount *Decimal `json:"receivedGrossAmount,omitzero"`
	ReceivedNetAmount   *Decimal `json:"receivedNetAmount,omitzero"`
	ReceivedTaxAmount   *Decimal `json:"receivedTaxAmount,omitzero"`
	TaxRatePercentage   *Decimal `json:"taxRatePercentage,omitzero"`
}

type RelatedVoucher struct {
	ID            string  `json:"id"`
	VoucherNumber *string `json:"voucherNumber,omitzero"`
	VoucherType   *string `json:"voucherType,omitzero"`
}

// DownloadedFile holds the original bytes and headers of a binary response.
type DownloadedFile struct {
	Contents           []byte
	ContentType        string
	ContentDisposition string
}

type Contact struct {
	Roles          ContactRoles      `json:"roles"`
	Version        *int              `json:"version" lexware:"required"`
	ID             *string           `json:"id,omitzero" lexware:"readonly"`
	OrganizationID *string           `json:"organizationId,omitzero" lexware:"readonly"`
	Company        *Company          `json:"company,omitzero"`
	Person         *Person           `json:"person,omitzero"`
	Addresses      *ContactAddresses `json:"addresses,omitzero"`
	XRechnung      *XRechnung        `json:"xRechnung,omitzero"`
	EmailAddresses *EmailAddresses   `json:"emailAddresses,omitzero"`
	PhoneNumbers   *PhoneNumbers     `json:"phoneNumbers,omitzero"`
	Note           *string           `json:"note,omitzero"`
	Archived       *bool             `json:"archived,omitzero" lexware:"readonly"`
}

type ContactRoles struct {
	Customer *ContactRole `json:"customer,omitzero"`
	Vendor   *ContactRole `json:"vendor,omitzero"`
}

type ContactRole struct {
	Number *int `json:"number,omitzero" lexware:"readonly"`
}

type Person struct {
	LastName   string  `json:"lastName"`
	FirstName  *string `json:"firstName,omitzero"`
	Salutation *string `json:"salutation,omitzero"`
}

type Company struct {
	Name                 string          `json:"name"`
	TaxNumber            *string         `json:"taxNumber,omitzero"`
	VATRegistrationID    *string         `json:"vatRegistrationId,omitzero"`
	AllowTaxFreeInvoices *bool           `json:"allowTaxFreeInvoices,omitzero"`
	ContactPersons       []ContactPerson `json:"contactPersons,omitzero"`
}

type ContactPerson struct {
	LastName     string  `json:"lastName"`
	Salutation   *string `json:"salutation,omitzero"`
	FirstName    *string `json:"firstName,omitzero"`
	Primary      *bool   `json:"primary,omitzero"`
	EmailAddress *string `json:"emailAddress,omitzero"`
	PhoneNumber  *string `json:"phoneNumber,omitzero"`
}

type ContactAddresses struct {
	Billing  []Address `json:"billing,omitzero"`
	Shipping []Address `json:"shipping,omitzero"`
}

type Address struct {
	Name          *string `json:"name,omitzero"`
	ContactID     *string `json:"contactId,omitzero"`
	Supplement    *string `json:"supplement,omitzero"`
	Street        *string `json:"street,omitzero"`
	ZIP           *string `json:"zip,omitzero"`
	City          *string `json:"city,omitzero"`
	CountryCode   *string `json:"countryCode,omitzero"`
	ContactPerson *string `json:"contactPerson,omitzero" lexware:"readonly"`
}

type XRechnung struct {
	BuyerReference         *string `json:"buyerReference,omitzero"`
	VendorNumberAtCustomer *string `json:"vendorNumberAtCustomer,omitzero"`
}

type EmailAddresses struct {
	Business []string `json:"business,omitzero"`
	Office   []string `json:"office,omitzero"`
	Private  []string `json:"private,omitzero"`
	Other    []string `json:"other,omitzero"`
}

type PhoneNumbers struct {
	Business []string `json:"business,omitzero"`
	Office   []string `json:"office,omitzero"`
	Mobile   []string `json:"mobile,omitzero"`
	Private  []string `json:"private,omitzero"`
	Fax      []string `json:"fax,omitzero"`
	Other    []string `json:"other,omitzero"`
}

type Article struct {
	Title          string       `json:"title"`
	Type           ArticleType  `json:"type"`
	UnitName       string       `json:"unitName"`
	Price          ArticlePrice `json:"price"`
	Version        *int         `json:"version,omitzero"`
	ID             *string      `json:"id,omitzero" lexware:"readonly"`
	OrganizationID *string      `json:"organizationId,omitzero" lexware:"readonly"`
	CreatedDate    *string      `json:"createdDate,omitzero" lexware:"readonly"`
	UpdatedDate    *string      `json:"updatedDate,omitzero" lexware:"readonly"`
	Archived       *bool        `json:"archived,omitzero" lexware:"readonly"`
	Description    *string      `json:"description,omitzero"`
	ArticleNumber  *string      `json:"articleNumber,omitzero"`
	GTIN           *string      `json:"gtin,omitzero"`
	Note           *string      `json:"note,omitzero"`
}

type ArticlePrice struct {
	LeadingPrice LeadingPrice `json:"leadingPrice"`
	TaxRate      Decimal      `json:"taxRate"`
	NetPrice     *Decimal     `json:"netPrice,omitzero"`
	GrossPrice   *Decimal     `json:"grossPrice,omitzero"`
}

type LineItem struct {
	Type               LineItemType `json:"type"`
	Name               *string      `json:"name,omitzero"`
	Description        *string      `json:"description,omitzero"`
	ID                 *string      `json:"id,omitzero"`
	Quantity           *Decimal     `json:"quantity,omitzero"`
	UnitName           *string      `json:"unitName,omitzero"`
	UnitPrice          *UnitPrice   `json:"unitPrice,omitzero"`
	DiscountPercentage *Decimal     `json:"discountPercentage,omitzero"`
	LineItemAmount     *Decimal     `json:"lineItemAmount,omitzero" lexware:"readonly"`
	SubItems           []LineItem   `json:"subItems,omitzero"`
	Optional           *bool        `json:"optional,omitzero"`
	Alternative        *bool        `json:"alternative,omitzero"`
}

type UnitPrice struct {
	Currency          string   `json:"currency"`
	NetAmount         *Decimal `json:"netAmount,omitzero"`
	GrossAmount       *Decimal `json:"grossAmount,omitzero"`
	TaxRatePercentage *Decimal `json:"taxRatePercentage,omitzero"`
}

type TotalPrice struct {
	Currency                string   `json:"currency"`
	TotalNetAmount          *Decimal `json:"totalNetAmount,omitzero" lexware:"readonly"`
	TotalGrossAmount        *Decimal `json:"totalGrossAmount,omitzero" lexware:"readonly"`
	TotalTaxAmount          *Decimal `json:"totalTaxAmount,omitzero" lexware:"readonly"`
	TotalDiscountAbsolute   *Decimal `json:"totalDiscountAbsolute,omitzero"`
	TotalDiscountPercentage *Decimal `json:"totalDiscountPercentage,omitzero"`
}

type TaxConditions struct {
	TaxType     TaxType     `json:"taxType"`
	TaxSubType  *TaxSubType `json:"taxSubType,omitzero"`
	TaxTypeNote *string     `json:"taxTypeNote,omitzero"`
}

type PaymentConditions struct {
	PaymentTermLabel          *string                    `json:"paymentTermLabel,omitzero"`
	PaymentTermLabelTemplate  *string                    `json:"paymentTermLabelTemplate,omitzero" lexware:"readonly"`
	PaymentTermDuration       *int                       `json:"paymentTermDuration,omitzero"`
	PaymentDiscountConditions *PaymentDiscountConditions `json:"paymentDiscountConditions,omitzero"`
}

type PaymentDiscountConditions struct {
	DiscountPercentage *Decimal `json:"discountPercentage,omitzero"`
	DiscountRange      *int     `json:"discountRange,omitzero"`
}

type ShippingConditions struct {
	ShippingType    ShippingType `json:"shippingType"`
	ShippingDate    *string      `json:"shippingDate,omitzero"`
	ShippingEndDate *string      `json:"shippingEndDate,omitzero"`
}

type SubscriptionInput struct {
	EventType   EventType `json:"eventType"`
	CallbackURL string    `json:"callbackUrl"`
}

// SalesVoucher holds the fields common to invoices, quotations, credit notes
// and order confirmations.
type SalesVoucher struct {
	VoucherDate               string                     `json:"voucherDate"`
	Address                   Address                    `json:"address"`
	LineItems                 []LineItem                 `json:"lineItems" lexware:"required"`
	TotalPrice                TotalPrice                 `json:"totalPrice"`
	TaxConditions             TaxConditions              `json:"taxConditions"`
	ID                        *string                    `json:"id,omitzero" lexware:"readonly"`
	OrganizationID            *string                    `json:"organizationId,omitzero" lexware:"readonly"`
	CreatedDate               *string                    `json:"createdDate,omitzero" lexware:"readonly"`
	UpdatedDate               *string                    `json:"updatedDate,omitzero" lexware:"readonly"`
	Version                   *int                       `json:"version,omitzero" lexware:"readonly"`
	Language                  *string                    `json:"language,omitzero"`
	Archived                  *bool                      `json:"archived,omitzero" lexware:"readonly"`
	VoucherStatus             *VoucherStatus             `json:"voucherStatus,omitzero" lexware:"readonly"`
	VoucherNumber             *string                    `json:"voucherNumber,omitzero" lexware:"readonly"`
	ElectronicDocumentProfile *ElectronicDocumentProfile `json:"electronicDocumentProfile,omitzero" lexware:"readonly"`
	TaxAmounts                []TaxAmount                `json:"taxAmounts,omitzero" lexware:"readonly"`
	RelatedVouchers           []RelatedVoucher           `json:"relatedVouchers,omitzero" lexware:"readonly"`
	PrintLayoutID             *string                    `json:"printLayoutId,omitzero"`
	Title                     *string                    `json:"title,omitzero"`
	Introduction              *string                    `json:"introduction,omitzero"`
	Remark                    *string                    `json:"remark,omitzero"`
}

type Invoice struct {
	SalesVoucher
	DueDate               *string                `json:"dueDate,omitzero" lexware:"readonly"`
	XRechnung             *XRechnung             `json:"xRechnung,omitzero"`
	PaymentConditions     *PaymentConditions     `json:"paymentConditions,omitzero"`
	ShippingConditions    ShippingConditions     `json:"shippingConditions"`
	ClosingInvoice        *bool                  `json:"closingInvoice,omitzero" lexware:"readonly"`
	ClaimedGrossAmount    *Decimal               `json:"claimedGrossAmount,omitzero" lexware:"readonly"`
	DownPaymentDeductions []DownPaymentDeduction `json:"downPaymentDeductions,omitzero" lexware:"readonly"`
	RecurringTemplateID   *string                `json:"recurringTemplateId,omitzero" lexware:"readonly"`
}

type Quotation struct {
	SalesVoucher
	ExpirationDate    string             `json:"expirationDate"`
	PaymentConditions *PaymentConditions `json:"paymentConditions,omitzero"`
}

type CreditNote struct{ SalesVoucher }

// OrderConfirmation confirms an order. Lexware creates it as a draft by default.
type OrderConfirmation struct {
	SalesVoucher
	ShippingConditions ShippingConditions `json:"shippingConditions"`
	DeliveryTerms      *string            `json:"deliveryTerms,omitzero"`
	PaymentConditions  *PaymentConditions `json:"paymentConditions,omitzero"`
}

// DeliveryNote has no prices of its own, so it lists its fields without the
// totals in SalesVoucher.
type DeliveryNote struct {
	VoucherDate               string                     `json:"voucherDate"`
	Address                   Address                    `json:"address"`
	LineItems                 []LineItem                 `json:"lineItems" lexware:"required"`
	TaxConditions             TaxConditions              `json:"taxConditions"`
	ID                        *string                    `json:"id,omitzero" lexware:"readonly"`
	OrganizationID            *string                    `json:"organizationId,omitzero" lexware:"readonly"`
	CreatedDate               *string                    `json:"createdDate,omitzero" lexware:"readonly"`
	UpdatedDate               *string                    `json:"updatedDate,omitzero" lexware:"readonly"`
	Version                   *int                       `json:"version,omitzero" lexware:"readonly"`
	Language                  *string                    `json:"language,omitzero"`
	Archived                  *bool                      `json:"archived,omitzero" lexware:"readonly"`
	VoucherStatus             *VoucherStatus             `json:"voucherStatus,omitzero" lexware:"readonly"`
	VoucherNumber             *string                    `json:"voucherNumber,omitzero" lexware:"readonly"`
	ElectronicDocumentProfile *ElectronicDocumentProfile `json:"electronicDocumentProfile,omitzero" lexware:"readonly"`
	RelatedVouchers           []RelatedVoucher           `json:"relatedVouchers,omitzero" lexware:"readonly"`
	PrintLayoutID             *string                    `json:"printLayoutId,omitzero"`
	Title                     *string                    `json:"title,omitzero"`
	Introduction              *string                    `json:"introduction,omitzero"`
	Remark                    *string                    `json:"remark,omitzero"`
	DeliveryTerms             *string                    `json:"deliveryTerms,omitzero"`
	ShippingConditions        *ShippingConditions        `json:"shippingConditions,omitzero"`
}

// Dunning reminds a customer of an unpaid invoice. Lexware gives it no voucher
// number and keeps it a draft.
type Dunning struct {
	VoucherDate               string                     `json:"voucherDate"`
	Address                   Address                    `json:"address"`
	LineItems                 []LineItem                 `json:"lineItems" lexware:"required"`
	TotalPrice                TotalPrice                 `json:"totalPrice"`
	TaxConditions             TaxConditions              `json:"taxConditions"`
	ID                        *string                    `json:"id,omitzero" lexware:"readonly"`
	OrganizationID            *string                    `json:"organizationId,omitzero" lexware:"readonly"`
	CreatedDate               *string                    `json:"createdDate,omitzero" lexware:"readonly"`
	UpdatedDate               *string                    `json:"updatedDate,omitzero" lexware:"readonly"`
	Version                   *int                       `json:"version,omitzero" lexware:"readonly"`
	Language                  *string                    `json:"language,omitzero"`
	Archived                  *bool                      `json:"archived,omitzero" lexware:"readonly"`
	VoucherStatus             *VoucherStatus             `json:"voucherStatus,omitzero" lexware:"readonly"`
	ElectronicDocumentProfile *ElectronicDocumentProfile `json:"electronicDocumentProfile,omitzero" lexware:"readonly"`
	TaxAmounts                []TaxAmount                `json:"taxAmounts,omitzero" lexware:"readonly"`
	RelatedVouchers           []RelatedVoucher           `json:"relatedVouchers,omitzero" lexware:"readonly"`
	PrintLayoutID             *string                    `json:"printLayoutId,omitzero"`
	Title                     *string                    `json:"title,omitzero"`
	Introduction              *string                    `json:"introduction,omitzero"`
	Remark                    *string                    `json:"remark,omitzero"`
	ShippingConditions        *ShippingConditions        `json:"shippingConditions,omitzero"`
}

type DownPaymentInvoice struct {
	ID                        string                     `json:"id"`
	OrganizationID            string                     `json:"organizationId"`
	CreatedDate               string                     `json:"createdDate"`
	UpdatedDate               string                     `json:"updatedDate"`
	Version                   int                        `json:"version"`
	VoucherStatus             VoucherStatus              `json:"voucherStatus"`
	VoucherDate               string                     `json:"voucherDate"`
	Address                   Address                    `json:"address"`
	LineItems                 []LineItem                 `json:"lineItems" lexware:"required"`
	TotalPrice                TotalPrice                 `json:"totalPrice"`
	TaxConditions             TaxConditions              `json:"taxConditions"`
	Language                  *string                    `json:"language,omitzero"`
	Archived                  *bool                      `json:"archived,omitzero"`
	VoucherNumber             *string                    `json:"voucherNumber,omitzero"`
	DueDate                   *string                    `json:"dueDate,omitzero"`
	ElectronicDocumentProfile *ElectronicDocumentProfile `json:"electronicDocumentProfile,omitzero"`
	TaxAmounts                []TaxAmount                `json:"taxAmounts,omitzero"`
	PaymentConditions         *PaymentConditions         `json:"paymentConditions,omitzero"`
	ShippingConditions        *ShippingConditions        `json:"shippingConditions,omitzero"`
	ClosingInvoiceID          *string                    `json:"closingInvoiceId,omitzero"`
	RelatedVouchers           []RelatedVoucher           `json:"relatedVouchers,omitzero"`
	PrintLayoutID             *string                    `json:"printLayoutId,omitzero"`
	Title                     *string                    `json:"title,omitzero"`
	Introduction              *string                    `json:"introduction,omitzero"`
	Remark                    *string                    `json:"remark,omitzero"`
}

// RecurringTemplate creates invoices at an interval. A template from
// RecurringTemplates.List omits line items, tax data, version and language.
type RecurringTemplate struct {
	ID                        string                    `json:"id"`
	OrganizationID            string                    `json:"organizationId"`
	CreatedDate               string                    `json:"createdDate"`
	UpdatedDate               string                    `json:"updatedDate"`
	Address                   Address                   `json:"address"`
	TotalPrice                TotalPrice                `json:"totalPrice"`
	RecurringTemplateSettings RecurringTemplateSettings `json:"recurringTemplateSettings"`
	Version                   *int                      `json:"version,omitzero"`
	Language                  *string                   `json:"language,omitzero"`
	Archived                  *bool                     `json:"archived,omitzero"`
	LineItems                 []LineItem                `json:"lineItems,omitzero"`
	TaxAmounts                []TaxAmount               `json:"taxAmounts,omitzero"`
	TaxConditions             *TaxConditions            `json:"taxConditions,omitzero"`
	PaymentConditions         *PaymentConditions        `json:"paymentConditions,omitzero"`
	Title                     *string                   `json:"title,omitzero"`
	Introduction              *string                   `json:"introduction,omitzero"`
	Remark                    *string                   `json:"remark,omitzero"`
}

type RecurringTemplateSettings struct {
	ID                        string            `json:"id"`
	Finalize                  bool              `json:"finalize"`
	ShippingType              ShippingType      `json:"shippingType"`
	ExecutionInterval         ExecutionInterval `json:"executionInterval"`
	ExecutionStatus           ExecutionStatus   `json:"executionStatus"`
	StartDate                 *string           `json:"startDate,omitzero"`
	EndDate                   *string           `json:"endDate,omitzero"`
	RetroactiveInvoice        *bool             `json:"retroactiveInvoice,omitzero"`
	NextExecutionDate         *string           `json:"nextExecutionDate,omitzero"`
	LastExecutionDate         *string           `json:"lastExecutionDate,omitzero"`
	LastExecutionFailed       *bool             `json:"lastExecutionFailed,omitzero"`
	LastExecutionErrorMessage *string           `json:"lastExecutionErrorMessage,omitzero"`
}

// VoucherlistEntry keeps its type and status as strings because Lexware
// announces new values for both.
type VoucherlistEntry struct {
	ID            string   `json:"id"`
	VoucherType   string   `json:"voucherType"`
	VoucherStatus string   `json:"voucherStatus"`
	VoucherNumber *string  `json:"voucherNumber,omitzero"`
	VoucherDate   *string  `json:"voucherDate,omitzero"`
	CreatedDate   *string  `json:"createdDate,omitzero"`
	UpdatedDate   *string  `json:"updatedDate,omitzero"`
	DueDate       *string  `json:"dueDate,omitzero"`
	ContactID     *string  `json:"contactId,omitzero"`
	ContactName   *string  `json:"contactName,omitzero"`
	TotalAmount   *Decimal `json:"totalAmount,omitzero"`
	OpenAmount    *Decimal `json:"openAmount,omitzero"`
	Currency      *string  `json:"currency,omitzero"`
	Archived      *bool    `json:"archived,omitzero"`
}

// Voucher is a bookkeeping voucher. Write VoucherDate, ShippingDate and DueDate
// as yyyy-MM-dd. Lexware returns date-times.
type Voucher struct {
	Type                 VoucherType    `json:"type"`
	TaxType              TaxType        `json:"taxType"`
	Version              *int           `json:"version,omitzero"`
	ID                   *string        `json:"id,omitzero" lexware:"readonly"`
	OrganizationID       *string        `json:"organizationId,omitzero" lexware:"readonly"`
	VoucherStatus        *VoucherStatus `json:"voucherStatus,omitzero"`
	VoucherNumber        *string        `json:"voucherNumber,omitzero"`
	VoucherDate          *string        `json:"voucherDate,omitzero"`
	ShippingDate         *string        `json:"shippingDate,omitzero"`
	DueDate              *string        `json:"dueDate,omitzero"`
	TotalGrossAmount     *Decimal       `json:"totalGrossAmount,omitzero"`
	TotalTaxAmount       *Decimal       `json:"totalTaxAmount,omitzero"`
	UseCollectiveContact *bool          `json:"useCollectiveContact,omitzero"`
	ContactName          *string        `json:"contactName,omitzero"`
	ContactID            *string        `json:"contactId,omitzero"`
	Remark               *string        `json:"remark,omitzero"`
	VoucherItems         []VoucherItem  `json:"voucherItems,omitzero"`
	Files                []string       `json:"files,omitzero"`
	CreatedDate          *string        `json:"createdDate,omitzero" lexware:"readonly"`
	UpdatedDate          *string        `json:"updatedDate,omitzero" lexware:"readonly"`
}

type VoucherItem struct {
	Amount         Decimal `json:"amount"`
	TaxAmount      Decimal `json:"taxAmount"`
	TaxRatePercent Decimal `json:"taxRatePercent"`
	CategoryID     string  `json:"categoryId"`
}

type VoucherFile struct {
	ID string `json:"id"`
}

type Payment struct {
	OpenAmount    Decimal       `json:"openAmount"`
	Currency      string        `json:"currency"`
	PaymentStatus PaymentStatus `json:"paymentStatus"`
	VoucherType   VoucherType   `json:"voucherType"`
	VoucherStatus VoucherStatus `json:"voucherStatus"`
	PaidDate      *string       `json:"paidDate,omitzero"`
	PaymentItems  []PaymentItem `json:"paymentItems,omitzero"`
}

// UnmarshalJSON accepts openAmount as a number or a quoted number. Lexware
// documents a number, but its response example quotes it.
func (p *Payment) UnmarshalJSON(data []byte) error {
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if raw := fields["openAmount"]; raw.Kind() == '"' {
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return err
		}
		amount, err := ParseDecimal(text)
		if err != nil {
			return err
		}
		fields["openAmount"] = jsontext.Value(amount)
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	type plain Payment
	return json.Unmarshal(data, (*plain)(p))
}

type PaymentItem struct {
	PaymentItemType PaymentItemType `json:"paymentItemType"`
	PostingDate     string          `json:"postingDate"`
	Amount          Decimal         `json:"amount"`
	Currency        string          `json:"currency"`
}

type PaymentCondition struct {
	ID                        string                     `json:"id"`
	OrganizationDefault       bool                       `json:"organizationDefault"`
	PaymentTermLabelTemplate  string                     `json:"paymentTermLabelTemplate"`
	PaymentTermDuration       int                        `json:"paymentTermDuration"`
	PaymentDiscountConditions *PaymentDiscountConditions `json:"paymentDiscountConditions,omitzero"`
}

type PostingCategory struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Type            PostingCategoryType `json:"type"`
	ContactRequired bool                `json:"contactRequired"`
	SplitAllowed    bool                `json:"splitAllowed"`
	GroupName       string              `json:"groupName"`
}

type PrintLayout struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"default"`
}

type Country struct {
	CountryCode       string                   `json:"countryCode"`
	CountryNameEN     string                   `json:"countryNameEN"`
	CountryNameDE     string                   `json:"countryNameDE"`
	TaxClassification CountryTaxClassification `json:"taxClassification"`
}

type Profile struct {
	OrganizationID         string                  `json:"organizationId"`
	CompanyName            string                  `json:"companyName"`
	Created                ProfileCreated          `json:"created"`
	ConnectionID           string                  `json:"connectionId"`
	TaxType                TaxType                 `json:"taxType"`
	SmallBusiness          bool                    `json:"smallBusiness"`
	BusinessFeatures       []string                `json:"businessFeatures,omitzero"`
	DistanceSalesPrinciple *DistanceSalesPrinciple `json:"distanceSalesPrinciple,omitzero"`
}

type ProfileCreated struct {
	UserID    string `json:"userId"`
	UserName  string `json:"userName"`
	UserEmail string `json:"userEmail"`
	Date      string `json:"date"`
}
