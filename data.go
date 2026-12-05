package lexwareoffice

// ActionResult identifies the record returned by a successful write.
type ActionResult struct {
	ID          string `json:"id"`
	ResourceURI string `json:"resourceUri"`
	CreatedDate string `json:"createdDate"`
	UpdatedDate string `json:"updatedDate"`
	Version     int    `json:"version"`
}

type Document struct {
	DocumentFileID string `json:"documentFileId"`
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

// SalesVoucher holds the fields common to invoices, quotations and credit notes.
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
	Files                     *Document                  `json:"files,omitzero" lexware:"readonly"`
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
