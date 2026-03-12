package routes

import (
	"TODO/controllers"

	"github.com/gofiber/fiber/v3"
)

func AuthRoutes(app fiber.Router) {

	app.Post("/register", controllers.Register)
	app.Post("/login", controllers.Login)
}
