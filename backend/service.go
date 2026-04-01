package main

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"
)

func ComputeSchemeCoverage(houses []House) []SchemeCoverageItem {
	total := len(houses)
	if total == 0 {
		return []SchemeCoverageItem{}
	}

	countBy := func(predicate func(House) bool) int {
		count := 0
		for _, house := range houses {
			if predicate(house) {
				count++
			}
		}
		return count
	}

	gapPercent := func(eligible int) int {
		if total <= 0 {
			return 0
		}
		percent := int(math.Round((float64(eligible) / float64(total)) * 100))
		if percent < 0 {
			return 0
		}
		if percent > 100 {
			return 100
		}
		return percent
	}

	pmayEligible := countBy(func(h House) bool { return h.KutchaHouse == 1 || h.PmayNeeded == 1 })
	pmayCovered := countBy(func(h House) bool { return h.KutchaHouse == 0 })

	toiletEligible := countBy(func(h House) bool { return h.Toilet == 0 })
	toiletCovered := countBy(func(h House) bool { return h.Toilet == 1 })

	waterEligible := countBy(func(h House) bool { return h.TapWater == 0 })
	waterCovered := countBy(func(h House) bool { return h.TapWater == 1 })

	electricityEligible := countBy(func(h House) bool { return h.Electricity == 0 })
	electricityCovered := countBy(func(h House) bool { return h.Electricity == 1 })

	soakpitEligible := countBy(func(h House) bool { return h.Soakpit == 0 && int(h.Drainage) == 0 })
	soakpitCovered := countBy(func(h House) bool { return h.Soakpit == 1 || int(h.Drainage) == 1 })

	return []SchemeCoverageItem{
		{
			ID:         "pmay",
			Name:       "PMAY-G Housing",
			Eligible:   pmayEligible,
			Covered:    pmayCovered,
			GapPercent: gapPercent(pmayEligible),
		},
		{
			ID:         "toilet",
			Name:       "Swachh Bharat Toilet",
			Eligible:   toiletEligible,
			Covered:    toiletCovered,
			GapPercent: gapPercent(toiletEligible),
		},
		{
			ID:         "water",
			Name:       "Jal Jeevan Mission",
			Eligible:   waterEligible,
			Covered:    waterCovered,
			GapPercent: gapPercent(waterEligible),
		},
		{
			ID:         "electricity",
			Name:       "Saubhagya Electricity",
			Eligible:   electricityEligible,
			Covered:    electricityCovered,
			GapPercent: gapPercent(electricityEligible),
		},
		{
			ID:         "soakpit",
			Name:       "Greywater Management",
			Eligible:   soakpitEligible,
			Covered:    soakpitCovered,
			GapPercent: gapPercent(soakpitEligible),
		},
	}
}

func ComputeSchemeStatus(houses []House) []SchemeStatusDetail {
	statusMap := map[string]*SchemeStatusDetail{
		"pmay": {
			SchemeID: "pmay",
		},
		"toilet": {
			SchemeID: "toilet",
		},
		"water": {
			SchemeID: "water",
		},
		"electricity": {
			SchemeID: "electricity",
		},
		"soakpit": {
			SchemeID: "soakpit",
		},
	}

	houseIDs := make([]int, 0, len(houses))
	for _, house := range houses {
		houseIDs = append(houseIDs, house.HouseID)

		if house.KutchaHouse == 1 || house.PmayNeeded == 1 {
			statusMap["pmay"].Eligible++
		}
		if house.Toilet == 0 {
			statusMap["toilet"].Eligible++
		}
		if house.TapWater == 0 {
			statusMap["water"].Eligible++
		}
		if house.Electricity == 0 {
			statusMap["electricity"].Eligible++
		}
		if house.Soakpit == 0 && int(house.Drainage) == 0 {
			statusMap["soakpit"].Eligible++
		}
	}

	if db != nil && len(houseIDs) > 0 {
		placeholders := make([]string, 0, len(houseIDs))
		args := make([]any, 0, len(houseIDs))
		for _, id := range houseIDs {
			placeholders = append(placeholders, "?")
			args = append(args, id)
		}

		query := `
			SELECT scheme_id, status, COUNT(*) as count
			FROM scheme_applications
			WHERE house_id IN (` + strings.Join(placeholders, ",") + `)
			GROUP BY scheme_id, status
		`

		rows, err := db.Query(query, args...)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var schemeID string
				var status string
				var count int

				if scanErr := rows.Scan(&schemeID, &status, &count); scanErr != nil {
					continue
				}

				detail, ok := statusMap[strings.ToLower(strings.TrimSpace(schemeID))]
				if !ok {
					continue
				}

				switch strings.ToLower(strings.TrimSpace(status)) {
				case "applied":
					detail.Applied = count
				case "approved":
					detail.Approved = count
				case "rejected":
					detail.Rejected = count
				case "benefited":
					detail.Benefited = count
				}
			}
		}
	}

	keys := []string{"pmay", "toilet", "water", "electricity", "soakpit"}
	result := make([]SchemeStatusDetail, 0, len(keys))
	for _, key := range keys {
		detail := statusMap[key]
		detail.Gap = detail.Eligible - detail.Benefited
		if detail.Gap < 0 {
			detail.Gap = 0
		}
		result = append(result, *detail)
	}

	return result
}

func getInfraCost(db *sql.DB, infraType string) float64 {
	if db == nil {
		return 0
	}

	var cost float64

	query := `
SELECT cost_per_unit
FROM infra_cost
WHERE infra_type = ?
LIMIT 1
`

	err := db.QueryRow(query, infraType).Scan(&cost)
	if err != nil {
		return 0
	}

	return cost
}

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
		COALESCE(h.children,0),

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
			&h.Children,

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
func ProcessData(houses []House, facilities []Facility) ([]Area, map[string][]IssueLocation, map[string]int, []IssueSummary) {
	schoolFacilities := filterFacilitiesByType(facilities, []string{"school"})
	hospitalFacilities := filterFacilitiesByType(facilities, []string{"hospital"})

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
		"Hospital Access Gap":         0,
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
		"Hospital Access Gap":         {},
	}

	issuePopulation := map[string]int{}
	totalPopulation := 0

	for _, h := range houses {
		lat := h.Lat
		lng := h.Lng
		totalPopulation += h.Members

		// Toilet issue: check only Toilet field
		if h.Toilet == 0 {
			issueCounts["Low Toilet Coverage"]++
			issuePopulation["Low Toilet Coverage"] += h.Members
			issueLocations["Low Toilet Coverage"] = append(
				issueLocations["Low Toilet Coverage"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Drinking water issue: check only DrinkingWater field
		if h.DrinkingWater == 0 {
			issueCounts["Low Drinking Water Coverage"]++
			issuePopulation["Low Drinking Water Coverage"] += h.Members
			issueLocations["Low Drinking Water Coverage"] = append(
				issueLocations["Low Drinking Water Coverage"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Electricity issue: check only Electricity field
		if h.Electricity == 0 {
			issueCounts["No Electricity Access"]++
			issuePopulation["No Electricity Access"] += h.Members
			issueLocations["No Electricity Access"] = append(
				issueLocations["No Electricity Access"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Wastewater issue: poor disposal or hygiene risk indicators
		if h.Drainage == 0 || h.Soakpit == 0 || h.Cleanliness <= 1 {
			issueCounts["Poor Wastewater Management"]++
			issuePopulation["Poor Wastewater Management"] += h.Members
			issueLocations["Poor Wastewater Management"] = append(
				issueLocations["Poor Wastewater Management"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Road issue: check only AccessRoad field
		if h.AccessRoad == 0 {
			issueCounts["Poor Road Connectivity"]++
			issuePopulation["Poor Road Connectivity"] += h.Members
			issueLocations["Poor Road Connectivity"] = append(
				issueLocations["Poor Road Connectivity"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Housing issue: check only KutchaHouse field
		if h.KutchaHouse == 1 {
			issueCounts["Housing Infrastructure Need"]++
			issuePopulation["Housing Infrastructure Need"] += h.Members
			issueLocations["Housing Infrastructure Need"] = append(
				issueLocations["Housing Infrastructure Need"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Anganwadi issue
		if h.AnganwadiAvailable == 0 {
			issueCounts["Anganwadi Gap"]++
			issuePopulation["Anganwadi Gap"] += h.Members
			issueLocations["Anganwadi Gap"] = append(
				issueLocations["Anganwadi Gap"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// School issue: mark gap if nearest school is farther than threshold.
		if hasFacilityGapByDistance(h, schoolFacilities, schoolCoverageThresholdMeters) {
			issueCounts["School Gap"]++
			issuePopulation["School Gap"] += h.Members
			issueLocations["School Gap"] = append(
				issueLocations["School Gap"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}

		// Hospital issue: affected if survey says >5km OR no hospital is reachable within 5km.
		hospitalDistanceGap := h.HospitalDistance > 5
		hospitalFacilityGap := hasFacilityGapByDistance(h, hospitalFacilities, hospitalCoverageThresholdMeters)
		if hospitalDistanceGap || hospitalFacilityGap {
			issueCounts["Hospital Access Gap"]++
			issuePopulation["Hospital Access Gap"] += h.Members
			issueLocations["Hospital Access Gap"] = append(
				issueLocations["Hospital Access Gap"],
				IssueLocation{Lat: lat, Lng: lng},
			)
		}
	}

	fmt.Println("=== Issue Counts (Direct from Houses) ===")
	for issueKey, count := range issueCounts {
		fmt.Printf("%s → %d houses\n", issueKey, count)
	}
	fmt.Println("==========================================")

	severityWeight := map[string]float64{
		"Low Drinking Water Coverage": 10,
		"Poor Wastewater Management":  9,
		"No Electricity Access":       8,
		"Low Toilet Coverage":         7,
		"Hospital Access Gap":         7,
		"Poor Road Connectivity":      6,
		"Anganwadi Gap":               5,
		"School Gap":                  5,
		"Housing Infrastructure Need": 4,
	}

	costEfficiencyWeight := map[string]float64{
		"Low Drinking Water Coverage": 0.55,
		"No Electricity Access":       0.62,
		"Low Toilet Coverage":         0.78,
		"Anganwadi Gap":               0.74,
		"Poor Wastewater Management":  0.64,
		"Hospital Access Gap":         0.35,
		"School Gap":                  0.45,
		"Poor Road Connectivity":      0.42,
		"Housing Infrastructure Need": 0.58,
	}

	issueSummaries := make([]IssueSummary, 0, len(issueCounts))
	totalHouseholds := len(houses)
	for issueName, households := range issueCounts {
		if households <= 0 {
			continue
		}

		affectedPopulation := issuePopulation[issueName]
		affectedPopulationRatio := 0.0
		if totalPopulation > 0 {
			affectedPopulationRatio = float64(affectedPopulation) / float64(totalPopulation)
		}

		coverageGapPercent := 0.0
		if totalHouseholds > 0 {
			coverageGapPercent = float64(households) / float64(totalHouseholds)
		}

		severity := severityWeight[issueName]
		costEfficiency := costEfficiencyWeight[issueName]

		priorityScore :=
			0.35*affectedPopulationRatio +
				0.25*coverageGapPercent +
				0.25*(severity/10.0) +
				0.15*costEfficiency

		priorityLevel := "LOW"
		if priorityScore >= 0.75 {
			priorityLevel = "HIGH"
		} else if priorityScore >= 0.5 {
			priorityLevel = "MEDIUM"
		}

		issueSummaries = append(issueSummaries, IssueSummary{
			IssueName:          issueName,
			Households:         households,
			AffectedPopulation: affectedPopulation,
			PriorityScore:      math.Round(priorityScore*100) / 100,
			PriorityLevel:      priorityLevel,
		})
	}

	sort.SliceStable(issueSummaries, func(i, j int) bool {
		if issueSummaries[i].PriorityScore == issueSummaries[j].PriorityScore {
			return issueSummaries[i].IssueName < issueSummaries[j].IssueName
		}
		return issueSummaries[i].PriorityScore > issueSummaries[j].PriorityScore
	})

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

	return areas, issueLocations, issueCounts, issueSummaries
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

type waterCluster struct {
	ID        int
	HouseIdx  []int
	CenterLat float64
	CenterLng float64
}

func pointsAlmostEqual(a, b PathCoordinate) bool {
	const eps = 1e-9
	return math.Abs(a.Lat-b.Lat) < eps && math.Abs(a.Lng-b.Lng) < eps
}

func appendUniquePoint(path []PathCoordinate, p PathCoordinate) []PathCoordinate {
	if len(path) == 0 {
		return append(path, p)
	}
	if pointsAlmostEqual(path[len(path)-1], p) {
		return path
	}
	return append(path, p)
}

func combinePaths(base []PathCoordinate, extension []PathCoordinate) []PathCoordinate {
	combined := append([]PathCoordinate{}, base...)
	for _, p := range extension {
		combined = appendUniquePoint(combined, p)
	}
	return combined
}

func pathLengthMeters(path []PathCoordinate) float64 {
	if len(path) < 2 {
		return 0
	}
	total := 0.0
	for i := 1; i < len(path); i++ {
		total += calculateDistanceMeters(path[i-1].Lat, path[i-1].Lng, path[i].Lat, path[i].Lng)
	}
	return total
}

func distancePointToSegmentMeters(point, start, end PathCoordinate) float64 {
	if pointsAlmostEqual(start, end) {
		return calculateDistanceMeters(point.Lat, point.Lng, start.Lat, start.Lng)
	}

	meanLatRad := ((start.Lat + end.Lat + point.Lat) / 3.0) * math.Pi / 180.0
	metersPerLat := 111320.0
	metersPerLng := 111320.0 * math.Max(0.2, math.Cos(meanLatRad))

	ax := 0.0
	ay := 0.0
	bx := (end.Lng - start.Lng) * metersPerLng
	by := (end.Lat - start.Lat) * metersPerLat
	px := (point.Lng - start.Lng) * metersPerLng
	py := (point.Lat - start.Lat) * metersPerLat

	vx := bx - ax
	vy := by - ay
	segLenSq := vx*vx + vy*vy
	if segLenSq <= 0 {
		dx := px - ax
		dy := py - ay
		return math.Sqrt(dx*dx + dy*dy)
	}

	t := ((px-ax)*vx + (py-ay)*vy) / segLenSq
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}

	closestX := ax + t*vx
	closestY := ay + t*vy
	dx := px - closestX
	dy := py - closestY
	return math.Sqrt(dx*dx + dy*dy)
}

func segmentPassesNearOtherHouse(start, end PathCoordinate, houses []House, targetHouseID int, nearMeters float64) bool {
	for _, h := range houses {
		if h.HouseID == targetHouseID {
			continue
		}

		candidate := PathCoordinate{Lat: h.Lat, Lng: h.Lng}
		if calculateDistanceMeters(candidate.Lat, candidate.Lng, start.Lat, start.Lng) <= 8 {
			continue
		}
		if calculateDistanceMeters(candidate.Lat, candidate.Lng, end.Lat, end.Lng) <= 8 {
			continue
		}

		if distancePointToSegmentMeters(candidate, start, end) <= nearMeters {
			return true
		}
	}

	return false
}

func findNearestJunction(target PathCoordinate, junctions []PathCoordinate, maxDistanceMeters float64) (PathCoordinate, bool) {
	bestDistance := math.MaxFloat64
	best := PathCoordinate{}

	for _, node := range junctions {
		d := calculateDistanceMeters(target.Lat, target.Lng, node.Lat, node.Lng)
		if d < bestDistance {
			bestDistance = d
			best = node
		}
	}

	if bestDistance <= maxDistanceMeters {
		return best, true
	}

	return PathCoordinate{}, false
}

func offsetMidJunction(start, end PathCoordinate, offsetMeters float64, seed int) PathCoordinate {
	midLat := (start.Lat + end.Lat) / 2
	midLng := (start.Lng + end.Lng) / 2

	offsetLat := offsetMeters / 111320.0
	offsetLng := offsetMeters / (111320.0 * math.Max(0.2, math.Cos(midLat*math.Pi/180.0)))

	if seed%2 == 0 {
		return PathCoordinate{Lat: midLat + offsetLat, Lng: midLng - offsetLng}
	}
	return PathCoordinate{Lat: midLat - offsetLat, Lng: midLng + offsetLng}
}

func buildJunctionNodes(affected []House, tanks []WaterSource, spacingMeters float64) []PathCoordinate {
	if len(affected) == 0 || len(tanks) == 0 {
		return []PathCoordinate{}
	}

	minLat, maxLat := affected[0].Lat, affected[0].Lat
	minLng, maxLng := affected[0].Lng, affected[0].Lng

	for _, h := range affected {
		if h.Lat < minLat {
			minLat = h.Lat
		}
		if h.Lat > maxLat {
			maxLat = h.Lat
		}
		if h.Lng < minLng {
			minLng = h.Lng
		}
		if h.Lng > maxLng {
			maxLng = h.Lng
		}
	}

	for _, t := range tanks {
		if t.Lat < minLat {
			minLat = t.Lat
		}
		if t.Lat > maxLat {
			maxLat = t.Lat
		}
		if t.Lng < minLng {
			minLng = t.Lng
		}
		if t.Lng > maxLng {
			maxLng = t.Lng
		}
	}

	paddingLat := 120.0 / 111320.0
	meanLat := (minLat + maxLat) / 2
	paddingLng := 120.0 / (111320.0 * math.Max(0.2, math.Cos(meanLat*math.Pi/180.0)))

	minLat -= paddingLat
	maxLat += paddingLat
	minLng -= paddingLng
	maxLng += paddingLng

	latStep := math.Max(0.0004, spacingMeters/111320.0)
	lngStep := math.Max(0.0004, spacingMeters/(111320.0*math.Max(0.2, math.Cos(meanLat*math.Pi/180.0))))

	nodes := make([]PathCoordinate, 0)
	for lat := minLat; lat <= maxLat; lat += latStep {
		for lng := minLng; lng <= maxLng; lng += lngStep {
			nodes = append(nodes, PathCoordinate{Lat: lat, Lng: lng})
		}
	}

	return nodes
}

func buildSegmentRoute(start, end PathCoordinate, junctions []PathCoordinate, houses []House, targetHouseID int, forceJunction bool) []PathCoordinate {
	path := []PathCoordinate{start}
	segmentDistance := calculateDistanceMeters(start.Lat, start.Lng, end.Lat, end.Lng)
	requiresBypass := segmentPassesNearOtherHouse(start, end, houses, targetHouseID, 18)

	shouldBend := forceJunction || requiresBypass || segmentDistance > 90
	if shouldBend {
		mid := PathCoordinate{Lat: (start.Lat + end.Lat) / 2, Lng: (start.Lng + end.Lng) / 2}
		if node, ok := findNearestJunction(mid, junctions, 180); ok {
			path = appendUniquePoint(path, node)
		} else {
			path = appendUniquePoint(path, offsetMidJunction(start, end, 28, targetHouseID))
		}

		if segmentDistance > 220 {
			mid2 := PathCoordinate{Lat: (mid.Lat + end.Lat) / 2, Lng: (mid.Lng + end.Lng) / 2}
			if node2, ok := findNearestJunction(mid2, junctions, 180); ok {
				path = appendUniquePoint(path, node2)
			}
		}
	}

	path = appendUniquePoint(path, end)
	return path
}

func findNearestTank(lat, lng float64, tanks []WaterSource) (*WaterSource, float64) {
	var nearest *WaterSource
	minDistance := math.MaxFloat64

	for i := range tanks {
		tank := tanks[i]
		d := calculateDistanceMeters(lat, lng, tank.Lat, tank.Lng)
		if d < minDistance {
			minDistance = d
			copyTank := tank
			nearest = &copyTank
		}
	}

	if nearest == nil {
		return nil, 0
	}

	return nearest, minDistance
}

func splitBranchAndHousePath(clusterCenter, house PathCoordinate, junctions []PathCoordinate, houses []House, houseID int) ([]PathCoordinate, []PathCoordinate) {
	distance := calculateDistanceMeters(clusterCenter.Lat, clusterCenter.Lng, house.Lat, house.Lng)
	if distance <= 20 {
		serviceStart := offsetMidJunction(clusterCenter, house, 12, houseID)
		branch := buildSegmentRoute(clusterCenter, serviceStart, junctions, houses, houseID, true)
		housePath := buildSegmentRoute(serviceStart, house, junctions, houses, houseID, false)
		return branch, housePath
	}

	serviceTarget := PathCoordinate{
		Lat: clusterCenter.Lat + (house.Lat-clusterCenter.Lat)*0.82,
		Lng: clusterCenter.Lng + (house.Lng-clusterCenter.Lng)*0.82,
	}

	branch := buildSegmentRoute(clusterCenter, serviceTarget, junctions, houses, houseID, distance > 70)
	branchEnd := serviceTarget
	if len(branch) > 0 {
		branchEnd = branch[len(branch)-1]
	}

	housePath := buildSegmentRoute(branchEnd, house, junctions, houses, houseID, false)
	return branch, housePath
}

func isWaterSourceType(sourceType string) bool {
	t := strings.ToLower(strings.TrimSpace(sourceType))
	return t == "water_tank" || t == "handpump"
}

func detectWaterClusters(houses []House, thresholdMeters float64, minClusterSize int) ([]waterCluster, map[int]int) {
	clusters := []waterCluster{}
	clusterByHouse := map[int]int{}
	if len(houses) == 0 {
		return clusters, clusterByHouse
	}

	visited := make([]bool, len(houses))
	nextClusterID := 1

	for i := range houses {
		if visited[i] {
			continue
		}

		queue := []int{i}
		visited[i] = true
		component := []int{}

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			component = append(component, current)

			for j := range houses {
				if visited[j] {
					continue
				}
				d := calculateDistanceMeters(houses[current].Lat, houses[current].Lng, houses[j].Lat, houses[j].Lng)
				if d <= thresholdMeters {
					visited[j] = true
					queue = append(queue, j)
				}
			}
		}

		if len(component) < minClusterSize {
			continue
		}

		sumLat := 0.0
		sumLng := 0.0
		for _, idx := range component {
			sumLat += houses[idx].Lat
			sumLng += houses[idx].Lng
			clusterByHouse[idx] = nextClusterID
		}

		clusters = append(clusters, waterCluster{
			ID:        nextClusterID,
			HouseIdx:  component,
			CenterLat: sumLat / float64(len(component)),
			CenterLng: sumLng / float64(len(component)),
		})
		nextClusterID++
	}

	return clusters, clusterByHouse
}

func summarizeWaterSolutionType(pipelineExtensionCount, branchCount, handpumpCount int) string {
	kinds := 0
	if pipelineExtensionCount > 0 {
		kinds++
	}
	if branchCount > 0 {
		kinds++
	}
	if handpumpCount > 0 {
		kinds++
	}

	if kinds > 1 {
		return "mixed"
	}
	if handpumpCount > 0 {
		return "handpump"
	}
	if branchCount > 0 {
		return "branch_pipeline"
	}
	return "pipeline_extension"
}

func classifyToiletSolution(clusterSize int) string {
	if clusterSize <= 1 {
		return "Individual Toilet"
	}
	if clusterSize <= 3 {
		return "Shared Toilet"
	}
	return "Community Toilet Block"
}

func generateToiletSolution(solution *Solution, houses []House) *Solution {
	totalHouses := len(houses)
	affected := []House{}
	available := []House{}
	affectedPopulation := 0

	for _, h := range houses {
		if h.Toilet == 0 {
			affected = append(affected, h)
			affectedPopulation += h.Members
		} else {
			available = append(available, h)
		}
	}

	for _, h := range affected {
		solution.AffectedHouses = append(solution.AffectedHouses, IssueLocation{Lat: h.Lat, Lng: h.Lng})
	}

	solution.ToiletAvailableHouses = []ElectrifiedHouse{}
	for _, h := range available {
		solution.ToiletAvailableHouses = append(solution.ToiletAvailableHouses, ElectrifiedHouse{HouseID: h.HouseID, Lat: h.Lat, Lng: h.Lng})
	}

	if len(affected) == 0 {
		solution.ToiletDetails = []ToiletSolutionDetail{}
		solution.ToiletAnalysis = &ToiletAnalysis{}
		solution.ToiletPlan = &ToiletInfraPlan{
			SolutionType: "toilet_infra_plan",
			RecommendedSolution: ToiletRecommendedSolution{
				IndividualToilets: 0,
				SharedToilets:     0,
				CommunityToilets:  0,
				EstimatedCost:     0,
				CostBreakdown: map[string]float64{
					"individual_toilet": 0,
					"shared_toilet":     0,
					"community_toilet":  0,
				},
			},
		}
		solution.RecommendedSolution = map[string]any{
			"individual_toilets_required": 0,
			"shared_toilets_required":     0,
			"community_toilets_required":  0,
			"estimated_cost":              0,
			"cost_breakdown": map[string]float64{
				"individual_toilet": 0,
				"shared_toilet":     0,
				"community_toilet":  0,
			},
		}
		solution.EstimatedCost = 0
		solution.Problem = "No households without toilet access"
		solution.SolutionText = "No intervention required"
		solution.Impact = "N/A"
		return solution
	}

	clusters, _ := detectWaterClusters(affected, 80, 1)
	solution.ToiletDetails = []ToiletSolutionDetail{}
	solution.Connections = []Connection{}

	individualCount := 0
	sharedCount := 0
	communityCount := 0

	for _, cluster := range clusters {
		houseIDs := make([]int, 0, len(cluster.HouseIdx))
		peopleImpacted := 0
		connectionPaths := make([][]PathCoordinate, 0, len(cluster.HouseIdx))

		for _, idx := range cluster.HouseIdx {
			h := affected[idx]
			houseIDs = append(houseIDs, h.HouseID)
			peopleImpacted += h.Members
			connectionPaths = append(connectionPaths, []PathCoordinate{
				{Lat: cluster.CenterLat, Lng: cluster.CenterLng},
				{Lat: h.Lat, Lng: h.Lng},
			})
			solution.Connections = append(solution.Connections, Connection{
				HouseLat:     h.Lat,
				HouseLng:     h.Lng,
				FacilityLat:  cluster.CenterLat,
				FacilityLng:  cluster.CenterLng,
				Distance:     calculateDistanceMeters(h.Lat, h.Lng, cluster.CenterLat, cluster.CenterLng),
				FacilityName: "Proposed Toilet",
				Color:        "#d64541",
			})
		}

		solutionType := classifyToiletSolution(len(cluster.HouseIdx))
		switch solutionType {
		case "Individual Toilet":
			individualCount += len(cluster.HouseIdx)
		case "Shared Toilet":
			sharedCount++
		default:
			communityCount++
		}

		solution.ToiletDetails = append(solution.ToiletDetails, ToiletSolutionDetail{
			ClusterID:       cluster.ID,
			SolutionType:    solutionType,
			Houses:          houseIDs,
			Location:        PathCoordinate{Lat: cluster.CenterLat, Lng: cluster.CenterLng},
			PeopleImpacted:  peopleImpacted,
			ConnectionPaths: connectionPaths,
		})
	}

	coveragePercent := 0.0
	gapPercent := 0.0
	if totalHouses > 0 {
		coveragePercent = (float64(len(available)) / float64(totalHouses)) * 100
		gapPercent = (float64(len(affected)) / float64(totalHouses)) * 100
	}

	individualCost := getInfraCost(db, "individual_toilet")
	sharedCost := getInfraCost(db, "shared_toilet")
	communityCost := getInfraCost(db, "community_toilet")

	totalCost :=
		(float64(individualCount) * individualCost) +
			(float64(sharedCount) * sharedCost) +
			(float64(communityCount) * communityCost)

	solution.EstimatedCost = math.Round(totalCost)
	solution.CostBreakdown = map[string]float64{
		"individual_toilet": float64(individualCount) * individualCost,
		"shared_toilet":     float64(sharedCount) * sharedCost,
		"community_toilet":  float64(communityCount) * communityCost,
	}

	solution.ToiletPlan = &ToiletInfraPlan{
		SolutionType: "toilet_infra_plan",
		RecommendedSolution: ToiletRecommendedSolution{
			IndividualToilets: individualCount,
			SharedToilets:     sharedCount,
			CommunityToilets:  communityCount,
			EstimatedCost:     math.Round(totalCost),
			CostBreakdown:     solution.CostBreakdown,
		},
	}

	solution.RecommendedSolution = map[string]any{
		"individual_toilets_required": individualCount,
		"shared_toilets_required":     sharedCount,
		"community_toilets_required":  communityCount,
		"estimated_cost":              math.Round(totalCost),
		"cost_breakdown":              solution.CostBreakdown,
	}

	solution.ToiletAnalysis = &ToiletAnalysis{
		AffectedHouses:     len(affected),
		AffectedPopulation: affectedPopulation,
		CoveragePercent:    math.Round(coveragePercent*100) / 100,
		GapPercent:         math.Round(gapPercent*100) / 100,
		IndividualToilets:  individualCount,
		SharedToilets:      sharedCount,
		CommunityToilets:   communityCount,
		Clusters:           len(clusters),
	}

	solution.Problem = fmt.Sprintf("Households without toilet access (%d households)", len(affected))
	solution.SolutionText = fmt.Sprintf("Construct %d individual toilets, %d shared toilet unit(s), and %d community toilet block(s).", individualCount, sharedCount, communityCount)
	solution.Impact = fmt.Sprintf("Coverage %.1f%% with %d affected households; proposed interventions target 100%% access.", coveragePercent, len(affected))

	return solution
}

func classifyHospitalFacilityType(clusterSize int) string {
	if clusterSize <= 3 {
		return "mobile_medical_unit"
	}
	if clusterSize <= 10 {
		return "health_sub_center"
	}
	return "primary_health_center"
}

func generateAnganwadiSolution(solution *Solution, houses []House, facilities []Facility) *Solution {
	totalEligibleHouses := 0
	coveredBeforeCount := 0
	affectedChildren := 0
	affected := []House{}
	available := []House{}

	anganwadiFacilities := filterAnganwadiFacilities(facilities)

	for _, h := range houses {
		if h.Children <= 0 {
			continue
		}

		totalEligibleHouses++

		distanceMeters, hasNearby := findNearestFacilityDistanceMeters(h, anganwadiFacilities)
		distanceGap := !hasNearby || distanceMeters > anganwadiCoverageThresholdMeters
		affectedByRule := h.AnganwadiAvailable == 0 || distanceGap || h.RoadMissing == 1

		if h.AnganwadiAvailable == 1 {
			coveredBeforeCount++
		}

		if affectedByRule {
			affected = append(affected, h)
			affectedChildren += h.Children
			solution.AffectedHouses = append(solution.AffectedHouses, IssueLocation{Lat: h.Lat, Lng: h.Lng})
		} else {
			available = append(available, h)
		}
	}

	solution.AnganwadiAvailableHouses = []ElectrifiedHouse{}
	for _, h := range available {
		solution.AnganwadiAvailableHouses = append(solution.AnganwadiAvailableHouses, ElectrifiedHouse{
			HouseID: h.HouseID,
			Lat:     h.Lat,
			Lng:     h.Lng,
		})
	}

	if len(affected) == 0 {
		solution.AnganwadiDetails = []AnganwadiClusterLocation{}
		solution.AnganwadiPlan = &AnganwadiInfraPlan{
			SolutionType:       "anganwadi_infra_plan",
			AffectedHouses:     0,
			AffectedChildren:   0,
			CoverageBefore:     100,
			CoverageAfter:      100,
			CoverageGapPercent: 0,
			RecommendedSolution: AnganwadiRecommendedSolution{
				TotalNewAnganwadi: 0,
				ChildrenCovered:   0,
				ClusterLocations:  []AnganwadiClusterLocation{},
				EstimatedCost:     0,
				CostBreakdown:     map[string]float64{},
			},
			ExpectedImpact: []string{
				"improved_child_support",
				"better_nutrition_access",
				"reduced_travel_distance",
				"improved_early_education_access",
			},
			GeographicInsight: "Children households are already covered within existing Anganwadi reach.",
		}
		solution.RecommendedSolution = map[string]any{
			"total_new_anganwadi": 0,
			"children_covered":    0,
			"estimated_cost":      0,
			"cost_breakdown": map[string]float64{
				"anganwadi_center": 0,
			},
		}
		solution.EstimatedCost = 0
		solution.AnganwadiAnalysis = &AnganwadiAnalysis{
			AffectedHouses:   0,
			AffectedChildren: 0,
			CoveragePercent:  100,
			GapPercent:       0,
			NewAnganwadis:    0,
			ChildrenCovered:  0,
			Clusters:         0,
			SolutionType:     "anganwadi_infra_plan",
		}
		solution.Problem = "No Anganwadi service gaps among households with children"
		solution.SolutionText = "No new Anganwadi required"
		solution.Impact = "Current Anganwadi coverage is adequate for 0-6 children."
		return solution
	}

	clusters, _ := detectWaterClusters(affected, 400, 1)
	solution.AnganwadiDetails = []AnganwadiClusterLocation{}
	solution.Connections = []Connection{}

	totalNewAnganwadi := 0
	childrenCovered := 0

	for _, cluster := range clusters {
		clusterChildren := 0
		coveredHouses := make([]int, 0, len(cluster.HouseIdx))
		connectionPaths := make([][]PathCoordinate, 0, len(cluster.HouseIdx))

		for _, idx := range cluster.HouseIdx {
			h := affected[idx]
			clusterChildren += h.Children
			coveredHouses = append(coveredHouses, h.HouseID)
		}

		proposeFacility := clusterChildren >= 10
		if proposeFacility {
			totalNewAnganwadi++
			childrenCovered += clusterChildren
		}

		if proposeFacility {
			for _, idx := range cluster.HouseIdx {
				h := affected[idx]
				path := []PathCoordinate{{Lat: cluster.CenterLat, Lng: cluster.CenterLng}, {Lat: h.Lat, Lng: h.Lng}}
				connectionPaths = append(connectionPaths, path)

				solution.Connections = append(solution.Connections, Connection{
					HouseLat:     h.Lat,
					HouseLng:     h.Lng,
					FacilityLat:  cluster.CenterLat,
					FacilityLng:  cluster.CenterLng,
					Distance:     calculateDistanceMeters(h.Lat, h.Lng, cluster.CenterLat, cluster.CenterLng),
					FacilityName: "Proposed Anganwadi",
					Color:        "#1e88e5",
				})
			}
		}

		solution.AnganwadiDetails = append(solution.AnganwadiDetails, AnganwadiClusterLocation{
			ClusterID:        cluster.ID,
			Lat:              cluster.CenterLat,
			Lng:              cluster.CenterLng,
			Children:         clusterChildren,
			CoveredHouses:    coveredHouses,
			ProposedFacility: proposeFacility,
			ConnectionPaths:  connectionPaths,
		})
	}

	coverageBefore := 0.0
	coverageGapPercent := 0.0
	if totalEligibleHouses > 0 {
		coverageBefore = (float64(coveredBeforeCount) / float64(totalEligibleHouses)) * 100
		coverageGapPercent = (float64(len(affected)) / float64(totalEligibleHouses)) * 100
	}

	coverageAfter := 100.0
	anganwadiCost := getInfraCost(db, "anganwadi_center")
	totalCost := float64(totalNewAnganwadi) * anganwadiCost
	costBreakdown := map[string]float64{
		"anganwadi_center": float64(totalNewAnganwadi) * anganwadiCost,
	}

	solution.EstimatedCost = math.Round(totalCost)
	solution.CostBreakdown = costBreakdown

	solution.AnganwadiPlan = &AnganwadiInfraPlan{
		SolutionType:       "anganwadi_infra_plan",
		AffectedHouses:     len(affected),
		AffectedChildren:   affectedChildren,
		CoverageBefore:     math.Round(coverageBefore*100) / 100,
		CoverageAfter:      coverageAfter,
		CoverageGapPercent: math.Round(coverageGapPercent*100) / 100,
		RecommendedSolution: AnganwadiRecommendedSolution{
			TotalNewAnganwadi: totalNewAnganwadi,
			ChildrenCovered:   childrenCovered,
			ClusterLocations:  solution.AnganwadiDetails,
			EstimatedCost:     math.Round(totalCost),
			CostBreakdown:     costBreakdown,
		},
		ExpectedImpact: []string{
			"improved_child_support",
			"better_nutrition_access",
			"reduced_travel_distance",
			"improved_early_education_access",
		},
		GeographicInsight: "Clusters of children are located away from existing Anganwadi facilities.",
	}

	solution.RecommendedSolution = map[string]any{
		"total_new_anganwadi": totalNewAnganwadi,
		"children_covered":    childrenCovered,
		"estimated_cost":      math.Round(totalCost),
		"cost_breakdown":      costBreakdown,
	}

	solution.AnganwadiAnalysis = &AnganwadiAnalysis{
		AffectedHouses:   len(affected),
		AffectedChildren: affectedChildren,
		CoveragePercent:  math.Round(coverageBefore*100) / 100,
		GapPercent:       math.Round(coverageGapPercent*100) / 100,
		NewAnganwadis:    totalNewAnganwadi,
		ChildrenCovered:  childrenCovered,
		Clusters:         len(clusters),
		SolutionType:     "anganwadi_infra_plan",
	}

	solution.Problem = fmt.Sprintf("Children households with Anganwadi access gap (%d houses)", len(affected))
	if totalNewAnganwadi > 0 {
		solution.SolutionText = fmt.Sprintf("Recommend %d new Anganwadi center(s) to cover %d children across affected clusters.", totalNewAnganwadi, childrenCovered)
	} else {
		solution.SolutionText = "No new Anganwadi center required; low-density clusters can be served by outreach and transport support."
	}
	solution.Impact = fmt.Sprintf("Anganwadi support expands from %.1f%% to %.1f%% for children-focused households.", coverageBefore, coverageAfter)

	return solution
}

func generateHospitalSolution(solution *Solution, houses []House, facilities []Facility) *Solution {
	totalHouses := len(houses)
	if totalHouses == 0 {
		solution.HospitalDetails = []HospitalProposedFacility{}
		solution.HospitalPlan = &HospitalInfraPlan{
			SolutionType:          "hospital_infra_plan",
			IndividualMobileUnits: 0,
			SubCenters:            0,
			PrimaryCenters:        0,
			ProposedFacilities:    []HospitalProposedFacility{},
			RecommendedSolution: HospitalRecommendedSolution{
				SubCenters:     0,
				PrimaryCenters: 0,
				EstimatedCost:  0,
				CostBreakdown: map[string]float64{
					"health_sub_center":     0,
					"primary_health_center": 0,
				},
			},
		}
		solution.RecommendedSolution = map[string]any{
			"sub_centers_required":            0,
			"primary_health_centers_required": 0,
			"estimated_cost":                  0,
			"cost_breakdown": map[string]float64{
				"health_sub_center":     0,
				"primary_health_center": 0,
			},
		}
		solution.HospitalAnalysis = &HospitalAnalysis{}
		solution.EstimatedCost = 0
		solution.Problem = "No households found for hospital access evaluation"
		solution.SolutionText = "No intervention required"
		solution.Impact = "N/A"
		return solution
	}

	affected := []House{}
	covered := 0
	affectedPopulation := 0
	hospitalFacilities := filterFacilitiesByType(facilities, []string{"hospital"})
	totalHospitals := len(hospitalFacilities)
	totalPopulation := 0

	nearestHospitalDistanceKm := func(h House) float64 {
		if len(hospitalFacilities) == 0 {
			return math.Inf(1)
		}

		minDistanceKm := math.MaxFloat64
		for i := range hospitalFacilities {
			distanceKm := calculateDistanceMeters(h.Lat, h.Lng, hospitalFacilities[i].Lat, hospitalFacilities[i].Lng) / 1000.0
			if distanceKm < minDistanceKm {
				minDistanceKm = distanceKm
			}
		}

		if minDistanceKm == math.MaxFloat64 {
			return math.Inf(1)
		}
		return minDistanceKm
	}

	for _, h := range houses {
		totalPopulation += h.Members

		distanceKm := nearestHospitalDistanceKm(h)
		travelTimeMinutes := (distanceKm / 30.0) * 60.0

		conditionA := distanceKm > 5
		conditionB := h.HospitalDistance > 5
		conditionC := h.RoadMissing == 1 && distanceKm > 2
		conditionD := travelTimeMinutes > 20

		if conditionA || conditionB || conditionC || conditionD {
			affected = append(affected, h)
			affectedPopulation += h.Members
			solution.AffectedHouses = append(solution.AffectedHouses, IssueLocation{Lat: h.Lat, Lng: h.Lng})
		} else {
			covered++
		}
	}

	overloadFlag := false
	populationPerHospital := 0.0
	if totalHospitals == 0 {
		overloadFlag = true
	} else {
		populationPerHospital = float64(totalPopulation) / float64(totalHospitals)
		overloadFlag = populationPerHospital > 25000
	}

	if len(affected) == 0 && !overloadFlag {
		solution.HospitalDetails = []HospitalProposedFacility{}
		solution.HospitalPlan = &HospitalInfraPlan{
			SolutionType:          "hospital_infra_plan",
			IndividualMobileUnits: 0,
			SubCenters:            0,
			PrimaryCenters:        0,
			ProposedFacilities:    []HospitalProposedFacility{},
			RecommendedSolution: HospitalRecommendedSolution{
				SubCenters:     0,
				PrimaryCenters: 0,
				EstimatedCost:  0,
				CostBreakdown: map[string]float64{
					"health_sub_center":     0,
					"primary_health_center": 0,
				},
			},
		}
		solution.RecommendedSolution = map[string]any{
			"sub_centers_required":            0,
			"primary_health_centers_required": 0,
			"estimated_cost":                  0,
			"cost_breakdown": map[string]float64{
				"health_sub_center":     0,
				"primary_health_center": 0,
			},
		}
		solution.HospitalAnalysis = &HospitalAnalysis{}
		solution.EstimatedCost = 0
		solution.Problem = "No households with hospital access gap"
		solution.SolutionText = "No intervention required"
		solution.Impact = "N/A"
		return solution
	}

	clusters, _ := detectWaterClusters(affected, 500, 1)
	solution.Connections = []Connection{}
	solution.HospitalDetails = []HospitalProposedFacility{}

	mobileUnits := 0
	subCenters := 0
	primaryCenters := 0

	for _, cluster := range clusters {
		coveredHouses := make([]int, 0, len(cluster.HouseIdx))
		peopleImpacted := 0
		connectionPaths := make([][]PathCoordinate, 0, len(cluster.HouseIdx))

		for _, idx := range cluster.HouseIdx {
			h := affected[idx]
			coveredHouses = append(coveredHouses, h.HouseID)
			peopleImpacted += h.Members
			connectionPath := []PathCoordinate{{Lat: cluster.CenterLat, Lng: cluster.CenterLng}, {Lat: h.Lat, Lng: h.Lng}}
			connectionPaths = append(connectionPaths, connectionPath)
			solution.Connections = append(solution.Connections, Connection{
				HouseLat:     h.Lat,
				HouseLng:     h.Lng,
				FacilityLat:  cluster.CenterLat,
				FacilityLng:  cluster.CenterLng,
				Distance:     calculateDistanceMeters(h.Lat, h.Lng, cluster.CenterLat, cluster.CenterLng),
				FacilityName: "Proposed Healthcare Facility",
				Color:        "#1e88e5",
			})
		}

		facilityType := classifyHospitalFacilityType(len(cluster.HouseIdx))
		switch facilityType {
		case "mobile_medical_unit":
			mobileUnits++
		case "health_sub_center":
			subCenters++
		default:
			primaryCenters++
		}

		solution.HospitalDetails = append(solution.HospitalDetails, HospitalProposedFacility{
			ClusterID:       cluster.ID,
			Type:            facilityType,
			Lat:             cluster.CenterLat,
			Lng:             cluster.CenterLng,
			CoveredHouses:   coveredHouses,
			PeopleImpacted:  peopleImpacted,
			ConnectionPaths: connectionPaths,
		})
	}

	if overloadFlag {
		centerLat, centerLng := findClusterCenter(houses)
		overloadFacility := HospitalProposedFacility{
			ClusterID:       len(solution.HospitalDetails) + 1,
			Type:            "primary_health_center",
			Lat:             centerLat,
			Lng:             centerLng,
			CoveredHouses:   []int{},
			PeopleImpacted:  totalPopulation,
			ConnectionPaths: [][]PathCoordinate{},
		}
		solution.HospitalDetails = append(solution.HospitalDetails, overloadFacility)
		primaryCenters++
	}

	coveragePercent := 0.0
	gapPercent := 0.0
	if totalHouses > 0 {
		coveragePercent = (float64(covered) / float64(totalHouses)) * 100
		gapPercent = (float64(len(affected)) / float64(totalHouses)) * 100
	}

	subCenterCost := getInfraCost(db, "health_sub_center")
	phcCost := getInfraCost(db, "primary_health_center")
	totalCost :=
		(float64(subCenters) * subCenterCost) +
			(float64(primaryCenters) * phcCost)

	solution.HospitalPlan = &HospitalInfraPlan{
		SolutionType:          "hospital_infra_plan",
		IndividualMobileUnits: mobileUnits,
		SubCenters:            subCenters,
		PrimaryCenters:        primaryCenters,
		ProposedFacilities:    solution.HospitalDetails,
		RecommendedSolution: HospitalRecommendedSolution{
			SubCenters:     subCenters,
			PrimaryCenters: primaryCenters,
			EstimatedCost:  math.Round(totalCost),
			CostBreakdown: map[string]float64{
				"health_sub_center":     float64(subCenters) * subCenterCost,
				"primary_health_center": float64(primaryCenters) * phcCost,
			},
		},
	}

	solution.EstimatedCost = math.Round(totalCost)
	solution.CostBreakdown = map[string]float64{
		"health_sub_center":     float64(subCenters) * subCenterCost,
		"primary_health_center": float64(primaryCenters) * phcCost,
	}

	solution.RecommendedSolution = map[string]any{
		"sub_centers_required":            subCenters,
		"primary_health_centers_required": primaryCenters,
		"estimated_cost":                  math.Round(totalCost),
		"cost_breakdown":                  solution.CostBreakdown,
	}

	solution.HospitalAnalysis = &HospitalAnalysis{
		AffectedHouses:     len(affected),
		AffectedPopulation: affectedPopulation,
		CoveragePercent:    math.Round(coveragePercent*100) / 100,
		GapPercent:         math.Round(gapPercent*100) / 100,
		MobileUnits:        mobileUnits,
		SubCenters:         subCenters,
		PrimaryCenters:     primaryCenters,
		Clusters:           len(clusters),
		SolutionType:       "hospital_infra_plan",
	}

	solution.Problem = fmt.Sprintf("Households with poor hospital access (%d households)", len(affected))
	solution.SolutionText = fmt.Sprintf("Deploy %d mobile medical unit(s), establish %d health sub center(s), and construct %d primary health center(s) based on clustered demand.", mobileUnits, subCenters, primaryCenters)
	if overloadFlag {
		solution.Impact = fmt.Sprintf("Coverage %.1f%% with %d affected households; village hospital load is high (%.0f people per hospital), so additional primary care capacity is proposed.", coveragePercent, len(affected), populationPerHospital)
	} else {
		solution.Impact = fmt.Sprintf("Coverage %.1f%% with %d affected households; proposed healthcare infrastructure targets 100%% access within 5 km.", coveragePercent, len(affected))
	}

	return solution
}

func classifyWastewaterSolutionType(clusterSize int) string {
	if clusterSize <= 1 {
		return "individual_soak_pit"
	}
	if clusterSize <= 5 {
		return "shared_soak_pit"
	}
	if clusterSize <= 15 {
		return "drainage_pipeline"
	}
	return "mini_treatment_plant"
}

func generateWastewaterSolution(solution *Solution, houses []House) *Solution {
	totalHouses := len(houses)
	affected := []House{}
	available := []House{}
	affectedPopulation := 0

	for _, h := range houses {
		if h.Drainage == 0 || h.Soakpit == 0 || h.Cleanliness <= 1 {
			affected = append(affected, h)
			affectedPopulation += h.Members
			solution.AffectedHouses = append(solution.AffectedHouses, IssueLocation{Lat: h.Lat, Lng: h.Lng})
		} else {
			available = append(available, h)
		}
	}

	solution.WastewaterAvailableHouses = []ElectrifiedHouse{}
	for _, h := range available {
		solution.WastewaterAvailableHouses = append(solution.WastewaterAvailableHouses, ElectrifiedHouse{HouseID: h.HouseID, Lat: h.Lat, Lng: h.Lng})
	}

	if len(affected) == 0 {
		solution.WastewaterDetails = []WastewaterSolutionDetail{}
		solution.WastewaterPlan = &WastewaterInfraPlan{
			SolutionType:        "wastewater_infra_plan",
			AffectedHousesCount: 0,
			AffectedPopulation:  0,
			CoverageGapPercent:  0,
			CoverageBefore:      100,
			CoverageAfter:       100,
			RecommendedSolution: WastewaterRecommendedSolution{
				IndividualSoakPits:  0,
				SharedSoakPits:      0,
				DrainagePipelines:   0,
				MiniTreatmentPlants: 0,
				EstimatedCost:       0,
				CostBreakdown: map[string]float64{
					"individual_soakpit": 0,
					"shared_soakpit":     0,
					"drainage_line":      0,
					"treatment_plant":    0,
				},
			},
			Clusters: []WastewaterSolutionDetail{},
		}
		solution.RecommendedSolution = map[string]any{
			"individual_soak_pits_required":  0,
			"shared_soak_pits_required":      0,
			"drainage_pipelines_required":    0,
			"mini_treatment_plants_required": 0,
			"estimated_cost":                 0,
			"cost_breakdown": map[string]float64{
				"individual_soakpit": 0,
				"shared_soakpit":     0,
				"drainage_line":      0,
				"treatment_plant":    0,
			},
		}
		solution.WastewaterAnalysis = &WastewaterAnalysis{}
		solution.EstimatedCost = 0
		solution.Problem = "No households with wastewater management gaps"
		solution.SolutionText = "No intervention required"
		solution.Impact = "N/A"
		return solution
	}

	clusters, _ := detectWaterClusters(affected, 100, 1)
	solution.WastewaterDetails = []WastewaterSolutionDetail{}
	solution.Connections = []Connection{}

	individualSoakPits := 0
	sharedSoakPits := 0
	drainagePipelines := 0
	miniTreatmentPlants := 0

	for _, cluster := range clusters {
		coveredHouses := make([]int, 0, len(cluster.HouseIdx))
		peopleImpacted := 0
		connectionPaths := make([][]PathCoordinate, 0, len(cluster.HouseIdx))

		solutionType := classifyWastewaterSolutionType(len(cluster.HouseIdx))
		switch solutionType {
		case "individual_soak_pit":
			individualSoakPits += len(cluster.HouseIdx)
		case "shared_soak_pit":
			sharedSoakPits++
		case "drainage_pipeline":
			drainagePipelines++
		default:
			miniTreatmentPlants++
		}

		for _, idx := range cluster.HouseIdx {
			h := affected[idx]
			coveredHouses = append(coveredHouses, h.HouseID)
			peopleImpacted += h.Members

			if solutionType == "shared_soak_pit" || solutionType == "drainage_pipeline" || solutionType == "mini_treatment_plant" {
				path := []PathCoordinate{{Lat: cluster.CenterLat, Lng: cluster.CenterLng}, {Lat: h.Lat, Lng: h.Lng}}
				connectionPaths = append(connectionPaths, path)
				solution.Connections = append(solution.Connections, Connection{
					HouseLat:     h.Lat,
					HouseLng:     h.Lng,
					FacilityLat:  cluster.CenterLat,
					FacilityLng:  cluster.CenterLng,
					Distance:     calculateDistanceMeters(h.Lat, h.Lng, cluster.CenterLat, cluster.CenterLng),
					FacilityName: "Proposed Wastewater Facility",
					Color:        "#1e88e5",
				})
			}
		}

		solution.WastewaterDetails = append(solution.WastewaterDetails, WastewaterSolutionDetail{
			ClusterID:       cluster.ID,
			Type:            solutionType,
			Lat:             cluster.CenterLat,
			Lng:             cluster.CenterLng,
			CoveredHouses:   coveredHouses,
			PeopleImpacted:  peopleImpacted,
			ConnectionPaths: connectionPaths,
		})
	}

	coverageBefore := 0.0
	coverageGapPercent := 0.0
	if totalHouses > 0 {
		coverageBefore = (float64(len(available)) / float64(totalHouses)) * 100
		coverageGapPercent = (float64(len(affected)) / float64(totalHouses)) * 100
	}

	soakPitCost := getInfraCost(db, "individual_soakpit")
	sharedSoakPitCost := getInfraCost(db, "shared_soakpit")
	drainageCost := getInfraCost(db, "drainage_line")
	treatmentCost := getInfraCost(db, "treatment_plant")

	totalCost :=
		(float64(individualSoakPits) * soakPitCost) +
			(float64(sharedSoakPits) * sharedSoakPitCost) +
			(float64(drainagePipelines) * drainageCost) +
			(float64(miniTreatmentPlants) * treatmentCost)

	solution.WastewaterPlan = &WastewaterInfraPlan{
		SolutionType:        "wastewater_infra_plan",
		AffectedHousesCount: len(affected),
		AffectedPopulation:  affectedPopulation,
		CoverageGapPercent:  math.Round(coverageGapPercent*100) / 100,
		CoverageBefore:      math.Round(coverageBefore*100) / 100,
		CoverageAfter:       100,
		RecommendedSolution: WastewaterRecommendedSolution{
			IndividualSoakPits:  individualSoakPits,
			SharedSoakPits:      sharedSoakPits,
			DrainagePipelines:   drainagePipelines,
			MiniTreatmentPlants: miniTreatmentPlants,
			EstimatedCost:       math.Round(totalCost),
			CostBreakdown: map[string]float64{
				"individual_soakpit": float64(individualSoakPits) * soakPitCost,
				"shared_soakpit":     float64(sharedSoakPits) * sharedSoakPitCost,
				"drainage_line":      float64(drainagePipelines) * drainageCost,
				"treatment_plant":    float64(miniTreatmentPlants) * treatmentCost,
			},
		},
		Clusters: solution.WastewaterDetails,
	}

	solution.EstimatedCost = math.Round(totalCost)
	solution.CostBreakdown = map[string]float64{
		"individual_soakpit": float64(individualSoakPits) * soakPitCost,
		"shared_soakpit":     float64(sharedSoakPits) * sharedSoakPitCost,
		"drainage_line":      float64(drainagePipelines) * drainageCost,
		"treatment_plant":    float64(miniTreatmentPlants) * treatmentCost,
	}

	solution.RecommendedSolution = map[string]any{
		"individual_soak_pits_required":  individualSoakPits,
		"shared_soak_pits_required":      sharedSoakPits,
		"drainage_pipelines_required":    drainagePipelines,
		"mini_treatment_plants_required": miniTreatmentPlants,
		"estimated_cost":                 math.Round(totalCost),
		"cost_breakdown":                 solution.CostBreakdown,
	}

	solution.WastewaterAnalysis = &WastewaterAnalysis{
		AffectedHouses:      len(affected),
		AffectedPopulation:  affectedPopulation,
		CoveragePercent:     math.Round(coverageBefore*100) / 100,
		GapPercent:          math.Round(coverageGapPercent*100) / 100,
		IndividualSoakPits:  individualSoakPits,
		SharedSoakPits:      sharedSoakPits,
		DrainagePipelines:   drainagePipelines,
		MiniTreatmentPlants: miniTreatmentPlants,
		Clusters:            len(clusters),
		SolutionType:        "wastewater_infra_plan",
	}

	solution.Problem = fmt.Sprintf("Households with poor wastewater disposal (%d households)", len(affected))
	solution.SolutionText = fmt.Sprintf("Construct %d individual soak pit(s), %d shared soak pit unit(s), %d drainage pipeline cluster(s), and %d mini treatment plant(s).", individualSoakPits, sharedSoakPits, drainagePipelines, miniTreatmentPlants)
	solution.Impact = fmt.Sprintf("Wastewater coverage improves %.1f%% to 100%% for %d affected households.", coverageBefore, len(affected))

	return solution
}

func generateWaterSolution(solution *Solution, houses []House, facilities []Facility) *Solution {
	totalHouses := len(houses)
	affected := []House{}
	available := []House{}
	affectedPopulation := 0

	for _, h := range houses {
		if h.DrinkingWater == 0 {
			affected = append(affected, h)
			affectedPopulation += h.Members
		} else {
			available = append(available, h)
		}
	}

	for _, h := range affected {
		solution.AffectedHouses = append(solution.AffectedHouses, IssueLocation{Lat: h.Lat, Lng: h.Lng})
	}

	solution.WaterAvailableHouses = []ElectrifiedHouse{}
	for _, h := range available {
		solution.WaterAvailableHouses = append(solution.WaterAvailableHouses, ElectrifiedHouse{HouseID: h.HouseID, Lat: h.Lat, Lng: h.Lng})
	}

	waterSources := []WaterSource{}
	tankSources := []WaterSource{}
	for _, f := range facilities {
		sourceType := strings.ToLower(strings.TrimSpace(f.Type))
		if sourceType != "water_tank" {
			continue
		}

		source := WaterSource{
			Name: f.Name,
			Type: sourceType,
			Lat:  f.Lat,
			Lng:  f.Lng,
		}
		waterSources = append(waterSources, source)
		tankSources = append(tankSources, source)
	}

	clustersDetected := 0

	if len(tankSources) == 0 && len(affected) > 0 {
		sumLat := 0.0
		sumLng := 0.0
		for _, h := range affected {
			sumLat += h.Lat
			sumLng += h.Lng
		}
		fallbackTank := WaterSource{
			Name:       "Proposed Water Tank",
			Type:       "water_tank",
			Lat:        sumLat / float64(len(affected)),
			Lng:        sumLng / float64(len(affected)),
			IsProposed: true,
		}
		waterSources = append(waterSources, fallbackTank)
		tankSources = append(tankSources, fallbackTank)
	}

	type pipelineNode struct {
		Coord PathCoordinate
		Name  string
		Type  string
	}

	pipelineNodes := make([]pipelineNode, 0, len(tankSources)+len(available)+len(affected))
	for _, tank := range tankSources {
		pipelineNodes = append(pipelineNodes, pipelineNode{
			Coord: PathCoordinate{Lat: tank.Lat, Lng: tank.Lng},
			Name:  tank.Name,
			Type:  "water_tank",
		})
	}

	for _, h := range available {
		pipelineNodes = append(pipelineNodes, pipelineNode{
			Coord: PathCoordinate{Lat: h.Lat, Lng: h.Lng},
			Name:  fmt.Sprintf("Water House %d", h.HouseID),
			Type:  "water_house",
		})
	}

	findNearestPipelineNode := func(h House) (pipelineNode, float64, bool) {
		bestDistance := math.MaxFloat64
		bestNode := pipelineNode{}
		for _, node := range pipelineNodes {
			d := calculateDistanceMeters(h.Lat, h.Lng, node.Coord.Lat, node.Coord.Lng)
			if d < bestDistance {
				bestDistance = d
				bestNode = node
			}
		}
		if bestDistance == math.MaxFloat64 {
			return pipelineNode{}, 0, false
		}
		return bestNode, bestDistance, true
	}

	solution.WaterDetails = []WaterSolutionHouse{}
	pipelineLength := 0.0
	pipelineExtensionCount := 0
	branchCount := 0
	handpumpCount := 0
	connected := map[int]bool{}

	remaining := map[int]House{}
	for _, h := range affected {
		remaining[h.HouseID] = h
	}

	for len(remaining) > 0 {
		bestHouseID := -1
		bestHouse := House{}
		bestNode := pipelineNode{}
		bestDistance := math.MaxFloat64

		for houseID, h := range remaining {
			node, d, ok := findNearestPipelineNode(h)
			if !ok {
				continue
			}
			if d < bestDistance {
				bestDistance = d
				bestNode = node
				bestHouse = h
				bestHouseID = houseID
			}
		}

		if bestHouseID == -1 {
			break
		}

		start := bestNode.Coord
		target := PathCoordinate{Lat: bestHouse.Lat, Lng: bestHouse.Lng}
		path := []PathCoordinate{start, target}

		src := WaterSource{
			Name: bestNode.Name,
			Type: bestNode.Type,
			Lat:  bestNode.Coord.Lat,
			Lng:  bestNode.Coord.Lng,
		}
		detail := WaterSolutionHouse{
			HouseID:          bestHouse.HouseID,
			AffectedHouse:    target,
			NearestSource:    &src,
			DistanceMeters:   pathLengthMeters(path),
			SolutionType:     "pipeline extension",
			ConnectionPath:   path,
			MainPipelinePath: path,
			BranchPath:       nil,
			HousePath:        nil,
			ClusterID:        0,
			RequiresHandpump: false,
		}

		pipelineLength += detail.DistanceMeters
		pipelineExtensionCount++

		solution.Connections = append(solution.Connections, Connection{
			HouseLat:     bestHouse.Lat,
			HouseLng:     bestHouse.Lng,
			FacilityLat:  src.Lat,
			FacilityLng:  src.Lng,
			Distance:     detail.DistanceMeters,
			FacilityName: src.Name,
			Color:        "#00bcd4",
		})

		solution.WaterDetails = append(solution.WaterDetails, detail)
		connected[bestHouse.HouseID] = true
		delete(remaining, bestHouseID)

		pipelineNodes = append(pipelineNodes, pipelineNode{
			Coord: target,
			Name:  fmt.Sprintf("Connected House %d", bestHouse.HouseID),
			Type:  "connected_house",
		})
	}

	if len(solution.WaterDetails) < len(affected) {
		for _, h := range affected {
			if connected[h.HouseID] {
				continue
			}

			node, _, ok := findNearestPipelineNode(h)
			if !ok {
				continue
			}

			start := node.Coord
			target := PathCoordinate{Lat: h.Lat, Lng: h.Lng}
			path := []PathCoordinate{start, target}

			sourceNode := WaterSource{
				Name: node.Name,
				Type: node.Type,
				Lat:  node.Coord.Lat,
				Lng:  node.Coord.Lng,
			}
			detail := WaterSolutionHouse{
				HouseID:          h.HouseID,
				AffectedHouse:    target,
				NearestSource:    &sourceNode,
				DistanceMeters:   pathLengthMeters(path),
				SolutionType:     "pipeline extension",
				ConnectionPath:   path,
				MainPipelinePath: path,
				BranchPath:       nil,
				HousePath:        nil,
				ClusterID:        0,
				RequiresHandpump: false,
			}

			pipelineLength += detail.DistanceMeters
			pipelineExtensionCount++

			solution.Connections = append(solution.Connections, Connection{
				HouseLat:     h.Lat,
				HouseLng:     h.Lng,
				FacilityLat:  sourceNode.Lat,
				FacilityLng:  sourceNode.Lng,
				Distance:     detail.DistanceMeters,
				FacilityName: sourceNode.Name,
				Color:        "#00bcd4",
			})

			solution.WaterDetails = append(solution.WaterDetails, detail)
			connected[h.HouseID] = true
			pipelineNodes = append(pipelineNodes, pipelineNode{
				Coord: target,
				Name:  fmt.Sprintf("Connected House %d", h.HouseID),
				Type:  "connected_house",
			})
		}
	}

	coveragePercent := 0.0
	gapPercent := 0.0
	if totalHouses > 0 {
		coveragePercent = (float64(len(available)) / float64(totalHouses)) * 100
		gapPercent = (float64(len(affected)) / float64(totalHouses)) * 100
	}

	handpumpRequired := 0
	for _, src := range waterSources {
		if src.Type == "handpump" && src.IsProposed {
			handpumpRequired++
		}
	}

	solutionType := summarizeWaterSolutionType(pipelineExtensionCount, branchCount, handpumpCount)

	solution.WaterSources = waterSources
	solution.WaterAnalysis = &WaterAnalysis{
		AffectedHouses:     len(affected),
		AffectedPopulation: affectedPopulation,
		CoveragePercent:    math.Round(coveragePercent*100) / 100,
		GapPercent:         math.Round(gapPercent*100) / 100,
		PipelineLength:     math.Round(pipelineLength*100) / 100,
		HandpumpRequired:   handpumpRequired,
		ClustersDetected:   clustersDetected,
		SolutionType:       solutionType,
	}

	solution.Problem = fmt.Sprintf("Households without drinking water coverage (%d households)", len(affected))
	solution.SolutionText = "Incremental nearest-node pipeline expansion connects each affected house to the existing water network."
	solution.Impact = fmt.Sprintf("Coverage %.1f%% with %d affected households; proposed improvements target 100%% access.", coveragePercent, len(affected))

	return solution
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
		solution.EstimatedCost = 0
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
	totalTransformers := 0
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
			totalTransformers++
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

	poleCost := getInfraCost(db, "electric_pole")
	transformerCost := getInfraCost(db, "transformer")
	connectionCost := getInfraCost(db, "house_wiring")

	totalCost :=
		(float64(totalPoles) * poleCost) +
			(float64(totalTransformers) * transformerCost) +
			(float64(connectedCount) * connectionCost)

	solution.EstimatedCost = math.Round(totalCost)
	solution.CostBreakdown = map[string]float64{
		"electric_pole": float64(totalPoles) * poleCost,
		"transformer":   float64(totalTransformers) * transformerCost,
		"house_wiring":  float64(connectedCount) * connectionCost,
	}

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

const schoolCoverageThresholdMeters = 2000.0
const hospitalCoverageThresholdMeters = 5000.0
const anganwadiCoverageThresholdMeters = 1000.0

func findNearestFacilityDistanceMeters(house House, facilities []Facility) (float64, bool) {
	if len(facilities) == 0 {
		return 0, false
	}

	minDist := math.MaxFloat64
	for i := range facilities {
		dist := calculateDistanceMeters(house.Lat, house.Lng, facilities[i].Lat, facilities[i].Lng)
		if dist < minDist {
			minDist = dist
		}
	}

	if minDist == math.MaxFloat64 {
		return 0, false
	}

	return minDist, true
}

func hasFacilityGapByDistance(house House, facilities []Facility, thresholdMeters float64) bool {
	distanceMeters, ok := findNearestFacilityDistanceMeters(house, facilities)
	if !ok {
		// No facility available means house is uncovered.
		return true
	}
	return distanceMeters > thresholdMeters
}

func filterAnganwadiFacilities(facilities []Facility) []Facility {
	filtered := make([]Facility, 0, len(facilities))
	for _, f := range facilities {
		if strings.ToLower(strings.TrimSpace(f.Type)) != "school" {
			continue
		}
		if strings.Contains(strings.ToLower(f.Name), "anganwadi") {
			filtered = append(filtered, f)
		}
	}
	return filtered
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
		"Anganwadi Gap":               "#ff7043", // deep orange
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
		return generateWaterSolution(solution, houses, facilities)

	case "Low Toilet Coverage":
		return generateToiletSolution(solution, houses)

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
		return generateWastewaterSolution(solution, houses)

	case "Anganwadi Gap":
		return generateAnganwadiSolution(solution, houses, facilities)

	case "School Gap":
		schoolFacilities := filterFacilitiesByType(facilities, []string{"school"})
		for _, h := range houses {
			if hasFacilityGapByDistance(h, schoolFacilities, schoolCoverageThresholdMeters) {
				affectedHouses = append(affectedHouses, h)
			}
		}
		facilityTypes = []string{"school"}
		problemText = "School infrastructure gap in village"

	case "Hospital Access Gap":
		return generateHospitalSolution(solution, houses, facilities)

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
	if issue == "School Gap" {
		coverage = schoolCoverageThresholdMeters
	}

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
		if issue == "School Gap" {
			dist = calculateDistanceMeters(h.Lat, h.Lng, nearest.Lat, nearest.Lng)
		}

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

	if issue == "School Gap" {
		schoolCost := getInfraCost(db, "primary_school")
		numNewSchools := 0
		if len(uncoveredHouses) > 0 {
			numNewSchools = int(math.Ceil(float64(len(uncoveredHouses)) / 400.0))
		}

		totalCost := float64(numNewSchools) * schoolCost
		solution.EstimatedCost = math.Round(totalCost)
		solution.CostBreakdown = map[string]float64{
			"primary_school": float64(numNewSchools) * schoolCost,
		}
		solution.SchoolPlan = &SchoolInfraPlan{
			SolutionType: "school_infra_plan",
			RecommendedSolution: SchoolRecommendedSolution{
				NewSchoolsRequired: numNewSchools,
				EstimatedCost:      math.Round(totalCost),
				CostBreakdown:      solution.CostBreakdown,
			},
		}
		solution.RecommendedSolution = map[string]any{
			"new_schools_required": numNewSchools,
			"estimated_cost":       math.Round(totalCost),
			"cost_breakdown":       solution.CostBreakdown,
		}
	}

	solution.Impact = fmt.Sprintf("Covers %d of %d households (%.1f%% coverage)", coveredCount, len(affectedHouses), float64(coveredCount)*100/float64(len(affectedHouses)))

	return solution
}
