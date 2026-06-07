package dish

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	router := r.Group("/v1").Group("/dishes")

	router.POST("/", h.Create)

	router.GET("/:id", h.GetByID)
	router.GET("/", h.GetAll)
	router.GET("/idRestaurant/:id_restaurant", h.GetByRestaurantID)

	router.PATCH("/")
}
