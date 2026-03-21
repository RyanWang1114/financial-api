package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func main1(){
	r:= gin.Default()

	r.GET("/ping", func(c *gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	//NEW: /hello/:name endpoint
	//This captures a parameter form the URL
	r.GET("/hello/:name", func(c *gin.Context){
		name:= c.Param("name")

		c.JSON(http.StatusOK, gin.H{
			"message": "Hello" + name,
		})
	})

	r.Run(":8080");
}


