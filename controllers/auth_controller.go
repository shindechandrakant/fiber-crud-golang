package controllers

import (
	"TODO/config"
	"TODO/models"
	"TODO/utils"
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
)

func Register(c fiber.Ctx) error {
	user := new(models.User)

	user.Name = c.FormValue("name")
	user.Email = c.FormValue("email")
	user.Password = c.FormValue("password")

	err := utils.ValidateStruct(user)
	if err != nil {
		return c.Status(422).JSON(err.Error())
	}

	collection := config.DB.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := collection.InsertOne(ctx, user)

	if err != nil {
		return err
	}

	return c.JSON(res)
}

func Login(c fiber.Ctx) error {
	fmt.Println("Here")
	email := c.FormValue("email")
	password := c.FormValue("password")

	collection := config.DB.Collection("users")

	var user models.User

	err := collection.FindOne(context.TODO(), map[string]interface{}{"email": email}).Decode(&user)

	if err != nil {
		return c.Status(401).JSON(fiber.Map{"message": "Invalid password", "err": err.Error()})
	}

	if user.Password != password {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid email & password Combination"})
	}

	token, _ := utils.GenerateToken(user.Id.Hex())
	return c.JSON(fiber.Map{
		"token": token,
	})
}
