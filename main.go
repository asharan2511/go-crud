package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/asharan2511/go-crud/controllers"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)


var collection *mongo.Collection

func main() {

	fmt.Println("Hello World")
	err:= godotenv.Load(".env")

	if err!=nil {
		log.Fatal("Something went wrong while loading the environment Variables")
	}

	MONGO_URI := os.Getenv("MONGO_URI")
	clientOptions := options.Client().ApplyURI(MONGO_URI)
	client,err := mongo.Connect(context.Background(),clientOptions)

	if err!= nil {
		log.Fatal(err)
	}

	defer client.Disconnect(context.Background())

	err = client.Ping(context.Background(),nil)

	if err!=nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to MONGODB ATLAS")

	collection = client.Database("go-crud").Collection("todos")

	app:= fiber.New()
	controllers.Collection = collection

	 app.Get("/api/todos",controllers.GetTodos)
	 app.Post("/api/create-todos",controllers.CreateTodo)
	 app.Patch("/api/update-todos/:id",controllers.UpdateTodo)
	app.Delete("/api/delete-todos/:id",controllers.DeleteTodo)

	PORT := os.Getenv("PORT")

	if PORT == "" {
		PORT="5000"
	}
	log.Fatal(app.Listen(":" + PORT))

}