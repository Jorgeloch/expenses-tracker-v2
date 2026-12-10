package dto

import "time"

// RefreshSessionResponseDTO is the output of the RefreshSession use case: a new access token
// and the successor of the refresh token that was presented (which can't be used again).
type RefreshSessionResponseDTO struct {
	// Token is the access token, sent as "Authorization: Bearer <token>".
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// ExpiresAt is when the access token stops working (RFC 3339, UTC).
	ExpiresAt time.Time `json:"expiresAt" example:"2026-12-09T14:30:00Z"`
	// RefreshToken replaces the presented one.
	RefreshToken string `json:"refreshToken" example:"z0x1c2v3b4n5m6a7s8d9f0g1h2j3k4l5q6w7e8r9t0y1"`
	// RefreshExpiresAt is when the new refresh token stops working (RFC 3339, UTC).
	RefreshExpiresAt time.Time `json:"refreshExpiresAt" example:"2026-12-10T14:15:00Z"`
} //@name RefreshResponse
