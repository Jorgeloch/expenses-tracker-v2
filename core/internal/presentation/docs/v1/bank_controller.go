package v1

import "github.com/gin-gonic/gin"

// BankController is the contract of the supported-banks endpoint.
type BankController interface {
	// List returns the banks a user can open an account at.
	//
	//	@Summary	List banks
	//	@Tags		banks
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Success	200	{array}		dto.BankDTO
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Router		/banks [get]
	List(c *gin.Context)
}
