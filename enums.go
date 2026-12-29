package lexwareoffice

import (
	"fmt"
	"slices"
)

type ArticleType string

const (
	ArticleTypeProduct ArticleType = "PRODUCT"
	ArticleTypeService ArticleType = "SERVICE"
)

func (e ArticleType) valid() bool { return e == ArticleTypeProduct || e == ArticleTypeService }

type LeadingPrice string

const (
	LeadingPriceNet   LeadingPrice = "NET"
	LeadingPriceGross LeadingPrice = "GROSS"
)

func (e LeadingPrice) valid() bool { return e == LeadingPriceNet || e == LeadingPriceGross }

type LineItemType string

const (
	LineItemTypeService  LineItemType = "service"
	LineItemTypeMaterial LineItemType = "material"
	LineItemTypeCustom   LineItemType = "custom"
	LineItemTypeText     LineItemType = "text"
)

func (e LineItemType) valid() bool {
	return slices.Contains([]LineItemType{LineItemTypeService, LineItemTypeMaterial, LineItemTypeCustom, LineItemTypeText}, e)
}

type TaxType string

const (
	TaxTypeNet                       TaxType = "net"
	TaxTypeGross                     TaxType = "gross"
	TaxTypeVATFree                   TaxType = "vatfree"
	TaxTypeIntraCommunitySupply      TaxType = "intraCommunitySupply"
	TaxTypeConstructionService13b    TaxType = "constructionService13b"
	TaxTypeExternalService13b        TaxType = "externalService13b"
	TaxTypeThirdPartyCountryService  TaxType = "thirdPartyCountryService"
	TaxTypeThirdPartyCountryDelivery TaxType = "thirdPartyCountryDelivery"
	TaxTypePhotovoltaicEquipment     TaxType = "photovoltaicEquipment"
)

func (e TaxType) valid() bool {
	return slices.Contains([]TaxType{TaxTypeNet, TaxTypeGross, TaxTypeVATFree, TaxTypeIntraCommunitySupply,
		TaxTypeConstructionService13b, TaxTypeExternalService13b, TaxTypeThirdPartyCountryService,
		TaxTypeThirdPartyCountryDelivery, TaxTypePhotovoltaicEquipment}, e)
}

type TaxSubType string

const (
	TaxSubTypeDistanceSales      TaxSubType = "distanceSales"
	TaxSubTypeElectronicServices TaxSubType = "electronicServices"
)

func (e TaxSubType) valid() bool {
	return e == TaxSubTypeDistanceSales || e == TaxSubTypeElectronicServices
}

type ShippingType string

const (
	ShippingTypeService        ShippingType = "service"
	ShippingTypeServicePeriod  ShippingType = "serviceperiod"
	ShippingTypeDelivery       ShippingType = "delivery"
	ShippingTypeDeliveryPeriod ShippingType = "deliveryperiod"
	ShippingTypeNone           ShippingType = "none"
)

func (e ShippingType) valid() bool {
	return slices.Contains([]ShippingType{ShippingTypeService, ShippingTypeServicePeriod, ShippingTypeDelivery,
		ShippingTypeDeliveryPeriod, ShippingTypeNone}, e)
}

type VoucherStatus string

const (
	VoucherStatusDraft       VoucherStatus = "draft"
	VoucherStatusOpen        VoucherStatus = "open"
	VoucherStatusPaid        VoucherStatus = "paid"
	VoucherStatusPaidOff     VoucherStatus = "paidoff"
	VoucherStatusVoided      VoucherStatus = "voided"
	VoucherStatusAccepted    VoucherStatus = "accepted"
	VoucherStatusRejected    VoucherStatus = "rejected"
	VoucherStatusTransferred VoucherStatus = "transferred"
	VoucherStatusSEPADebit   VoucherStatus = "sepadebit"
	VoucherStatusOverdue     VoucherStatus = "overdue"
	VoucherStatusUnchecked   VoucherStatus = "unchecked"
	VoucherStatusBlank       VoucherStatus = "blank"
)

func (e VoucherStatus) valid() bool {
	return slices.Contains([]VoucherStatus{VoucherStatusDraft, VoucherStatusOpen, VoucherStatusPaid,
		VoucherStatusPaidOff, VoucherStatusVoided, VoucherStatusAccepted, VoucherStatusRejected,
		VoucherStatusTransferred, VoucherStatusSEPADebit, VoucherStatusOverdue, VoucherStatusUnchecked, VoucherStatusBlank}, e)
}

type ElectronicDocumentProfile string

const (
	ElectronicDocumentProfileNone      ElectronicDocumentProfile = "NONE"
	ElectronicDocumentProfileEn16931   ElectronicDocumentProfile = "EN16931"
	ElectronicDocumentProfileXRechnung ElectronicDocumentProfile = "XRechnung"
)

func (e ElectronicDocumentProfile) valid() bool {
	return e == ElectronicDocumentProfileNone || e == ElectronicDocumentProfileEn16931 || e == ElectronicDocumentProfileXRechnung
}

type MediaType string

const (
	MediaTypeAny  MediaType = "*/*"
	MediaTypePDF  MediaType = "application/pdf"
	MediaTypeXML  MediaType = "application/xml"
	MediaTypeJPEG MediaType = "image/jpeg"
	MediaTypePNG  MediaType = "image/png"
)

func (e MediaType) valid() bool {
	return slices.Contains([]MediaType{MediaTypeAny, MediaTypePDF, MediaTypeXML, MediaTypeJPEG, MediaTypePNG}, e)
}

type VoucherType string

const (
	VoucherTypeSalesInvoice       VoucherType = "salesinvoice"
	VoucherTypeSalesCreditNote    VoucherType = "salescreditnote"
	VoucherTypePurchaseInvoice    VoucherType = "purchaseinvoice"
	VoucherTypePurchaseCreditNote VoucherType = "purchasecreditnote"
	VoucherTypeInvoice            VoucherType = "invoice"
	VoucherTypeDownPaymentInvoice VoucherType = "downpaymentinvoice"
	VoucherTypeCreditNote         VoucherType = "creditnote"
	VoucherTypeOrderConfirmation  VoucherType = "orderconfirmation"
	VoucherTypeQuotation          VoucherType = "quotation"
	VoucherTypeDeliveryNote       VoucherType = "deliverynote"
)

func (e VoucherType) valid() bool {
	return slices.Contains([]VoucherType{VoucherTypeSalesInvoice, VoucherTypeSalesCreditNote, VoucherTypePurchaseInvoice,
		VoucherTypePurchaseCreditNote, VoucherTypeInvoice, VoucherTypeDownPaymentInvoice,
		VoucherTypeCreditNote, VoucherTypeOrderConfirmation, VoucherTypeQuotation,
		VoucherTypeDeliveryNote}, e)
}

type PaymentStatus string

const (
	PaymentStatusBalanced    PaymentStatus = "balanced"
	PaymentStatusOpenRevenue PaymentStatus = "openRevenue"
	PaymentStatusOpenExpense PaymentStatus = "openExpense"
)

func (e PaymentStatus) valid() bool {
	return slices.Contains([]PaymentStatus{PaymentStatusBalanced, PaymentStatusOpenRevenue, PaymentStatusOpenExpense}, e)
}

type PaymentItemType string

const (
	PaymentItemTypePartPaymentFinancialTransaction PaymentItemType = "partPaymentFinancialTransaction"
	PaymentItemTypePartPaymentCreditNote           PaymentItemType = "partPaymentCreditNote"
	PaymentItemTypePartPaymentCashBox              PaymentItemType = "partPaymentCashBox"
	PaymentItemTypeManualPayment                   PaymentItemType = "manualPayment"
	PaymentItemTypeCashDiscount                    PaymentItemType = "cashDiscount"
	PaymentItemTypeDunningCosts                    PaymentItemType = "dunningCosts"
	PaymentItemTypeCurrencyConversion              PaymentItemType = "currencyConversion"
	PaymentItemTypeIrrecoverableReceivable         PaymentItemType = "irrecoverableReceivable"
)

func (e PaymentItemType) valid() bool {
	return slices.Contains([]PaymentItemType{PaymentItemTypePartPaymentFinancialTransaction, PaymentItemTypePartPaymentCreditNote, PaymentItemTypePartPaymentCashBox,
		PaymentItemTypeManualPayment, PaymentItemTypeCashDiscount, PaymentItemTypeDunningCosts,
		PaymentItemTypeCurrencyConversion, PaymentItemTypeIrrecoverableReceivable}, e)
}

type PostingCategoryType string

const (
	PostingCategoryTypeIncome PostingCategoryType = "income"
	PostingCategoryTypeOutgo  PostingCategoryType = "outgo"
)

func (e PostingCategoryType) valid() bool {
	return slices.Contains([]PostingCategoryType{PostingCategoryTypeIncome, PostingCategoryTypeOutgo}, e)
}

type CountryTaxClassification string

const (
	CountryTaxClassificationGermany           CountryTaxClassification = "de"
	CountryTaxClassificationIntraCommunity    CountryTaxClassification = "intraCommunity"
	CountryTaxClassificationThirdPartyCountry CountryTaxClassification = "thirdPartyCountry"
)

func (e CountryTaxClassification) valid() bool {
	return slices.Contains([]CountryTaxClassification{CountryTaxClassificationGermany, CountryTaxClassificationIntraCommunity, CountryTaxClassificationThirdPartyCountry}, e)
}

type DistanceSalesPrinciple string

const (
	DistanceSalesPrincipleOrigin      DistanceSalesPrinciple = "ORIGIN"
	DistanceSalesPrincipleDestination DistanceSalesPrinciple = "DESTINATION"
)

func (e DistanceSalesPrinciple) valid() bool {
	return slices.Contains([]DistanceSalesPrinciple{DistanceSalesPrincipleOrigin, DistanceSalesPrincipleDestination}, e)
}

type ExecutionInterval string

const (
	ExecutionIntervalWeekly     ExecutionInterval = "WEEKLY"
	ExecutionIntervalBiweekly   ExecutionInterval = "BIWEEKLY"
	ExecutionIntervalMonthly    ExecutionInterval = "MONTHLY"
	ExecutionIntervalQuarterly  ExecutionInterval = "QUARTERLY"
	ExecutionIntervalBiannually ExecutionInterval = "BIANNUALLY"
	ExecutionIntervalAnnually   ExecutionInterval = "ANNUALLY"
)

func (e ExecutionInterval) valid() bool {
	return slices.Contains([]ExecutionInterval{ExecutionIntervalWeekly, ExecutionIntervalBiweekly, ExecutionIntervalMonthly,
		ExecutionIntervalQuarterly, ExecutionIntervalBiannually, ExecutionIntervalAnnually}, e)
}

type ExecutionStatus string

const (
	ExecutionStatusActive ExecutionStatus = "ACTIVE"
	ExecutionStatusPaused ExecutionStatus = "PAUSED"
	ExecutionStatusEnded  ExecutionStatus = "ENDED"
)

func (e ExecutionStatus) valid() bool {
	return slices.Contains([]ExecutionStatus{ExecutionStatusActive, ExecutionStatusPaused, ExecutionStatusEnded}, e)
}

type RecurringTemplateSort string

const (
	RecurringTemplateSortCreatedDate       RecurringTemplateSort = "createdDate"
	RecurringTemplateSortUpdatedDate       RecurringTemplateSort = "updatedDate"
	RecurringTemplateSortLastExecutionDate RecurringTemplateSort = "lastExecutionDate"
	RecurringTemplateSortNextExecutionDate RecurringTemplateSort = "nextExecutionDate"
)

func (e RecurringTemplateSort) valid() bool {
	return slices.Contains([]RecurringTemplateSort{RecurringTemplateSortCreatedDate, RecurringTemplateSortUpdatedDate, RecurringTemplateSortLastExecutionDate,
		RecurringTemplateSortNextExecutionDate}, e)
}

type VoucherlistSort string

const (
	VoucherlistSortVoucherDate   VoucherlistSort = "voucherDate"
	VoucherlistSortVoucherNumber VoucherlistSort = "voucherNumber"
	VoucherlistSortCreatedDate   VoucherlistSort = "createdDate"
	VoucherlistSortUpdatedDate   VoucherlistSort = "updatedDate"
)

func (e VoucherlistSort) valid() bool {
	return slices.Contains([]VoucherlistSort{VoucherlistSortVoucherDate, VoucherlistSortVoucherNumber, VoucherlistSortCreatedDate,
		VoucherlistSortUpdatedDate}, e)
}

type SortDirection string

const (
	SortDirectionAscending  SortDirection = "ASC"
	SortDirectionDescending SortDirection = "DESC"
)

func (e SortDirection) valid() bool {
	return slices.Contains([]SortDirection{SortDirectionAscending, SortDirectionDescending}, e)
}

type EventType string

const (
	EventTypeArticleCreated                  EventType = "article.created"
	EventTypeArticleChanged                  EventType = "article.changed"
	EventTypeArticleDeleted                  EventType = "article.deleted"
	EventTypeContactCreated                  EventType = "contact.created"
	EventTypeContactChanged                  EventType = "contact.changed"
	EventTypeContactDeleted                  EventType = "contact.deleted"
	EventTypeCreditNoteCreated               EventType = "credit-note.created"
	EventTypeCreditNoteChanged               EventType = "credit-note.changed"
	EventTypeCreditNoteDeleted               EventType = "credit-note.deleted"
	EventTypeCreditNoteStatusChanged         EventType = "credit-note.status.changed"
	EventTypeDeliveryNoteCreated             EventType = "delivery-note.created"
	EventTypeDeliveryNoteChanged             EventType = "delivery-note.changed"
	EventTypeDeliveryNoteDeleted             EventType = "delivery-note.deleted"
	EventTypeDeliveryNoteStatusChanged       EventType = "delivery-note.status.changed"
	EventTypeDownPaymentInvoiceCreated       EventType = "down-payment-invoice.created"
	EventTypeDownPaymentInvoiceChanged       EventType = "down-payment-invoice.changed"
	EventTypeDownPaymentInvoiceDeleted       EventType = "down-payment-invoice.deleted"
	EventTypeDownPaymentInvoiceStatusChanged EventType = "down-payment-invoice.status.changed"
	EventTypeDunningCreated                  EventType = "dunning.created"
	EventTypeDunningChanged                  EventType = "dunning.changed"
	EventTypeDunningDeleted                  EventType = "dunning.deleted"
	EventTypeInvoiceCreated                  EventType = "invoice.created"
	EventTypeInvoiceChanged                  EventType = "invoice.changed"
	EventTypeInvoiceDeleted                  EventType = "invoice.deleted"
	EventTypeInvoiceStatusChanged            EventType = "invoice.status.changed"
	EventTypeOrderConfirmationCreated        EventType = "order-confirmation.created"
	EventTypeOrderConfirmationChanged        EventType = "order-confirmation.changed"
	EventTypeOrderConfirmationDeleted        EventType = "order-confirmation.deleted"
	EventTypeOrderConfirmationStatusChanged  EventType = "order-confirmation.status.changed"
	EventTypePaymentChanged                  EventType = "payment.changed"
	EventTypeQuotationCreated                EventType = "quotation.created"
	EventTypeQuotationChanged                EventType = "quotation.changed"
	EventTypeQuotationDeleted                EventType = "quotation.deleted"
	EventTypeQuotationStatusChanged          EventType = "quotation.status.changed"
	EventTypeRecurringTemplateCreated        EventType = "recurring-template.created"
	EventTypeRecurringTemplateChanged        EventType = "recurring-template.changed"
	EventTypeRecurringTemplateDeleted        EventType = "recurring-template.deleted"
	EventTypeTokenRevoked                    EventType = "token.revoked"
	EventTypeVoucherCreated                  EventType = "voucher.created"
	EventTypeVoucherChanged                  EventType = "voucher.changed"
	EventTypeVoucherDeleted                  EventType = "voucher.deleted"
	EventTypeVoucherStatusChanged            EventType = "voucher.status.changed"
)

func (e EventType) valid() bool {
	_, ok := webhookEvents[e]
	return ok
}

type wireEnum interface{ valid() bool }

func checkEnum(e wireEnum) error {
	if !e.valid() {
		return fmt.Errorf("unknown %T value %q", e, e)
	}
	return nil
}
