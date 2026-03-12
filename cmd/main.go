package main

import (
	"TODO/config"
	"TODO/middleware"
	"TODO/routes"
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {

	config.LoadEnv()
	config.ConnectDB()

	errorHandler := func(c fiber.Ctx, err error) error {
		return c.Status(500).JSON(fiber.Map{
			"err": err.Error(),
		})
	}
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	//app.Use(cors.New())
	app.Use(middleware.Logger)
	api := app.Group("/api")
	routes.AuthRoutes(api)
	routes.UserRoutes(api)
	if err := app.Listen(":3000", fiber.ListenConfig{
		EnablePrefork:     true,
		EnablePrintRoutes: true,
	}); err != nil {
		log.Fatal(err)
	}
}
