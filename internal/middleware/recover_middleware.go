package middleware

import (
	"fmt"

	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/httpx"
	"github.com/DainXOR/go-utils/runtimex"
	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Recovered from panic:", err)

				f0, _, l0 := runtimex.CallerInfo(4)
				f1, _, l1 := runtimex.CallerInfo(5)
				f2, _, l2 := runtimex.CallerInfo(6)
				f3, _, l3 := runtimex.CallerInfo(7)
				f4, _, l4 := runtimex.CallerInfo(8)

				logger.Error(fmt.Sprintf(
					"Error originated at: %s:%d > %s:%d > %s:%d > %s:%d > %s:%d",
					f4, l4,
					f3, l3,
					f2, l2,
					f1, l1,
					f0, l0,
				))

				c.AbortWithStatusJSON(httpx.C500().InternalServerError(),
					httpx.EmptyResponse(
						"An unexpected error occurred. Please try again later.",
						"Check the server logs for more details.",
					))
				return
			}

		}()
		c.Next()
	}
}
