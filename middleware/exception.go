package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/iznilul/soa-common/errs"
	"github.com/iznilul/soa-common/global"
	consts "github.com/iznilul/soa-common/global/constant"
)

// ExceptionMiddleware recovers from panics and returns a JSON error response
func ExceptionMiddleware(c *gin.Context) {
	defer func() {
		if err := recover(); err != nil {
			global.Error.Error(err, string(debug.Stack()))
			errorMsg := errs.ErrorToString(err)
			statusCode := consts.PANIC
			if errs.IsExpectedError(err) {
				statusCode = consts.FAIL
			}
			c.JSON(http.StatusOK, gin.H{
				"code":     statusCode,
				"err_code": errs.ErrorToClientCode(err),
				"msg":      errorMsg,
			})
			c.Abort()
		}
	}()
	c.Next()
}
