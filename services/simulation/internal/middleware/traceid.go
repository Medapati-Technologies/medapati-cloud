package middleware

import "github.com/gin-gonic/gin"

func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {

		traceID := c.GetHeader("X-Trace-Id")

		if traceID != "" {
			c.Set("traceId", traceID)
			c.Writer.Header().Set("X-Trace-Id", traceID)
		}

		c.Next()
	}
}
