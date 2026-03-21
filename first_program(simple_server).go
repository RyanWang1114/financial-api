package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	//create a gin router instance
	//:= is the short declaration syntax (automatically refers to the type)
	//gin.Default() creates a router with 2 userful middleware:
	// 1. Logger middleware - logs every request
	// 2. Recovery middleware - prevents crashes from panics
	r := gin.Default()
	//Define a route for GET requests
	//Syntax: r.HTTP_METHOD("path", handlerFunction)
	//This means, when a user sends a GET request to "/ping", run the function below:
	r.GET("/ping", func(c *gin.Context) {
		//c *gin.context is the request context
		//It contains:
		// -All request information(parameters, headers, bodys, etc);
		// -Methods for sending responds(JSON, HTML, etc.)

		//c.JSON() sends a JSON response back to the client
		// Parameter1: HTTP Status code(200 means success)
		// Parameter2: The data to return , gin.H is a shortcut for creating a JSON object
		// gin.H{"key": "value"} will be converted into key: value in JSON
		c.JSON(http.StatusOK, gin.H{
			"message": "pong", //client will see: {"message": "pong"}
		})

	})
	r.Run(":8080")
}
