package setup

import (
	"errors"

	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/CompuMovil-Back/internal/domains/cart"
	"github.com/DainXOR/CompuMovil-Back/internal/domains/dish"
	"github.com/DainXOR/CompuMovil-Back/internal/domains/order"
	"github.com/DainXOR/CompuMovil-Back/internal/domains/restaurant"
	"github.com/DainXOR/CompuMovil-Back/internal/middleware"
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

	dishRepo := dish.NewRepository(dbManager)
	dishService := dish.NewService(dishRepo)
	dishHandler := dish.NewHandler(dishService)
	dish.RegisterRoutes(group, dishHandler)

	restaurantRepo := restaurant.NewRepository(dbManager)
	restaurantService := restaurant.NewService(restaurantRepo, dishService)
	restaurantHandler := restaurant.NewHandler(restaurantService)
	restaurant.RegisterRoutes(group, restaurantHandler)

	cartRepo := cart.NewRepository(dbManager)
	cartService := cart.NewService(cartRepo)
	cartHandler := cart.NewHandler(cartService)
	cart.RegisterRoutes(group, cartHandler)

	orderRepo := order.NewRepository(dbManager)
	orderService := order.NewService(orderRepo, dishService, restaurantService)
	orderHandler := order.NewHandler(orderService)
	// protect orders endpoints with AuthRequired middleware
	orderGroup := group.Group("")
	orderGroup.Use(middleware.AuthRequired())
	order.RegisterRoutes(orderGroup, orderHandler)

	return dbManager.Close, nil
}
