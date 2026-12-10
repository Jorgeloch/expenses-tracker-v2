package dto

import "time"

// SessionDTO is a freshly issued session: a short-lived access token (a JWT sent as a
// bearer) and the opaque refresh token that renews it (ADR 0031). Global because it belongs
// to no entity; the user use cases copy it into their own response DTOs.
type SessionDTO struct {
	Token            string
	ExpiresAt        time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}
