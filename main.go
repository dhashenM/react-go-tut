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
	Completed bool `json:"completed"`
	Body string `json:"body"`
}

func main() {
	fmt.Println("Hello World")
	//"fiber.New()" creates a new Fiber application instance with "app".
	app := fiber.New()

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	PORT := os.Getenv("PORT")

	todos := []Todo{}

	//app.Get registers a new GET route in your Fiber web app.
	//"/" is the path → this is the root URL (e.g. http://localhost:4000/).
	//The second argument is a handler function that runs whenever a request is made to that route.
	//This is the route handler function which takes c *fiber.Ctx:
	//c = the context object for the current request/response.
	//Through c, you can access request data (query params, body, headers) and send a response back.
	//It’s the “glue” between the HTTP request and your code.
	//c.Status(200).JSON(...)
	//c.Status(200) sets the HTTP status code to 200 OK.
	//.JSON(fiber.Map{"msg": "hello world"}) sends a JSON response back to the client:
	//“When someone visits GET /, respond with {"msg": "hello world"} as JSON, with HTTP status code 200.”
	//Go Maps are key-value collections

	//Display the todos
	app.Get("/api/todos", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(todos)
	})

	//Create a todo
	app.Post("/api/todos", func(c *fiber.Ctx) error{
		todo := &Todo{}
		//c.BodyParser(todo) takes the JSON from the request body and fills in the todo struct
		//BodyParser expects a pointer so it can modify the struct directly (fill in values).
		//the way of writing this code is a shorthand for:
		// err := c.BodyParser(todo)
		// if err != nil {
		// 	return err
		// }
		//c.BodyParser(todo) says "Okay, I’ll take the JSON and put the values inside that struct at the address you gave me."
		if err := c.BodyParser(todo); err != nil{
			return err
		}
		//Ensures the Body field isn’t empty.
		// If it’s empty, return an HTTP 400 Bad Request with an error message in JSON
		if todo.Body == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Todo body is required"})
		}

		todo.ID = len(todos) + 1
		todos = append(todos, *todo)
		
		//Sends back the newly created todo as JSON, with HTTP 201 Created.
		return c.Status(201).JSON(todo)
	})

	//update a todo
	app.Patch("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos[i].Completed = true
				return c.Status(200).JSON(todos[i])
			}
		}

		return c.Status(404).JSON(fiber.Map{"error": "Todo not found"})
	})

	//delete a todo
	app.Delete("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				// append(slice, x) expects elements, not another slice
				//the variadic operator (...) breaks the slice down into elements
				// So if todos[i+1:] is [a, b, c], it becomes append(slice, a, b, c)
				todos = append(todos[:i], todos[i+1:]...)
				return c.Status(200).JSON(fiber.Map{"success": "true"})
			}  
		}

		return c.Status(404).JSON(fiber.Map{"error": "Todo not found"})
	})

	//app.Listen(":4000") starts the Fiber server and tells it to listen for HTTP requests on port 4000.
	//app.Listen(...) returns an error if something goes wrong (like the port is already in use).
	//log.Fatal(...) is used to print that error to the log and immediately stop the program.
	log.Fatal(app.Listen(":" + PORT))
}
