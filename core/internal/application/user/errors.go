package user

import (
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// ErrInvalidCredentials is returned by LoginUser for an unknown email or a wrong password.
// Both cases return the same error so callers can't probe which emails are registered.
var ErrInvalidCredentials = fmt.Errorf("%w: invalid email or password", domainerr.ErrUnauthorized)

// ErrInvalidRefreshToken is returned by RefreshSession for every reason a refresh token can't
// be used: unknown, expired, already used, revoked or of a deleted account. One error and
// one message, so callers can't tell the cases apart.
var ErrInvalidRefreshToken = fmt.Errorf("%w: invalid refresh token", domainerr.ErrUnauthorized)
