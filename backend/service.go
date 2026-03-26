package main

import (
	"fmt"
	"math"
	"strings"
)

func GetFacilities(village string) ([]Facility, error) {
	query := `
		SELECT name, type, latitude, longitude
		FROM facilities
	`
	args := []any{}

	village = strings.TrimSpace(village)
	if village != "" {
		query += " WHERE village = ?"
		args = append(args, village)
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Facility
	for rows.Next() {
		var f Facility
		if err := rows.Scan(&f.Name, &f.Type, &f.Lat, &f.Lng); err != nil {
			return nil, err
		}
		list = append(list, f)
	}

	return list, nil
}

func FetchHouses() ([]House, error) {

	rows, err := db.Query(`

	SELECT 
		h.house_id,
		h.lat,
		h.lng,
		COALESCE(h.village_id,0),
		h.members,

		COALESCE(s.water,0),
		COALESCE(s.drainage,0),
		COALESCE(s.road,0),
		COALESCE(s.cleanliness,0),

		COALESCE(s.drinking_water,0),
		COALESCE(s.tap_water,0),
		COALESCE(s.toilet,0),
		COALESCE(s.soakpit,0),
		COALESCE(s.electricity,0),
		COALESCE(s.access_road,0),
		COALESCE(s.road_missing,0),
		COALESCE(s.school_available,0),
		COALESCE(s.anganwadi_available,0),
		COALESCE(s.hospital_distance,0),
		COALESCE(s.kutcha_house,0),
		COALESCE(s.pmay_needed,0),
		COALESCE(v.village_name,'Unknown'),
		COALESCE(v.lat,h.lat),
		COALESCE(v.lng,h.lng)

	FROM houses h

	LEFT JOIN survey s
	ON h.house_id = s.house_id
	
	LEFT JOIN villages v
	ON h.village_id = v.village_id

	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var houses []House

	for rows.Next() {

		var h House

		err := rows.Scan(
			&h.HouseID,
			&h.Lat,
			&h.Lng,
			&h.VillageID,
			&h.Members,

			&h.Water,
			&h.Drainage,
			&h.Road,
			&h.Cleanliness,

			&h.DrinkingWater,
			&h.TapWater,
			&h.Toilet,
			&h.Soakpit,
			&h.Electricity,
			&h.AccessRoad,
			&h.RoadMissing,
			&h.SchoolAvailable,
			&h.AnganwadiAvailable,
			&h.HospitalDistance,
			&h.KutchaHouse,
			&h.PmayNeeded,
			&h.VillageName,
			&h.VillageLat,
			&h.VillageLng,
		)

		if err != nil {
			return nil, err
		}

		houses = append(houses, h)
	}

	return houses, nil
}

// 🔷 STEP 2: CREATE AREA ID (CLUSTERING)
func getAreaID(lat, lng float64) string {

	return fmt.Sprintf(
		"%d_%d",
		int(lat*1000),
		int(lng*1000),
	)
}

// 🔷 STEP 3: CREATE SMALL POLYGON
func createPolygon(lat, lng float64) [][]float64 {

	size := 0.0002

	return [][]float64{

		{lng, lat},

		{lng + size, lat},

		{lng + size, lat + size},

		{lng, lat + size},
	}
}

// 🔷 STEP 4: MAIN DIGITAL TWIN LOGIC WITH EXTENDED SURVEY DATA
func ProcessData(houses []House) ([]Area, map[string][]IssueLocation, map[string]int) {

	// 🔥 BUILD ISSUE COUNTS DIRECTLY FROM SURVEY VALUES
	issueCounts := map[string]int{
		"Low Toilet Coverage":         0,
		"Low Drinking Water Coverage": 0,
		"No Electricity Access":       0,
		"Poor Wastewater Management":  0,
		"Poor Road Connectivity":      0,
		"Housing Infrastructure Need": 0,
		"Anganwadi Gap":               0,
		"School Gap":                  0,
	}

	// 🔥 BUILD ISSUE LOCATIONS DIRECTLY FROM HOUSES (NO AREA GROUPING)
	issueLocations := map[string][]IssueLocation{
		"Low Toilet Coverage":         {},
		"Low Drinking Water Coverage": {},
		"No Electricity Access":       {},
		"Poor Wastewater Management":  {},
		"Poor Road Connectivity":      {},
		"Housing Infrastructure Need": {},
		"Anganwadi Gap":               {},
		"School Gap":                  {},
	}

	for _, h := range houses {
		lat := h.Lat
		lng := h.Lng

		// Toilet issue: check only Toilet field
		if h.Toilet == 0 {
			issueCounts["Low Toilet Coverage"]++
			issueLocations["Low Toilet Coverage"] = append(
				issueLocations["Low Toilet Coverage"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Drinking water issue: check only DrinkingWater field
		if h.DrinkingWater == 0 {
			issueCounts["Low Drinking Water Coverage"]++
			issueLocations["Low Drinking Water Coverage"] = append(
				issueLocations["Low Drinking Water Coverage"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Electricity issue: check only Electricity field
		if h.Electricity == 0 {
			issueCounts["No Electricity Access"]++
			issueLocations["No Electricity Access"] = append(
				issueLocations["No Electricity Access"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Wastewater issue: check only Drainage field
		if h.Drainage == 0 {
			issueCounts["Poor Wastewater Management"]++
			issueLocations["Poor Wastewater Management"] = append(
				issueLocations["Poor Wastewater Management"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Road issue: check only AccessRoad field
		if h.AccessRoad == 0 {
			issueCounts["Poor Road Connectivity"]++
			issueLocations["Poor Road Connectivity"] = append(
				issueLocations["Poor Road Connectivity"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Housing issue: check only KutchaHouse field
		if h.KutchaHouse == 1 {
			issueCounts["Housing Infrastructure Need"]++
			issueLocations["Housing Infrastructure Need"] = append(
				issueLocations["Housing Infrastructure Need"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Anganwadi issue
		if h.AnganwadiAvailable == 0 {
			issueCounts["Anganwadi Gap"]++
			issueLocations["Anganwadi Gap"] = append(
				issueLocations["Anganwadi Gap"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// School issue
		if h.SchoolAvailable == 0 {
			issueCounts["School Gap"]++
			issueLocations["School Gap"] = append(
				issueLocations["School Gap"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}
	}

	fmt.Println("=== Issue Counts (Direct from Houses) ===")
	for issueKey, count := range issueCounts {
		fmt.Printf("%s → %d houses\n", issueKey, count)
	}
	fmt.Println("==========================================")

	// 🔥 AREA CLUSTERING LOGIC (SEPARATE FROM ISSUE LOCATIONS)
	areaMap := make(map[string]*Area)
	villageStats := make(map[int]*struct {
		Population          int
		Households          int
		MaxSchoolAvailable  int
		MaxAnganwadiAvail   int
		HospitalDistanceSum float64
		HospitalSamples     int
		VillageName         string
		VillageLat          float64
		VillageLng          float64
	})

	for _, h := range houses {

		if _, exists := villageStats[h.VillageID]; !exists {
			villageStats[h.VillageID] = &struct {
				Population          int
				Households          int
				MaxSchoolAvailable  int
				MaxAnganwadiAvail   int
				HospitalDistanceSum float64
				HospitalSamples     int
				VillageName         string
				VillageLat          float64
				VillageLng          float64
			}{
				VillageName: h.VillageName,
				VillageLat:  h.VillageLat,
				VillageLng:  h.VillageLng,
			}
		}

		vs := villageStats[h.VillageID]
		vs.Population += h.Members
		vs.Households++
		if h.SchoolAvailable > vs.MaxSchoolAvailable {
			vs.MaxSchoolAvailable = h.SchoolAvailable
		}
		if h.AnganwadiAvailable > vs.MaxAnganwadiAvail {
			vs.MaxAnganwadiAvail = h.AnganwadiAvailable
		}
		vs.HospitalDistanceSum += h.HospitalDistance
		vs.HospitalSamples++

		id := getAreaID(h.Lat, h.Lng)

		if _, exists := areaMap[id]; !exists {

			areaMap[id] = &Area{

				AreaID: id,

				Coordinates: createPolygon(
					h.Lat,
					h.Lng,
				),

				VillageName: h.VillageName,
				VillageID:   h.VillageID,

				FacilityLocations: FacilityLocations{
					Schools:    []FacilityLocation{},
					Hospitals:  []FacilityLocation{},
					Anganwadis: []FacilityLocation{},
				},

				FacilityGaps: FacilityGaps{},

				IssueCounts: map[string]int{},
			}
		}

		a := areaMap[id]

		// 🔥 POPULATION
		a.Population += h.Members

		// 🔥 SURVEY DATA
		a.Water += h.Water

		a.Drainage += h.Drainage

		a.Road += h.Road

		a.Cleanliness += h.Cleanliness

		a.Count++
	}

	var areas []Area

	for _, a := range areaMap {

		// 🔥 NORMALIZE VALUES
		a.Water = a.Water / float64(a.Count)

		a.Drainage = a.Drainage / float64(a.Count)

		a.Road = a.Road / float64(a.Count)

		a.Cleanliness = a.Cleanliness / float64(a.Count)

		// 🔥 DEVELOPMENT SCORE
		a.DevelopmentScore =
			(a.Water +
				a.Drainage +
				a.Road +
				a.Cleanliness) / 4 * 100

		// 🔥 CATEGORY
		if a.DevelopmentScore > 80 {

			a.Category = "developed"

		} else if a.DevelopmentScore > 50 {

			a.Category = "semi-developed"

		} else {

			a.Category = "underdeveloped"
		}

		// 🔥 RISK SCORE
		risk := 0

		if a.Population > 8 {

			risk += 2
		}

		if a.Drainage < 0.5 {

			risk += 3
		}

		if a.Cleanliness < 1 {

			risk += 3
		}

		a.RiskScore = risk

		// 🔥 REAL DB-DRIVEN ISSUE DETECTION
		// Water issue
		if a.Water < 0.5 {
			a.IssueCounts["Low Drinking Water Coverage"] = a.Count
			a.Issues = append(
				a.Issues,
				"Low Drinking Water Coverage",
			)
		}

		// Sanitation / Toilet issue
		if a.Drainage < 0.5 {
			a.IssueCounts["Low Toilet Coverage"] = a.Count
			a.Issues = append(
				a.Issues,
				"Low Toilet Coverage",
			)
		}

		// Wastewater management issue
		if a.Drainage < 0.3 {
			a.IssueCounts["Poor Wastewater Management"] = a.Count
			a.Issues = append(
				a.Issues,
				"Poor Wastewater Management",
			)
		}

		// Electricity issue
		if a.Water < 0.3 {
			a.IssueCounts["No Electricity Access"] = a.Count
			a.Issues = append(
				a.Issues,
				"No Electricity Access",
			)
		}

		// Road connectivity issue
		if a.Road < 0.5 {
			a.IssueCounts["Poor Road Connectivity"] = a.Count
			a.Issues = append(
				a.Issues,
				"Poor Road Connectivity",
			)
		}

		// Housing issue
		if a.Cleanliness < 0.5 {
			a.IssueCounts["Housing Infrastructure Need"] = a.Count
			a.Issues = append(
				a.Issues,
				"Housing Infrastructure Need",
			)
		}

		vs := villageStats[a.VillageID]

		if vs != nil {
			requiredAnganwadi := int(math.Ceil(float64(vs.Population) / 1000.0))
			requiredSchool := int(math.Ceil(float64(vs.Households) / 400.0))

			anganwadiGap := requiredAnganwadi - vs.MaxAnganwadiAvail
			if anganwadiGap < 0 {
				anganwadiGap = 0
			}

			schoolGap := requiredSchool - vs.MaxSchoolAvailable
			if schoolGap < 0 {
				schoolGap = 0
			}

			hospitalGap := 0
			if vs.HospitalSamples > 0 {
				avgHospitalDistance := vs.HospitalDistanceSum / float64(vs.HospitalSamples)
				if avgHospitalDistance > 5 {
					hospitalGap = 1
				}
			}

			a.FacilityGaps = FacilityGaps{
				AnganwadiGap: anganwadiGap,
				SchoolGap:    schoolGap,
				HospitalGap:  hospitalGap,
			}

			if anganwadiGap > 0 {
				a.Issues = append(a.Issues, "Anganwadi Gap")
				a.IssueCounts["Anganwadi Gap"] = anganwadiGap
				a.FacilityLocations.Anganwadis = []FacilityLocation{{
					Lat:  vs.VillageLat,
					Lng:  vs.VillageLng,
					Name: "Anganwadi Needed",
				}}
			}

			if schoolGap > 0 {
				a.Issues = append(a.Issues, "School Gap")
				a.IssueCounts["School Gap"] = schoolGap
				a.FacilityLocations.Schools = []FacilityLocation{{
					Lat:  vs.VillageLat,
					Lng:  vs.VillageLng,
					Name: "School Needed",
				}}
			}

			if hospitalGap > 0 {
				a.Issues = append(a.Issues, "Hospital Access Gap")
				a.IssueCounts["Hospital Access Gap"] = hospitalGap
				a.FacilityLocations.Hospitals = []FacilityLocation{{
					Lat:  vs.VillageLat,
					Lng:  vs.VillageLng,
					Name: "Hospital Access Gap",
				}}
			}
		}

		// 🔥 DEDUPLICATE ISSUES
		seenIssues := make(map[string]bool)
		uniqueIssues := []string{}
		for _, issue := range a.Issues {
			if !seenIssues[issue] {
				uniqueIssues = append(uniqueIssues, issue)
				seenIssues[issue] = true
			}
		}
		a.Issues = uniqueIssues

		// 🔥 SOLUTIONS
		if a.Water < 0.5 {

			a.Solutions = append(
				a.Solutions,
				"Install water pipeline",
			)
		}

		if a.Drainage < 0.5 {

			a.Solutions = append(
				a.Solutions,
				"Build drainage network",
			)
		}

		if a.Road < 0.5 {

			a.Solutions = append(
				a.Solutions,
				"Construct road",
			)
		}

		areas = append(
			areas,
			*a,
		)
	}

	fmt.Println("=== Issue Locations Summary ===")
	for issueKey, coords := range issueLocations {
		fmt.Printf("%s → %d houses\n", issueKey, len(coords))
	}
	fmt.Println("===============================")

	return areas, issueLocations, issueCounts
}

// Helper: Calculate Euclidean distance between two coordinates
func calculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
	return math.Sqrt(math.Pow(lat1-lat2, 2) + math.Pow(lng1-lng2, 2))
}

func calculateDistanceMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadius = 6371000.0
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

func interpolatePath(startLat, startLng, endLat, endLng float64, stepMeters float64) []PathCoordinate {
	distance := calculateDistanceMeters(startLat, startLng, endLat, endLng)
	if distance <= 0 {
		return []PathCoordinate{{Lat: startLat, Lng: startLng}}
	}

	steps := int(math.Ceil(distance / stepMeters))
	if steps < 1 {
		steps = 1
	}

	coords := make([]PathCoordinate, 0, steps+1)
	for i := 0; i <= steps; i++ {
		ratio := float64(i) / float64(steps)
		coords = append(coords, PathCoordinate{
			Lat: startLat + (endLat-startLat)*ratio,
			Lng: startLng + (endLng-startLng)*ratio,
		})
	}

	return coords
}

func generatePoleCoordinates(path []PathCoordinate, stepMeters float64) []PathCoordinate {
	if len(path) < 2 {
		return []PathCoordinate{}
	}

	poles := []PathCoordinate{}
	remainingToNextPole := stepMeters

	for i := 1; i < len(path); i++ {
		start := path[i-1]
		end := path[i]
		segmentDistance := calculateDistanceMeters(start.Lat, start.Lng, end.Lat, end.Lng)
		if segmentDistance <= 0 {
			continue
		}

		travelled := 0.0
		for travelled+remainingToNextPole <= segmentDistance {
			travelled += remainingToNextPole
			ratio := travelled / segmentDistance
			poles = append(poles, PathCoordinate{
				Lat: start.Lat + (end.Lat-start.Lat)*ratio,
				Lng: start.Lng + (end.Lng-start.Lng)*ratio,
			})
			remainingToNextPole = stepMeters
		}

		remainingToNextPole -= (segmentDistance - travelled)
		if remainingToNextPole <= 0 {
			remainingToNextPole = stepMeters
		}
	}

	return poles
}

func electricitySolutionType(distanceMeters float64) string {
	if distanceMeters < 300 {
		return "grid extension"
	}
	if distanceMeters <= 600 {
		return "extended pole network"
	}
	return "new transformer recommended"
}

func generateElectricitySolution(solution *Solution, houses []House) *Solution {
	affected := []House{}
	electrified := []House{}

	for _, h := range houses {
		if h.Electricity == 0 {
			affected = append(affected, h)
		} else {
			electrified = append(electrified, h)
		}
	}

	for _, h := range affected {
		solution.AffectedHouses = append(solution.AffectedHouses, IssueLocation{Lat: h.Lat, Lng: h.Lng})
	}

	solution.Problem = fmt.Sprintf("Households without electricity access (%d households)", len(affected))

	if len(affected) == 0 {
		solution.SolutionText = "No affected households for this issue"
		solution.Impact = "N/A"
		return solution
	}

	solution.ElectricityDetails = []ElectricitySolutionHouse{}
	solution.ElectrifiedHouses = []ElectrifiedHouse{}
	for _, h := range electrified {
		solution.ElectrifiedHouses = append(solution.ElectrifiedHouses, ElectrifiedHouse{
			HouseID: h.HouseID,
			Lat:     h.Lat,
			Lng:     h.Lng,
		})
	}
	totalPoles := 0
	connectedCount := 0

	for _, h := range affected {
		detail := ElectricitySolutionHouse{
			HouseID:       h.HouseID,
			AffectedHouse: PathCoordinate{Lat: h.Lat, Lng: h.Lng},
		}

		if len(electrified) == 0 {
			detail.DistanceMeters = 0
			detail.PolesRequired = 0
			detail.SolutionType = "new transformer recommended"
			detail.ConnectionPath = []PathCoordinate{{Lat: h.Lat, Lng: h.Lng}}
			solution.ElectricityDetails = append(solution.ElectricityDetails, detail)
			continue
		}

		nearest := electrified[0]
		minDistance := calculateDistanceMeters(h.Lat, h.Lng, nearest.Lat, nearest.Lng)
		for i := 1; i < len(electrified); i++ {
			d := calculateDistanceMeters(h.Lat, h.Lng, electrified[i].Lat, electrified[i].Lng)
			if d < minDistance {
				minDistance = d
				nearest = electrified[i]
			}
		}

		connectionPath := interpolatePath(nearest.Lat, nearest.Lng, h.Lat, h.Lng, 40)
		poleCoords := generatePoleCoordinates(connectionPath, 40)
		polesRequired := int(math.Ceil(minDistance / 40.0))

		detail.NearestElectrifiedHouse = &PathCoordinate{Lat: nearest.Lat, Lng: nearest.Lng}
		detail.DistanceMeters = minDistance
		detail.PolesRequired = polesRequired
		detail.SolutionType = electricitySolutionType(minDistance)
		detail.ConnectionPath = connectionPath
		detail.PoleCoordinates = poleCoords

		solution.Connections = append(solution.Connections, Connection{
			HouseLat:     h.Lat,
			HouseLng:     h.Lng,
			FacilityLat:  nearest.Lat,
			FacilityLng:  nearest.Lng,
			Distance:     minDistance,
			FacilityName: fmt.Sprintf("House %d", nearest.HouseID),
			Color:        "#ffd400",
		})

		totalPoles += polesRequired
		connectedCount++
		solution.ElectricityDetails = append(solution.ElectricityDetails, detail)
	}

	solution.SolutionText = "Connect each affected house to the nearest electrified house using dynamic pole network."
	solution.Impact = fmt.Sprintf("%d houses analyzed, estimated %d poles required", connectedCount, totalPoles)

	return solution
}

// Helper: Find cluster center (average lat/lng) of affected houses
func findClusterCenter(houses []House) (float64, float64) {
	if len(houses) == 0 {
		return 0, 0
	}
	var sumLat, sumLng float64
	for _, h := range houses {
		sumLat += h.Lat
		sumLng += h.Lng
	}
	return sumLat / float64(len(houses)), sumLng / float64(len(houses))
}

// Helper: Find nearest facility to a given house
func findNearestFacility(house House, facilities []Facility) *Facility {
	if len(facilities) == 0 {
		return nil
	}
	nearest := &facilities[0]
	minDist := calculateDistance(house.Lat, house.Lng, nearest.Lat, nearest.Lng)
	for i := 1; i < len(facilities); i++ {
		dist := calculateDistance(house.Lat, house.Lng, facilities[i].Lat, facilities[i].Lng)
		if dist < minDist {
			minDist = dist
			nearest = &facilities[i]
		}
	}
	return nearest
}

// Helper: Get coverage radius for facility type (in degrees)
func getCoverageRadius(facilityType string) float64 {
	radiusMap := map[string]float64{
		"school":       0.01,
		"hospital":     0.03,
		"water_tank":   0.005,
		"mobile_tower": 0.02,
		"electricity":  0.003,
		"drainage":     0.01,
		"sanitation":   0.01,
		"road":         0.015,
	}
	if radius, ok := radiusMap[facilityType]; ok {
		return radius
	}
	return 0.01 // default
}

// Helper: Get issue-specific color for connections
func getIssueColor(issue string) string {
	colorMap := map[string]string{
		"Low Drinking Water Coverage": "#2f79b5", // blue
		"Low Toilet Coverage":         "#ff5ea8", // pink
		"No Electricity Access":       "#ffc107", // amber
		"Poor Road Connectivity":      "#8b6f47", // brown
		"Poor Wastewater Management":  "#795548", // dark brown
		"School Gap":                  "#4caf50", // green
		"Hospital Access Gap":         "#f44336", // red
	}
	if color, ok := colorMap[issue]; ok {
		return color
	}
	return "#999999"
}

// Helper: Filter facilities by type
func filterFacilitiesByType(facilities []Facility, types []string) []Facility {
	var filtered []Facility
	typeMap := make(map[string]bool)
	for _, t := range types {
		typeMap[t] = true
	}
	for _, f := range facilities {
		if typeMap[f.Type] {
			filtered = append(filtered, f)
		}
	}
	return filtered
}

// Main: Generate solution for an issue
func GenerateSolution(issue string, houses []House, facilities []Facility, village string) *Solution {
	solution := &Solution{
		Issue:          issue,
		AffectedHouses: []IssueLocation{},
		Connections:    []Connection{},
		Color:          getIssueColor(issue),
	}

	// Determine affected houses and relevant facility types based on issue
	affectedHouses := []House{}
	facilityTypes := []string{}
	problemText := ""

	switch issue {
	case "Low Drinking Water Coverage":
		for _, h := range houses {
			if h.DrinkingWater == 0 {
				affectedHouses = append(affectedHouses, h)
			}
		}
		facilityTypes = []string{"water_tank"}
		problemText = "Households lack access to drinking water"

	case "Low Toilet Coverage":
		for _, h := range houses {
			if h.Toilet == 0 {
				affectedHouses = append(affectedHouses, h)
			}
		}
		facilityTypes = []string{"sanitation"}
		problemText = "Households lack adequate toilet facilities"

	case "No Electricity Access":
		return generateElectricitySolution(solution, houses)

	case "Poor Road Connectivity":
		for _, h := range houses {
			if h.AccessRoad == 0 {
				affectedHouses = append(affectedHouses, h)
			}
		}
		facilityTypes = []string{"road"}
		problemText = "Households lack adequate road access"

	case "Poor Wastewater Management":
		for _, h := range houses {
			if h.Soakpit == 0 {
				affectedHouses = append(affectedHouses, h)
			}
		}
		facilityTypes = []string{"drainage"}
		problemText = "Households lack proper wastewater management"

	case "School Gap":
		for _, h := range houses {
			if h.SchoolAvailable == 0 {
				affectedHouses = append(affectedHouses, h)
			}
		}
		facilityTypes = []string{"school"}
		problemText = "School infrastructure gap in village"

	case "Hospital Access Gap":
		for _, h := range houses {
			if h.HospitalDistance > 5 {
				affectedHouses = append(affectedHouses, h)
			}
		}
		facilityTypes = []string{"hospital"}
		problemText = "Residents have poor access to hospital services"

	default:
		solution.Problem = "Unknown issue type"
		solution.SolutionText = "Unable to generate solution"
		return solution
	}

	// Add affected houses to solution
	for _, h := range affectedHouses {
		solution.AffectedHouses = append(solution.AffectedHouses, IssueLocation{
			Lat: h.Lat,
			Lng: h.Lng,
		})
	}

	solution.Problem = problemText + fmt.Sprintf(" (%d households)", len(affectedHouses))

	if len(affectedHouses) == 0 {
		solution.SolutionText = "No affected households for this issue"
		solution.Impact = "N/A"
		return solution
	}

	// Filter relevant facilities
	relevantFacilities := filterFacilitiesByType(facilities, facilityTypes)
	coverage := getCoverageRadius(facilityTypes[0])

	// Find nearest facility for each affected house and track coverage
	coveredCount := 0
	uncoveredHouses := []House{}

	for _, h := range affectedHouses {
		if len(relevantFacilities) == 0 {
			uncoveredHouses = append(uncoveredHouses, h)
			continue
		}

		nearest := findNearestFacility(h, relevantFacilities)
		dist := calculateDistance(h.Lat, h.Lng, nearest.Lat, nearest.Lng)

		solution.Connections = append(solution.Connections, Connection{
			HouseLat:     h.Lat,
			HouseLng:     h.Lng,
			FacilityLat:  nearest.Lat,
			FacilityLng:  nearest.Lng,
			Distance:     dist,
			FacilityName: nearest.Name,
			Color:        solution.Color,
		})

		if dist <= coverage {
			coveredCount++
		} else {
			uncoveredHouses = append(uncoveredHouses, h)
		}
	}

	// Suggest new facility if there are uncovered households
	if len(uncoveredHouses) > 0 {
		centerLat, centerLng := findClusterCenter(uncoveredHouses)
		solution.SuggestedFacility = &SuggestedFacility{
			Lat:             centerLat,
			Lng:             centerLng,
			Type:            facilityTypes[0],
			Reason:          fmt.Sprintf("Cover %d uncovered households", len(uncoveredHouses)),
			CoveredHouses:   coveredCount,
			UncoveredHouses: len(uncoveredHouses),
		}
		solution.SolutionText = fmt.Sprintf(
			"Connect %d households to nearest %s. Build new %s at cluster center to cover remaining %d households.",
			coveredCount, facilityTypes[0], facilityTypes[0], len(uncoveredHouses),
		)
	} else {
		solution.SolutionText = fmt.Sprintf("All %d affected households can be served by existing %s facilities.", coveredCount, facilityTypes[0])
	}

	solution.Impact = fmt.Sprintf("Covers %d of %d households (%.1f%% coverage)", coveredCount, len(affectedHouses), float64(coveredCount)*100/float64(len(affectedHouses)))

	return solution
}
