package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)


type Todo struct {
	ID int `json:"id"`
	completed bool `json:"completed"`
	Body string `json:"body"`

}

func main() {
	fmt.Println("Hello world ")

	app:= fiber.New()

	todos := []Todo{}
	err:= godotenv.Load(".env")

	if err!= nil {
		log.Fatal("Error loading  .env file")
	}

	PORT:= os.Getenv("PORT")



	// creating a get route

	app.Get("/", func(c *fiber.Ctx) error {

		return c.Status(200).JSON(todos)

	})

	// create a todo


	app.Post("/api/todos", func(c *fiber.Ctx) error {

		todo:= &Todo{} // default values {id:0, completed:false,body:""}

		if err:=c.BodyParser(todo); err!=nil {
			return err
		}

		if todo.Body==""{
			return c.Status(400).JSON(fiber.Map{"error":"Todo body is required"})

		}

		todo.ID = len(todos)+1
		todos = append(todos, *todo)

		return c.Status(201).JSON(todo)
	})

	//update todo
	app.Patch("/api/todos/:id", func(c *fiber.Ctx) error {
		id:= c.Params("id")
		for i, todo := range todos {
			if fmt.Sprint( todo.ID ) == id {
				todos[i].completed = true

				return c.Status(200).JSON(todos[i])
			}
		}

		return c.Status(400).JSON(fiber.Map{"error":"invalid id"})
	})

	//delete a todo

	app.Delete("/api/delete-todos/:id",func(c *fiber.Ctx) error {
		id:= c.Params("id")

		for i, todo:= range todos {
			if(fmt.Sprint(todo.ID)==id) {
				todos := append(todos[:i],todos[i+1:]...)

				return c.Status(200).JSON(todos)
			} 
		}
		return c.Status(400).JSON(fiber.Map{"error":"Something went wrong!"})
	})


	log.Fatal(app.Listen(":" + PORT))
}