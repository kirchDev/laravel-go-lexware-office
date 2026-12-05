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
	VoucherStatusDraft    VoucherStatus = "draft"
	VoucherStatusOpen     VoucherStatus = "open"
	VoucherStatusPaid     VoucherStatus = "paid"
	VoucherStatusPaidOff  VoucherStatus = "paidoff"
	VoucherStatusVoided   VoucherStatus = "voided"
	VoucherStatusAccepted VoucherStatus = "accepted"
	VoucherStatusRejected VoucherStatus = "rejected"
)

func (e VoucherStatus) valid() bool {
	return slices.Contains([]VoucherStatus{VoucherStatusDraft, VoucherStatusOpen, VoucherStatusPaid,
		VoucherStatusPaidOff, VoucherStatusVoided, VoucherStatusAccepted, VoucherStatusRejected}, e)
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
