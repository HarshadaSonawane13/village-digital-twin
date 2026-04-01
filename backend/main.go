package main

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	InitDB()

	r := gin.Default()

	// 🔥 ✅ CORS MIDDLEWARE (IMPORTANT)
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:5174"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 🔷 ROUTES
	r.GET("/areas", GetAreas)
	r.POST("/simulate", Simulate)
	r.GET("/solution", GetSolution)
	r.GET("/api/water-solution", GetWaterSolution)
	r.GET("/api/toilet-solution", GetToiletSolution)
	r.GET("/api/scheme-coverage", GetSchemeCoverage)
	r.GET("/api/scheme-status", GetSchemeStatus)
	r.GET("/api/houses", GetHouses)

	r.Run(":8080")
}
