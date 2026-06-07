package order

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	router := r.Group("/v1").Group("/orders")

	router.POST("/", h.Create)

	router.GET("/:id", h.GetByID)
	router.GET("/", h.GetAll)
	router.GET("/idRestaurant/:id_restaurant", h.GetByRestaurantID)

	router.PUT("/:id", h.UpdateByID)
	// status update endpoint per API contract
	router.PATCH("/:id/status", h.PatchByID)
	// Ratings
	router.GET("/:id/rating", h.GetRating)
	router.POST("/:id/rating", h.Rate)

	router.DELETE("/:id", h.DeleteByID)
	router.DELETE("/permanent/:id", h.DeletePermanentByID)
}
