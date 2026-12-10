package domainerr_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

func TestTooManyRequestsWrapsTheSentinelAndCarriesRetryAfter(t *testing.T) {
	err := fmt.Errorf("login: %w", domainerr.TooManyRequests(90*time.Second))

	if !errors.Is(err, domainerr.ErrTooManyRequests) {
		t.Fatal("must wrap ErrTooManyRequests")
	}
	if errors.Is(err, domainerr.ErrUnauthorized) || errors.Is(err, domainerr.ErrValidation) {
		t.Error("must not be mistaken for another category")
	}
	var limited *domainerr.TooManyRequestsError
	if !errors.As(err, &limited) || limited.RetryAfter != 90*time.Second {
		t.Errorf("errors.As = %+v, want RetryAfter 90s", limited)
	}
	if msg := domainerr.TooManyRequests(time.Second).Error(); msg == "" {
		t.Error("the message must not be empty")
	}
}
