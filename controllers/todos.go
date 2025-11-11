package controllers

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var Collection *mongo.Collection

type Todo struct {
	ID        primitive.ObjectID    `json:"id,omitempty" bson:"_id,omitempty"`
	Completed bool   `json:"completed"`
	Body      string `json:"body"`
}

func GetTodos(c *fiber.Ctx) error {
	var todos []Todo

	// cursor points to the document retured by the mongodb
	cursor,err := Collection.Find(context.Background(), bson.M{})

	fmt.Print(cursor)
	if err!=nil {
		return err
	}

	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var todo Todo
		if err:= cursor.Decode(&todo); err!=nil {
			return err
		}

		todos = append(todos,todo)
	}

	return c.JSON(todos)
}

func CreateTodo(c *fiber.Ctx) error {

	todo:= new(Todo) // this will create the default todo struct
	if err:=c.BodyParser(todo); err!=nil { // it will fill the values
		return err
	}

	if(todo.Body==""){
		return c.Status(400).JSON(fiber.Map{"error":"Body cannot be empty"})
	}

	insertResult,err :=Collection.InsertOne(context.Background(),todo)

	todo.ID = insertResult.InsertedID.(primitive.ObjectID)

	if err!=nil {
		return err
	}

	fmt.Println(insertResult)

	return c.Status(201).JSON(todo)
}

func UpdateTodo(c *fiber.Ctx) error {
	id:= c.Params("id")
	objectId , err := primitive.ObjectIDFromHex(id)

	if err!=nil {
		return c.Status(400).JSON(fiber.Map{"error":"Invalid todo ID"})
	}
	filter:= bson.M{"_id":objectId}
	update:= bson.A{
		bson.M{
			"$set":bson.M{
				"completed": bson.M{
					"$not":"$completed",
				},
			},
		},
	}

	Result , err := Collection.UpdateOne(context.Background(),filter,update)
	fmt.Print(Result)

	if err!=nil {
		return c.Status(400).JSON(fiber.Map{"error":"Failed to pudate!"})
	}

	return c.Status(200).JSON("Updated Successfully")
}

func DeleteTodo(c *fiber.Ctx) error {
	id:= c.Params("id")

	objectId,err:= primitive.ObjectIDFromHex(id)

	_, err = Collection.DeleteOne(context.Background(),bson.M{"_id":objectId})

	if err!= nil {
		return err
	}

	return c.Status(200).JSON(fiber.Map{"success":"Deleted Successfully"})
}