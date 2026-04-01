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

	if village != "" {
		var filteredHouses []House
		for _, house := range houses {
			if strings.Contains(strings.ToLower(house.VillageName), strings.ToLower(village)) {
				filteredHouses = append(filteredHouses, house)
			}
		}

		facilities, facilityErr := GetFacilities(village)
		if facilityErr != nil {
			log.Println("ERROR GetFacilities:", facilityErr)
			facilities = []Facility{}
		}
		areas, issueLocations, issueCounts, issues := ProcessData(filteredHouses, facilities)
		c.JSON(http.StatusOK, gin.H{
			"areas":           areas,
			"issue_locations": issueLocations,
			"issue_counts":    issueCounts,
			"issues":          issues,
			"facilities":      facilities,
		})
		return
	}

	facilities, facilityErr := GetFacilities("")
	if facilityErr != nil {
		log.Println("ERROR GetFacilities:", facilityErr)
		facilities = []Facility{}
	}
	areas, issueLocations, issueCounts, issues := ProcessData(houses, facilities)
	c.JSON(http.StatusOK, gin.H{
		"areas":           areas,
		"issue_locations": issueLocations,
		"issue_counts":    issueCounts,
		"issues":          issues,
		"facilities":      facilities,
	})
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

	facilities, facilityErr := GetFacilities("")
	if facilityErr != nil {
		log.Println("ERROR GetFacilities:", facilityErr)
		facilities = []Facility{}
	}

	areas, _, _, _ := ProcessData(houses, facilities)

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

// 🔷 SOLUTION API ⭐ — Generates solution for a selected issue
func GetSolution(c *gin.Context) {
	issue := c.Query("issue")
	village := c.Query("village")

	if issue == "" || village == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing issue or village parameter",
		})
		return
	}

	houses, err := FetchHouses()
	if err != nil {
		log.Println("ERROR FetchHouses:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch data",
		})
		return
	}

	// Filter houses for village
	var villageHouses []House
	for _, house := range houses {
		if strings.Contains(strings.ToLower(house.VillageName), strings.ToLower(village)) {
			villageHouses = append(villageHouses, house)
		}
	}

	facilities, facilityErr := GetFacilities(village)
	if facilityErr != nil {
		log.Println("ERROR GetFacilities:", facilityErr)
		facilities = []Facility{}
	}

	solution := GenerateSolution(issue, villageHouses, facilities, village)

	c.JSON(http.StatusOK, solution)
}

func GetWaterSolution(c *gin.Context) {
	village := c.Query("village")
	if village == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing village parameter",
		})
		return
	}

	houses, err := FetchHouses()
	if err != nil {
		log.Println("ERROR FetchHouses:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch data",
		})
		return
	}

	var villageHouses []House
	for _, house := range houses {
		if strings.Contains(strings.ToLower(house.VillageName), strings.ToLower(village)) {
			villageHouses = append(villageHouses, house)
		}
	}

	facilities, facilityErr := GetFacilities(village)
	if facilityErr != nil {
		log.Println("ERROR GetFacilities:", facilityErr)
		facilities = []Facility{}
	}

	solution := GenerateSolution("Low Drinking Water Coverage", villageHouses, facilities, village)
	if solution.WaterAnalysis == nil {
		c.JSON(http.StatusOK, WaterAnalysis{})
		return
	}

	c.JSON(http.StatusOK, solution.WaterAnalysis)
}

func GetToiletSolution(c *gin.Context) {
	village := c.Query("village")
	if village == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing village parameter",
		})
		return
	}

	houses, err := FetchHouses()
	if err != nil {
		log.Println("ERROR FetchHouses:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch data",
		})
		return
	}

	var villageHouses []House
	for _, house := range houses {
		if strings.Contains(strings.ToLower(house.VillageName), strings.ToLower(village)) {
			villageHouses = append(villageHouses, house)
		}
	}

	facilities, facilityErr := GetFacilities(village)
	if facilityErr != nil {
		log.Println("ERROR GetFacilities:", facilityErr)
		facilities = []Facility{}
	}

	solution := GenerateSolution("Low Toilet Coverage", villageHouses, facilities, village)
	if solution.ToiletAnalysis == nil {
		c.JSON(http.StatusOK, ToiletAnalysis{})
		return
	}

	c.JSON(http.StatusOK, solution.ToiletAnalysis)
}

func GetSchemeCoverage(c *gin.Context) {
	village := strings.TrimSpace(c.Query("village"))
	if village == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing village parameter",
		})
		return
	}

	houses, err := FetchHouses()
	if err != nil {
		log.Println("ERROR FetchHouses:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch data",
		})
		return
	}

	villageKey := strings.ToLower(village)
	filtered := make([]House, 0, len(houses))
	for _, house := range houses {
		if strings.Contains(strings.ToLower(house.VillageName), villageKey) {
			filtered = append(filtered, house)
		}
	}

	coverage := ComputeSchemeCoverage(filtered)
	c.JSON(http.StatusOK, SchemeCoverageResponse{
		Schemes: coverage,
	})
}

func GetSchemeStatus(c *gin.Context) {
	village := strings.TrimSpace(c.Query("village"))
	if village == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing village parameter",
		})
		return
	}

	houses, err := FetchHouses()
	if err != nil {
		log.Println("ERROR FetchHouses:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch data",
		})
		return
	}

	villageKey := strings.ToLower(village)
	filtered := make([]House, 0, len(houses))
	for _, house := range houses {
		if strings.Contains(strings.ToLower(house.VillageName), villageKey) {
			filtered = append(filtered, house)
		}
	}

	status := ComputeSchemeStatus(filtered)
	c.JSON(http.StatusOK, SchemeStatusResponse{
		Schemes: status,
	})
}

// 🔷 GET HOUSES API - RETURNS FULL SURVEY DATA FOR CLIENT-SIDE FILTERING
func GetHouses(c *gin.Context) {
	village := c.Query("village")

	houses, err := FetchHouses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch houses",
		})
		return
	}

	if village != "" {
		var filteredHouses []House
		for _, house := range houses {
			if strings.Contains(strings.ToLower(house.VillageName), strings.ToLower(village)) {
				filteredHouses = append(filteredHouses, house)
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"houses": filteredHouses,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"houses": houses,
	})
}
