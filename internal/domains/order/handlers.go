package order

import (
	"net/http"

	"github.com/DainXOR/CompuMovil-Back/internal/middleware"
	"github.com/DainXOR/go-utils/httpx"
	"github.com/gin-gonic/gin"
)

type OrderService interface {
	Create(CreateModel) (*DBModel, error)
	GetByID(string) (*DBModel, error)
	GetAll(map[string][]string) ([]DBModel, error)
	GetByRestaurantID(string, map[string][]string) ([]DBModel, error)
	UpdateStatusByID(string, Status) (*DBModel, error)
	UpdateRatingByID(string, Rating) (*DBModel, error)
	DeleteByID(string) (*DBModel, error)
	DeletePermanentByID(string) (*DBModel, error)
}

type Handler struct {
	service OrderService
}

func NewHandler(service OrderService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateModel

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(httpx.C400().BadRequest(), gin.H{
			"error": err.Error(),
		})
		return
	}

	// enforce userId from token (do not trust client-provided user id)
	userId := middleware.GetUserIDFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
	}
	req.UserID = userId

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
	c.JSON(http.StatusMethodNotAllowed, gin.H{
		"error": "full update is not supported; use status endpoint",
	})

}

func (h *Handler) PatchByID(c *gin.Context) {
	// PATCH here is used to update the order status: { "status": "preparing" }
	id := c.Param("id")
	var body struct {
		Status Status `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(httpx.C400().BadRequest(), gin.H{"error": err.Error()})
		return
	}

	model, err := h.service.UpdateStatusByID(id, body.Status)
	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{"error": err.Error()})
		return
	}

	c.JSON(httpx.C200().Ok(), model)
}

func (h *Handler) GetRating(c *gin.Context) {
	id := c.Param("id")
	model, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(httpx.C400().NotFound(), gin.H{"error": err.Error()})
		return
	}

	// ownership check
	userId := middleware.GetUserIDFromContext(c)
	if userId == "" || model.UserID.Hex() != userId {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	if model.Rating == nil {
		c.JSON(httpx.C200().Ok(), gin.H{"rated": false})
		return
	}

	c.JSON(httpx.C200().Ok(), model.Rating)
}

func (h *Handler) Rate(c *gin.Context) {
	id := c.Param("id")
	var req CreateRatingModel
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(httpx.C400().BadRequest(), gin.H{"error": err.Error()})
		return
	}

	// ownership check
	userId := middleware.GetUserIDFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
	}

	// verify order exists and belongs to user
	orderModel, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(httpx.C400().NotFound(), gin.H{"error": err.Error()})
		return
	}
	if orderModel.UserID.Hex() != userId {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	rating, err := req.ToDB()
	if err != nil {
		c.JSON(httpx.C400().BadRequest(), gin.H{"error": err.Error()})
		return
	}

	// prevent double rating
	if orderModel.Rating != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "order already rated"})
		return
	}

	updated, err := h.service.UpdateRatingByID(id, *rating)
	if err != nil {
		c.JSON(httpx.C500().InternalServerError(), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, updated)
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
