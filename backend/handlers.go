package main

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// 🔷 GET AREAS API WITH VILLAGE FILTERING
func GetAreas(c *gin.Context) {

	village := c.Query("village")

	houses, err := FetchHouses()
	if err != nil {
		log.Println("ERROR FetchHouses:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch data",
		})
		return
	}

	areas := ProcessData(houses)

	// Filter by village if provided
	if village != "" {
		var filtered []Area
		for _, area := range areas {
			if strings.Contains(strings.ToLower(area.VillageName), strings.ToLower(village)) {
				filtered = append(filtered, area)
			}
		}
		c.JSON(http.StatusOK, filtered)
		return
	}

	c.JSON(http.StatusOK, areas)
}

// 🔷 SIMULATION API ⭐
func Simulate(c *gin.Context) {

	var req struct {
		AreaID       string   `json:"area_id"`
		Improvements []string `json:"improvements"`
	}

	// Parse request
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	// Fetch and process data
	houses, err := FetchHouses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch data",
		})
		return
	}

	areas := ProcessData(houses)

	// Apply simulation
	for i := range areas {

		if areas[i].AreaID == req.AreaID {

			// Apply improvements
			for _, imp := range req.Improvements {

				if imp == "water" {
					areas[i].Water = 1
				}

				if imp == "drainage" {
					areas[i].Drainage = 1
				}

				if imp == "road" {
					areas[i].Road = 1
				}

				if imp == "cleanliness" {
					areas[i].Cleanliness = 2
				}
			}

			// 🔥 Recalculate Development Score
			areas[i].DevelopmentScore =
				(areas[i].Water +
					areas[i].Drainage +
					areas[i].Road +
					areas[i].Cleanliness) * 25

			// 🔥 Update Category
			if areas[i].DevelopmentScore > 80 {
				areas[i].Category = "developed"
			} else if areas[i].DevelopmentScore > 50 {
				areas[i].Category = "semi-developed"
			} else {
				areas[i].Category = "underdeveloped"
			}
		}
	}

	// Return updated result
	c.JSON(http.StatusOK, areas)
}
