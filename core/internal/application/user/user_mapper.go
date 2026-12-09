package user

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

// toUserDTO maps a user to its public view, without the password hash.
func toUserDTO(u entity.User) dto.UserDTO {
	return dto.UserDTO{ID: u.ID.String(), Name: u.Name, Email: u.Email}
}
