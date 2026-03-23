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
		COALESCE(s.cleanliness,0)

	FROM houses h

	LEFT JOIN survey s
	ON h.house_id = s.house_id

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

// 🔷 STEP 4: MAIN DIGITAL TWIN LOGIC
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

		// 🔥 ISSUE DETECTION
		// 🔴 ISSUE DETECTION (Phase 2 Step 1A)

		// Water problem
		if a.Water < 0.5 {

			a.Issues = append(
				a.Issues,
				"Water shortage",
			)

			a.Solutions = append(
				a.Solutions,
				"Install water pipeline",
			)
		}

		// Drainage problem
		if a.Drainage < 0.5 {

			a.Issues = append(
				a.Issues,
				"Poor wastewater management",
			)

			a.Solutions = append(
				a.Solutions,
				"Build drainage network",
			)
		}

		// Road problem
		if a.Road < 0.5 {

			a.Issues = append(
				a.Issues,
				"Poor road connectivity",
			)

			a.Solutions = append(
				a.Solutions,
				"Construct road",
			)
		}

		// Sanitation problem
		if a.Cleanliness < 1 {

			a.Issues = append(
				a.Issues,
				"Poor sanitation",
			)

			a.Solutions = append(
				a.Solutions,
				"Improve sanitation facility",
			)
		}

		// Reasons
		if len(a.Issues) > 0 {

			a.Reasons = append(
				a.Reasons,
				"Basic infrastructure needs improvement",
			)
		}

		// 🔥 REASONS
		if len(a.Issues) > 0 {

			a.Reasons = append(
				a.Reasons,
				"Lack of basic infrastructure",
			)
		}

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

		areas = append(
			areas,
			*a,
		)
	}

	return areas
}
