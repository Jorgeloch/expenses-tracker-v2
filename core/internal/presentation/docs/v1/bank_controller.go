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
	//	@Param	page	query	int	false	"Page number (default 1)"	minimum(1)
	//	@Param	pageSize	query	int	false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success	200	{object}	shared.Response{data=shared.Page{items=[]dto.BankDTO}}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Router		/banks [get]
	List(c *gin.Context)
}
