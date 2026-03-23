package main

import (
	"fmt"
)

func FetchHouses() ([]House, error) {

	rows, err := db.Query(`

	SELECT 
		h.lat,
		h.lng,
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
		COALESCE(v.village_name,'Unknown')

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
			&h.Lat,
			&h.Lng,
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
func ProcessData(houses []House) []Area {

	areaMap := make(map[string]*Area)

	for _, h := range houses {

		id := getAreaID(h.Lat, h.Lng)

		if _, exists := areaMap[id]; !exists {

			areaMap[id] = &Area{

				AreaID: id,

				Coordinates: createPolygon(
					h.Lat,
					h.Lng,
				),

				VillageName: h.VillageName,

				FacilityLocations: FacilityLocations{
					Schools:    []FacilityLocation{},
					Hospitals:  []FacilityLocation{},
					Anganwadis: []FacilityLocation{},
				},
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

		// 🔥 TRACK FACILITY ISSUES
		if h.SchoolAvailable == 0 {
			// Track a potential school location
			a.FacilityLocations.Schools = append(
				a.FacilityLocations.Schools,
				FacilityLocation{
					Lat:  h.Lat,
					Lng:  h.Lng,
					Name: "School",
				},
			)
		}

		if h.AnganwadiAvailable == 0 {
			a.FacilityLocations.Anganwadis = append(
				a.FacilityLocations.Anganwadis,
				FacilityLocation{
					Lat:  h.Lat,
					Lng:  h.Lng,
					Name: "Anganwadi",
				},
			)
		}

		if h.HospitalDistance > 5 {
			a.FacilityLocations.Hospitals = append(
				a.FacilityLocations.Hospitals,
				FacilityLocation{
					Lat:  h.Lat,
					Lng:  h.Lng,
					Name: "Hospital Needed",
				},
			)
		}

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
			a.Issues = append(
				a.Issues,
				"Low Drinking Water Coverage",
			)
		}

		// Sanitation / Toilet issue
		if a.Drainage < 0.5 {
			a.Issues = append(
				a.Issues,
				"Low Toilet Coverage",
			)
		}

		// Wastewater management issue
		if a.Drainage < 0.3 {
			a.Issues = append(
				a.Issues,
				"Poor Wastewater Management",
			)
		}

		// Electricity issue
		if a.Water < 0.3 {
			a.Issues = append(
				a.Issues,
				"No Electricity Access",
			)
		}

		// Road connectivity issue
		if a.Road < 0.5 {
			a.Issues = append(
				a.Issues,
				"Poor Road Connectivity",
			)
		}

		// Facility issues
		if len(a.FacilityLocations.Schools) > 0 {
			a.Issues = append(
				a.Issues,
				"School Required",
			)
		}

		if len(a.FacilityLocations.Anganwadis) > 0 {
			a.Issues = append(
				a.Issues,
				"Anganwadi Required",
			)
		}

		if len(a.FacilityLocations.Hospitals) > 0 {
			a.Issues = append(
				a.Issues,
				"Hospital Far Away",
			)
		}

		// Housing issue
		if a.Cleanliness < 0.5 {
			a.Issues = append(
				a.Issues,
				"Housing Infrastructure Need",
			)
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

	return areas
}
