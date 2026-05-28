package restaurant

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	router := r.Group("/v1").Group("/restaurants")

	router.POST("/", h.Create)

	router.GET("/:id", h.GetByID)
	router.GET("/", h.GetAll)
	router.GET("/menu/:id", h.GetMenu)
}
