package controllers

import (
	"TODO/config"
	"TODO/models"
	"context"

	"github.com/gofiber/fiber/v3"
)

func CreateUser(c fiber.Ctx) error {

	user := new(models.User)

	if err := c.Bind().Body(user); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}
	collection := config.DB.Collection("users")

	_, err := collection.InsertOne(c.Context(), user)

	if err != nil {
		return err
	}
	return c.JSON(user)
}

func GetUsers(c fiber.Ctx) error {

	collection := config.DB.Collection("users")

	cursor, err := collection.Find(context.TODO(), map[string]interface{}{})

	if err != nil {
		return err
	}

	var users []models.User
	_ = cursor.All(context.TODO(), &users)

	return c.JSON(users)
}

func UpdateUser(c fiber.Ctx) error {

	id := c.Params("id")

	update := map[string]interface{}{
		"$set": map[string]interface{}{
			"name": c.FormValue("name"),
		},
	}

	collection := config.DB.Collection("users")

	_, err := collection.UpdateByID(context.TODO(), id, update)

	if err != nil {
		return err
	}

	return c.JSON(map[string]interface{}{"message": "User Updated"})
}

func DeleteUser(c fiber.Ctx) error {

	id := c.Params("id")

	collection := config.DB.Collection("users")

	_, err := collection.DeleteOne(context.TODO(), map[string]interface{}{
		"_id": id,
	})

	if err != nil {
		return err
	}

	return c.JSON("Deleted")
}
