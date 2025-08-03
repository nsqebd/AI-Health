package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// Recovery 全局panic恢复中间件
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(string); ok {
			c.String(http.StatusInternalServerError, fmt.Sprintf("error: %s", err))
		} else {
			c.String(http.StatusInternalServerError, "Internal Server Error")
		}

		// 记录panic信息
		fmt.Printf("Panic recovered: %v\n", recovered)
		fmt.Printf("Stack trace: %s\n", debug.Stack())

		// 返回JSON错误响应
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "服务器内部错误，请稍后重试",
		})
	})
}
