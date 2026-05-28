package setup

import (
	"errors"

	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/CompuMovil-Back/internal/menu"
	"github.com/DainXOR/CompuMovil-Back/internal/restaurant"
	"github.com/DainXOR/go-logger"
	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) (func() error, error) {
	dbManager := db.Create()
	{
		if dbManager.LoadEnv() != nil {
			logger.Fatal("Server cannot start without the proper configs for the db")
			return dbManager.Close, errors.New("Server cannot start without the proper configs for the db")
		}
		dbManager.DefineAccessor("MONGO", db.NewMongoAccessor())

		if err := dbManager.Start(); err != nil {
			logger.Fatal("Failed to connect to the database:", err)
			return dbManager.Close, errors.New("Failed to connect to the database")
		}
	}

	group := router.Group("/api")
	group.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong")
	})

	{
		repo := restaurant.NewRepository(dbManager)
		service := restaurant.NewService(repo)
		handler := restaurant.NewHandler(service)
		restaurant.RegisterRoutes(group, handler)
	}
	{
		repo := menu.NewRepository(dbManager)
		service := menu.NewService(repo)
		handler := menu.NewHandler(service)
		menu.RegisterRoutes(group, handler)
	}

	return dbManager.Close, nil
}
