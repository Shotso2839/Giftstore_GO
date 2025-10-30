package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"time"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()

		c.Next()

		latency := time.Since(t)
		fmt.Printf("[%s] %s %s %d %s\n", t.Format(time.RFC3339), c.Request.Method, c.Request.URL.Path, c.Writer.Status(), latency)
	}
}
