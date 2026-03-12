package middleware

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
)

func Logger(c fiber.Ctx) error {
	start := time.Now()
	err := c.Next()
	log.Printf("%s %s %s", c.Method(), c.Path(), time.Since(start))
	return err
}
