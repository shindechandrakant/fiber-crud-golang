package routes

import (
	"TODO/controllers"
	"TODO/middleware"

	"github.com/gofiber/fiber/v3"
)

func UserRoutes(app fiber.Router) {

	user := app.Group("/users", middleware.AuthMiddleware)

	user.Post("/", controllers.CreateUser)
	user.Get("/", controllers.GetUsers)
	user.Put("/:id", controllers.UpdateUser)
	user.Delete("/:id", controllers.DeleteUser)
}
