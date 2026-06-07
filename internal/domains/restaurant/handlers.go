package restaurant

import (
	"github.com/DainXOR/go-utils/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateModel

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(httpx.C400().BadRequest(), gin.H{
			"error": err.Error(),
		})
		return
	}

	res, err := h.service.Create(req)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Created(), res)
}

func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")

	restaurant, err := h.service.GetByID(id)

	if err != nil {
		c.JSON(httpx.C400().NotFound(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), restaurant)
}
func (h *Handler) GetAll(c *gin.Context) {
	filterValues := c.Request.URL.Query()
	restaurants, err := h.service.GetAll(filterValues)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), restaurants)
}
func (h *Handler) GetMenu(c *gin.Context) {
	id := c.Param("id")
	filterValues := c.Request.URL.Query()
	dishes, err := h.service.GetMenu(id, filterValues)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), dishes)
}

func (h *Handler) GetMenuItem(c *gin.Context) {
	restaurantId := c.Param("restaurantId")
	foodId := c.Param("foodId")

	// fetch dish by id and ensure it belongs to restaurantId
	dishModel, err := h.service.dishesService.GetByID(foodId)
	if err != nil {
		c.JSON(httpx.C400().NotFound(), gin.H{"error": err.Error()})
		return
	}

	if dishModel.RestaurantID.Hex() != restaurantId {
		c.JSON(httpx.C400().NotFound(), gin.H{"error": "dish not found for restaurant"})
		return
	}

	c.JSON(httpx.C200().Ok(), dishModel)
}
