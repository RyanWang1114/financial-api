package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func newRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.GET("/hello/:name", func(c *gin.Context) {
		// Keep the original optional query override while using the path by default.
		name := c.DefaultQuery("name", c.Param("name"))

		c.JSON(http.StatusOK, gin.H{
			"message": "Hello " + name,
		})
	})

	return r
}

func main() {
	if err := newRouter().Run(":8081"); err != nil {
		log.Fatal(err)
	}
}
