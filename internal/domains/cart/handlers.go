package cart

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

	model, err := h.service.GetByID(id)

	if err != nil {
		c.JSON(httpx.C400().NotFound(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), model)
}
func (h *Handler) GetAll(c *gin.Context) {
	filterValues := c.Request.URL.Query()
	model, err := h.service.GetAll(filterValues)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), model)
}
func (h *Handler) GetByRestaurantID(c *gin.Context) {
	idRestaurant := c.Param("id_restaurant")
	filterValues := c.Request.URL.Query()
	model, err := h.service.GetByRestaurantID(idRestaurant, filterValues)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), model)
}

func (h *Handler) UpdateByID(c *gin.Context) {
	id := c.Param("id")
	var req CreateModel

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(httpx.C400().BadRequest(), gin.H{
			"error": err.Error(),
		})
		return
	}

	model, err := h.service.UpdateByID(id, req)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), model)

}

func (h *Handler) PatchByID(c *gin.Context) {
	id := c.Param("id")
	var req CreateModel

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(httpx.C400().BadRequest(), gin.H{
			"error": err.Error(),
		})
		return
	}

	model, err := h.service.PatchByID(id, req)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), model)
}

func (h *Handler) DeleteByID(c *gin.Context) {
	id := c.Param("id")

	model, err := h.service.DeleteByID(id)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), model)
}
func (h *Handler) DeletePermanentByID(c *gin.Context) {
	id := c.Param("id")

	model, err := h.service.DeletePermanentByID(id)

	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(httpx.C200().Ok(), model)
}
