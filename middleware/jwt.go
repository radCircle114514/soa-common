package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/iznilul/soa-common/errs"
)

type MyClaims struct {
	UserID           string                 `json:"userid"`
	Role             map[string]interface{} `json:"role"`
	PermissionIDList []int                  `json:"permission_id_list"`
	jwt.StandardClaims
}

// 定义过期时间
const TokenExpireDuration = time.Hour * 24

// 定义secret - 可以在初始化时设置
var MySecret = []byte("default-secret-key")

// SetSecret 设置JWT密钥
func SetSecret(secret []byte) {
	MySecret = secret
}

// 生成jwt
func GenToken(ctx context.Context) (string, error) {
	userID := ctx.Value("userID").(string)
	role := ctx.Value("role").(map[string]interface{})
	permissionIDList := ctx.Value("permission_id_list").([]int)
	//从上下文中获取用户信息
	c := MyClaims{
		userID,
		role,
		permissionIDList,
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(TokenExpireDuration).Unix(),
			Issuer:    "soa-common",
		},
	}
	//使用指定的签名方法创建签名对象
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)

	//使用指定的secret签名并获得完成的编码后的字符串token
	return token.SignedString(MySecret)
}

// 解析JWT
func ParseToken(tokenString string) (*MyClaims, error) {
	//解析token
	token, err := jwt.ParseWithClaims(tokenString, &MyClaims{}, func(token *jwt.Token) (i interface{}, err error) {
		return MySecret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*MyClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

// 基于JWT认证中间件
func JWTAuthMiddleware(c *gin.Context) {
	authHeader := c.Request.Header.Get("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": errs.CodeAuth,
			"msg":  "请求头中的auth为空",
		})
		c.Abort()
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)

	if !(len(parts) == 2 && parts[0] == "Bearer") {
		c.JSON(http.StatusOK, gin.H{
			"code": errs.CodeAuth,
			"msg":  "请求头中的auth格式错误",
		})
		//阻止调用后续的函数
		c.Abort()
		return
	}
	mc, err := ParseToken(parts[1])
	if err != nil {
		err1, ok := err.(*jwt.ValidationError)
		if ok && err1.Errors == jwt.ValidationErrorExpired {
			c.JSON(http.StatusOK, gin.H{
				"code": errs.CodeAuth,
				"msg":  "token已过期,请重新登录",
			})
			c.Abort()
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": errs.CodeAuth,
			"msg":  "无效的token",
		})
		c.Abort()
		return
	}
	//将当前请求的username信息保存到请求的上下文c上
	c.Set("userID", mc.UserID)
	c.Set("role", mc.Role)
	c.Set("permission_id_list", mc.PermissionIDList)
	//后续的处理函数可以通过c.Get("userID")来获取请求的用户信息
	c.Next()
}
