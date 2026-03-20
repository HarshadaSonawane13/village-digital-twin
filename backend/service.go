package main

import (
	"fmt"
)

// 🔷 STEP 1: FETCH DATA FROM DB
func FetchHouses() ([]House, error) {

	rows, err := db.Query(`
		SELECT h.lat, h.lng, h.members,
		       s.water, s.drainage, s.road, s.cleanliness
		FROM houses h
		JOIN survey s ON h.house_id = s.house_id
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var houses []House

	for rows.Next() {
		var h House

		rows.Scan(
			&h.Lat, &h.Lng, &h.Members,
			&h.Water, &h.Drainage, &h.Road, &h.Cleanliness,
		)

		houses = append(houses, h)
	}

	return houses, nil
}

// 🔷 STEP 2: CREATE AREA ID (CLUSTERING)
func getAreaID(lat, lng float64) string {
	return fmt.Sprintf("%d_%d", int(lat*1000), int(lng*1000))
}

// 🔷 STEP 3: CREATE POLYGON (FOR 3D MAP)
func createPolygon(lat, lng float64) [][]float64 {
	size := 0.001

	return [][]float64{
		{lng, lat},
		{lng + size, lat},
		{lng + size, lat + size},
		{lng, lat + size},
	}
}

// 🔷 STEP 4: PROCESS DATA (MAIN LOGIC)
func ProcessData(houses []House) []Area {

	areaMap := make(map[string]*Area)

	for _, h := range houses {

		id := getAreaID(h.Lat, h.Lng)

		if _, exists := areaMap[id]; !exists {
			areaMap[id] = &Area{
				AreaID:      id,
				Coordinates: createPolygon(h.Lat, h.Lng),
			}
		}

		a := areaMap[id]

		// aggregate values
		a.Population += h.Members
		a.Water += float64(h.Water)
		a.Drainage += float64(h.Drainage)
		a.Road += float64(h.Road)
		a.Cleanliness += float64(h.Cleanliness)
		a.Count++
	}

	var areas []Area

	for _, a := range areaMap {

		// normalize
		a.Water /= float64(a.Count)
		a.Drainage /= float64(a.Count)
		a.Road /= float64(a.Count)
		a.Cleanliness /= float64(a.Count)

		// 🔥 DEVELOPMENT SCORE
		score := (a.Water + a.Drainage + a.Road + a.Cleanliness) / 4 * 100
		a.DevelopmentScore = score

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
		if a.Population > 1000 {
			risk += 2
		}
		if a.Drainage < 0.5 {
			risk += 3
		}
		if a.Cleanliness < 1 {
			risk += 3
		}
		a.RiskScore = risk

		// 🔥 ISSUES
		if a.Water < 0.5 {
			a.Issues = append(a.Issues, "no water")
		}
		if a.Drainage < 0.5 {
			a.Issues = append(a.Issues, "no drainage")
		}

		// 🔥 REASONS
		if len(a.Issues) > 0 {
			a.Reasons = append(a.Reasons, "Lack of basic facilities")
		}

		// 🔥 SOLUTIONS
		if a.Water < 0.5 {
			a.Solutions = append(a.Solutions, "Install water system")
		}
		if a.Drainage < 0.5 {
			a.Solutions = append(a.Solutions, "Build drainage")
		}

		areas = append(areas, *a)
	}

	return areas
}
