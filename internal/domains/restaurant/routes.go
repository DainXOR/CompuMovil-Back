package restaurant

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	router := r.Group("/v1").Group("/restaurants")

	router.POST("/", h.Create)

	router.GET("/:id", h.GetByID)
	router.GET("/", h.GetAll)
	// GET menu for a restaurant: /restaurants/:id/menu
	router.GET("/:id/menu", h.GetMenu)
	// GET specific food item for a restaurant: /restaurants/:restaurantId/menu/:foodId
	router.GET("/:restaurantId/menu/:foodId", h.GetMenuItem)
}
