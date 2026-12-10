package shared

import "github.com/gin-gonic/gin"

// BindJSON decodes the JSON body into dst. When the body is malformed it writes a 400 and
// returns false, so handlers just return.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		RespondBadRequest(c, err)
		return false
	}
	return true
}

// BindQuery decodes the query string into dst (fields tagged `form:"…"`), writing a 400
// on failure.
func BindQuery(c *gin.Context, dst any) bool {
	if err := c.ShouldBindQuery(dst); err != nil {
		RespondBadRequest(c, err)
		return false
	}
	return true
}

// Respond writes status with data in the Response envelope, or the mapped error when err
// is set.
func Respond(c *gin.Context, status int, data any, err error) {
	if err != nil {
		RespondError(c, err)
		return
	}
	c.JSON(status, NewResponse(status, data))
}

// RespondNoContent writes 204, or the mapped error when err is set.
func RespondNoContent(c *gin.Context, err error) {
	if err != nil {
		RespondError(c, err)
		return
	}
	c.Status(204)
}
