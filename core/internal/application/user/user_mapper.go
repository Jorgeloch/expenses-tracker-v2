package user

import (
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

// toUserDTO maps a user to its public view, without the password hash.
func toUserDTO(u entity.User) dto.UserDTO {
	return dto.UserDTO{ID: u.ID.String(), Name: u.Name, Email: u.Email}
}

// toRefreshSessionDTO maps an issued session to the response of a refresh.
func toRefreshSessionDTO(s appdto.SessionDTO) dto.RefreshSessionResponseDTO {
	return dto.RefreshSessionResponseDTO{
		Token: s.Token, ExpiresAt: s.ExpiresAt, RefreshToken: s.RefreshToken, RefreshExpiresAt: s.RefreshExpiresAt,
	}
}
