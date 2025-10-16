package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Todo struct {
	//MongoDB stores its data in the form of bson - binary json
	ID primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"` 
	Completed bool `json:"completed"`
	Body string `json:"body"`
}
//Pointer to the mongo collection
var collection *mongo.Collection

func main() {
	fmt.Println("hello world")

	if os.Getenv("ENV") != "production" {
		//Load the .env file if not in production
		err := godotenv.Load(".env")
		if err != nil {
			log.Fatal("Error loading .env file:", err)
		}
	}
	MONGODB_URI := os.Getenv("MONGODB_URI")
	//Connecting to MongoDB - Configuration settings
	clientOptions := options.Client().ApplyURI(MONGODB_URI)
	//context.Background is something you create when you want to have any cancellations or timeouts
	client, err := mongo.Connect(context.Background(), clientOptions)

	if err != nil {
		log.Fatal("Error connecting to MongoDB",err)
	}

	defer client.Disconnect(context.Background())

	err = client.Ping(context.Background(), nil)

	if err != nil {
		log.Fatal("Error pinging MongoDB",err)
	}

	fmt.Println("Connected to MongoDB Atlas")

	//A collection is analogous to a table in a relational database system. 
	//This is what collection we want to connect to and from what database
	collection = client.Database("golang_db").Collection("todos")

	app := fiber.New()

	// app.Use(cors.New(cors.Config{
	// 	AllowOrigins: "http://localhost:5173",
	// 	AllowHeaders: "Origin,Content-Type,Accept",
	// }))

	app.Get("/api/todos", getTodos)
	app.Post("/api/todos", createTodo)
	app.Patch("/api/todos/:id", updateTodo)
	app.Delete("/api/todos/:id", deleteTodo)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	if os.Getenv("ENV") == "production" {
		app.Static("/", "./client/dist")
	}

	log.Fatal(app.Listen("0.0.0.0:" + port))

}

//Before we directly passed a function into GET, but here were defining it seperately
//This is a Go function that retrieves all todos from a MongoDB database and 
//returns them as JSON through a Fiber web framework endpoint
func getTodos(c *fiber.Ctx) error {
	var todos []Todo
	//passing filters to find specific things in the database
	//Here we dont pass any filters because we want everything to be returned, but if we did
	//we pass it in bson.M{}
	//when you execute a query in MongoDB it returns a cursor, which is essentially a pointer to the result set

	cursor, err := collection.Find(context.Background(), bson.M{})

	if err != nil {
		return err
	}

	//closing the cursor when the function is done
	//defer is a keyword used to postpone the execution of a function call until the surrounding function completes
	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()){
		var todo Todo
		if err := cursor.Decode(&todo); err != nil {
			return err
		}
		todos = append(todos, todo)
	}

	return c.JSON(todos)
}

func createTodo(c *fiber.Ctx) error {
	todo := new(Todo)

	if err := c.BodyParser(todo); err != nil {
		return err
	}

	if todo.Body == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Todo body cannot be empty"})
	}

	insertResult, err := collection.InsertOne(context.Background(), todo)
	if err != nil {
		return err
	}

	todo.ID = insertResult.InsertedID.(primitive.ObjectID)

	return c.Status(201).JSON(todo)
}

func updateTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	//the above id is the id that the users pass in via the http request URL,
	//the id below converts the above id into that of type primitive.ObjectID sothat we can search it accordingly
	//(since the id is in primitive.objectID)
	objectID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error":"Invalid todo ID"})
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{"$set":bson.M{"completed":true}}

	_,err = collection.UpdateOne(context.Background(), filter, update)

	if err != nil {
		return err
	}
	return c.Status(200).JSON(fiber.Map{"success":true})
}

func deleteTodo(c *fiber.Ctx) error {
	id := c.Params("id")

	objectID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid Todo ID"})
	}

	filter := bson.M{"_id": objectID}
	_, err = collection.DeleteOne(context.Background(), filter)

	if err != nil {
		return err
	}

	return c.Status(200).JSON(fiber.Map{"success": true})
}
