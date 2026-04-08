package middleware

import (
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iznilul/soa-common/global"
	"github.com/iznilul/soa-common/routine"
)

/*
1 使用goroutine和channel实现操作日志的入库保存，尽可能的不影响主程序
2 goroutine协程，提高并发量
3 channel通道
*/
func CommonLogInterceptor(c *gin.Context) {
	start := time.Now()
	userID := c.Value("userID")
	url := c.Request.URL.Path
	requestID := generateRandomID()
	global.Info.Info("新请求", "\t", requestID, "\t", userID, "\t", url)
	c.Set("requestID", requestID)
	c.Next()
	duration := time.Since(start)
	statusCode := c.Writer.Status()
	routine.GoroutineNotPanic(func() error {
		//这里可以写入日志
		global.Info.Info("请求结束", "\t", requestID, "\t", userID, "\t", url, "\t状态码:", statusCode, "\t耗时:", duration)
		return nil
	})
}

func generateRandomID() string {
	rand.Seed(time.Now().UnixNano())
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	id := make([]byte, 10)
	for i := range id {
		id[i] = chars[rand.Intn(len(chars))]
	}
	return string(id)
}
