package cart

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	router := r.Group("/v1").Group("/cart/items")

	router.POST("/", h.Create)

	router.GET("/:id", h.GetByID)
	router.GET("/", h.GetAll)
	router.GET("/idRestaurant/:id_restaurant", h.GetByRestaurantID)

	router.PUT("/:id", h.UpdateByID)
	router.PATCH("/:id", h.PatchByID)

	router.DELETE("/:id", h.DeleteByID)
	router.DELETE("/permanent/:id", h.DeletePermanentByID)
}
