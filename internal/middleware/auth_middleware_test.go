package middleware_test

import (
	"net/http/httptest"
	"testing"

	"encoding/base64"

	"github.com/DainXOR/CompuMovil-Back/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAuthRequired_ParsesSubClaim(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.AuthRequired())
	r.GET("/", func(c *gin.Context) {
		c.String(200, middleware.GetUserIDFromContext(c))
	})

	payload := `{"sub":"user-abc"}`
	enc := base64.RawURLEncoding.EncodeToString([]byte(payload))
	token := "header." + enc + ".sig"

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)
	require.Equal(t, "user-abc", w.Body.String())
}
