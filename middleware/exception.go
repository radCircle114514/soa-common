package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/iznilul/soa-common/errs"
	"github.com/iznilul/soa-common/global"
	"github.com/iznilul/soa-common/global/constant"
)

// ExceptionMiddleware recovers from panics and returns a JSON error response
func ExceptionMiddleware(c *gin.Context) {
	defer func() {
		if err := recover(); err != nil {
			global.Error.Error(err, string(debug.Stack()))
			errorMsg := errs.ErrorToString(err)
			c.JSON(http.StatusOK, gin.H{"code": consts.FAIL, "msg": errorMsg})
			c.Abort()
		}
	}()
	c.Next()
}
