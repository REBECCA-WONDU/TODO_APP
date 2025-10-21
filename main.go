package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)

type Todo struct {
	ID        int    `json:"id"`
	Completed bool   `json:"completed"`
	Body      string `json:"body"`
}

func main() {
	fmt.Println("hello world champions")

	app := fiber.New()

	// This is your in-memory todos slice
	todos := []Todo{}

	// Root route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"msg": "hello world"})
	})

	// POST /api/todos - Add a new todo
	app.Post("/api/todos", func(c *fiber.Ctx) error {
		todo := Todo{} // single Todo, not slice

		if err := c.BodyParser(&todo); err != nil {
			return err
		}

		todo.ID = len(todos) + 1 // simple ID generator
		todos = append(todos, todo)

		return c.Status(201).JSON(todo)
	})

	log.Fatal(app.Listen(":4000"))
}
