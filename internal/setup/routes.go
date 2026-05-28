package setup

import (
	"errors"

	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/CompuMovil-Back/internal/dish"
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
		repo := dish.NewRepository(dbManager)
		service := dish.NewService(repo)
		handler := dish.NewHandler(service)
		dish.RegisterRoutes(group, handler)
	}
	{
		repo := restaurant.NewRepository(dbManager)
		dishRepo := dish.NewRepository(dbManager)
		service := restaurant.NewService(repo, dishRepo)
		handler := restaurant.NewHandler(service)
		restaurant.RegisterRoutes(group, handler)
	}

	return dbManager.Close, nil
}
