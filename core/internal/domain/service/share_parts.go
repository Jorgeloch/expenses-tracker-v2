package service

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

// ShareParts is what a person owes of each of the n installments of a purchase of total:
// their share of the whole purchase is computed once (percent rounded half up), then split
// like the installments themselves, leftover cents on the first ones (ADR 0023). A nil share
// is the whole total.
func ShareParts(share *valueobject.Share, total valueobject.Money, n int) ([]valueobject.Money, error) {
	return valueobject.ShareOf(share, total).Split(n)
}
