package order_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/CompuMovil-Back/internal/domains/order"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type mockService struct {
	received order.CreateModel
}

func (m *mockService) Create(req order.CreateModel) (*order.DBModel, error) {
	m.received = req
	return &order.DBModel{ID: order.DBModel{}.ID}, nil
}

// implement only used methods with nils
func (m *mockService) GetByID(id string) (*order.DBModel, error)             { return nil, nil }
func (m *mockService) GetAll(_ map[string][]string) ([]order.DBModel, error) { return nil, nil }
func (m *mockService) UpdateStatusByID(id string, body order.Status) (*order.DBModel, error) {
	return nil, nil
}
func (m *mockService) UpdateRatingByID(id string, body order.Rating) (*order.DBModel, error) {
	return nil, nil
}
func (m *mockService) DeleteByID(id string) (*order.DBModel, error)          { return nil, nil }
func (m *mockService) DeletePermanentByID(id string) (*order.DBModel, error) { return nil, nil }
func (m *mockService) GetByRestaurantID(id string, filterValues map[string][]string) ([]order.DBModel, error) {
	return nil, nil
}

// ratedMock returns a DBModel that already contains a Rating to simulate double-rating.
type ratedMock struct{}

func (s *ratedMock) Create(order.CreateModel) (*order.DBModel, error) { return nil, nil }
func (s *ratedMock) GetByID(id string) (*order.DBModel, error) {
	r := &order.DBModel{}
	r.Rating = &order.Rating{RestaurantScore: 5}
	// set UserID to a fixed valid hex so ownership check can match in tests
	oid, _ := db.ID.ToDB("507f1f77bcf86cd799439011")
	r.UserID = oid
	return r, nil
}
func (s *ratedMock) GetAll(_ map[string][]string) ([]order.DBModel, error) { return nil, nil }
func (s *ratedMock) UpdateStatusByID(id string, body order.Status) (*order.DBModel, error) {
	return nil, nil
}
func (s *ratedMock) UpdateRatingByID(id string, body order.Rating) (*order.DBModel, error) {
	return nil, nil
}
func (s *ratedMock) DeleteByID(id string) (*order.DBModel, error)          { return nil, nil }
func (s *ratedMock) DeletePermanentByID(id string) (*order.DBModel, error) { return nil, nil }
func (s *ratedMock) GetByRestaurantID(id string, filterValues map[string][]string) ([]order.DBModel, error) {
	return nil, nil
}

func TestCreate_UsesUserIDFromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	mock := &mockService{}
	h := order.NewHandler(mock)

	r.POST("/orders", func(c *gin.Context) { c.Set("userId", "user-123"); h.Create(c) })

	payload := map[string]interface{}{
		"id_restaurant": "rest1",
		"items":         []map[string]interface{}{{"id_dish": "d1", "quantity": 1}},
	}
	b, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/orders", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, 201, w.Code)
	require.Equal(t, "user-123", mock.received.UserID)
}

func TestRate_ReturnsConflictWhenAlreadyRated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// create handler with service stub that returns an already rated order
	m := &ratedMock{}
	h := order.NewHandler(m)

	r := gin.New()
	// set userId in context and provide a request body
	r.POST("/orders/:id/rating", func(c *gin.Context) { c.Set("userId", "507f1f77bcf86cd799439011"); h.Rate(c) })

	req := httptest.NewRequest("POST", "/orders/1/rating", bytes.NewReader([]byte(`{"restaurant_score":5}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)
	require.Equal(t, 409, w.Code)
}
