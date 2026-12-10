package dto

import "time"

// RegisterUserResponseDTO is the output of the RegisterUser use case: the new user and a
// session, so the client is logged in right away.
type RegisterUserResponseDTO struct {
	// Token is the access token, sent as "Authorization: Bearer <token>".
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// ExpiresAt is when the access token stops working (RFC 3339, UTC).
	ExpiresAt time.Time `json:"expiresAt" example:"2026-12-09T14:15:00Z"`
	// RefreshToken is exchanged once for a new session at POST /auth/refresh.
	RefreshToken string `json:"refreshToken" example:"q1w2e3r4t5y6u7i8o9p0a1s2d3f4g5h6j7k8l9z0x1c"`
	// RefreshExpiresAt is when the refresh token stops working (RFC 3339, UTC).
	RefreshExpiresAt time.Time `json:"refreshExpiresAt" example:"2026-12-10T14:00:00Z"`
	User             UserDTO   `json:"user"`
} //@name RegisterResponse
