package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ConfirmInvoiceRowDTO picks a preview row to add. Leave `tags` out to let the tag rules
// tag the new expense; send it (even empty) to give the expense exactly those tags, as
// manual tags, with the same checks as setting an expense's tags.
type ConfirmInvoiceRowDTO struct {
	Position int                 `json:"position" example:"3"`
	Tags     *[]appdto.TagRefDTO `json:"tags"`
} //@name ConfirmInvoiceRow
