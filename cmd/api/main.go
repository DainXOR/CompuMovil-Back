package main

import (
	"github.com/DainXOR/go-logger"
	"github.com/gin-gonic/gin"
	_ "github.com/joho/godotenv/autoload"

	"github.com/DainXOR/CompuMovil-Back/internal/configs"
	"github.com/DainXOR/CompuMovil-Back/internal/middleware"
	"github.com/DainXOR/CompuMovil-Back/internal/setup"
)

func main() {
	defer logger.Close()
	logger.SetVersion(configs.App.ApiVersion())

	logger.Info("Env configurations loaded")
	logger.Debug("Starting server")

	router := gin.New()
	//router.RedirectTrailingSlash = false
	//router.RedirectFixedPath = false
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.Recovery()) // Middleware to recover from panics and logs a small trace
	router.Use(middleware.CORS())
	//router.Use(middleware.TokenMiddleware())

	close, err := setup.Routes(router)
	defer close()
	if err != nil {
		logger.Fatal("Something bad happend:", err)
		return
	}

	router.Run(configs.App.Address()) // listen and serve on 0.0.0.0:8080 (for windows ":8080")
}
