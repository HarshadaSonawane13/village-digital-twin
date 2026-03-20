package main

import "github.com/gin-gonic/gin"

func main() {

	InitDB()

	r := gin.Default()

	r.GET("/areas", GetAreas)
	r.POST("/simulate", Simulate)

	r.Run(":8080")
}
