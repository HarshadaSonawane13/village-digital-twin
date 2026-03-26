package main

type House struct {
	HouseID    int
	Lat        float64
	Lng        float64
	VillageID  int
	VillageLat float64
	VillageLng float64

	Members int

	Water       float64
	Drainage    float64
	Road        float64
	Cleanliness float64

	// Survey extended fields
	DrinkingWater      int
	TapWater           int
	Toilet             int
	Soakpit            int
	Electricity        int
	AccessRoad         int
	RoadMissing        int
	SchoolAvailable    int
	AnganwadiAvailable int
	HospitalDistance   float64
	KutchaHouse        int
	PmayNeeded         int
	VillageName        string
}

type FacilityGaps struct {
	AnganwadiGap int `json:"anganwadi_gap"`
	SchoolGap    int `json:"school_gap"`
	HospitalGap  int `json:"hospital_gap"`
}

type FacilityLocation struct {
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
	Name string  `json:"name"`
}

type FacilityLocations struct {
	Schools    []FacilityLocation `json:"schools"`
	Hospitals  []FacilityLocation `json:"hospitals"`
	Anganwadis []FacilityLocation `json:"anganwadis"`
}

type IssueLocation struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Facility struct {
	Name string  `json:"name"`
	Type string  `json:"type"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

type Area struct {
	AreaID    string `json:"area_id"`
	VillageID int    `json:"-"`

	Coordinates [][]float64 `json:"coordinates"`

	Population int `json:"population"`

	DevelopmentScore float64 `json:"development_score"`

	RiskScore int `json:"risk_score"`

	Category string `json:"category"`

	Issues []string `json:"issues"`

	Reasons []string `json:"reasons"`

	Solutions []string `json:"solutions"`

	Water float64 `json:"water"`

	Drainage float64 `json:"drainage"`

	Road float64 `json:"road"`

	Cleanliness float64 `json:"cleanliness"`

	Count int `json:"count"`

	FacilityLocations FacilityLocations `json:"facility_locations"`
	FacilityGaps      FacilityGaps      `json:"facility_gaps"`
	IssueCounts       map[string]int    `json:"issue_counts"`

	VillageName string `json:"village_name"`
}

type Connection struct {
	HouseLat     float64 `json:"house_lat"`
	HouseLng     float64 `json:"house_lng"`
	FacilityLat  float64 `json:"facility_lat"`
	FacilityLng  float64 `json:"facility_lng"`
	Distance     float64 `json:"distance"`
	FacilityName string  `json:"facility_name"`
	Color        string  `json:"color"`
}

type PathCoordinate struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type ElectricitySolutionHouse struct {
	HouseID                 int              `json:"house_id"`
	AffectedHouse           PathCoordinate   `json:"affected_house"`
	NearestElectrifiedHouse *PathCoordinate  `json:"nearest_electrified_house,omitempty"`
	DistanceMeters          float64          `json:"distance_meters"`
	PolesRequired           int              `json:"poles_required"`
	SolutionType            string           `json:"solution_type"`
	ConnectionPath          []PathCoordinate `json:"connection_path"`
	PoleCoordinates         []PathCoordinate `json:"pole_coordinates"`
}

type ElectrifiedHouse struct {
	HouseID int     `json:"house_id"`
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
}

type SuggestedFacility struct {
	Lat             float64 `json:"lat"`
	Lng             float64 `json:"lng"`
	Type            string  `json:"type"`
	Reason          string  `json:"reason"`
	CoveredHouses   int     `json:"covered_houses"`
	UncoveredHouses int     `json:"uncovered_houses"`
}

type Solution struct {
	Issue               string                     `json:"issue"`
	AffectedHouses      []IssueLocation            `json:"affected_houses"`
	Connections         []Connection               `json:"connections"`
	ElectricityDetails  []ElectricitySolutionHouse `json:"electricity_details,omitempty"`
	ElectrifiedHouses   []ElectrifiedHouse         `json:"electrified_houses,omitempty"`
	SuggestedFacility   *SuggestedFacility         `json:"suggested_facility"`
	Problem             string                     `json:"problem"`
	SolutionText        string                     `json:"solution"`
	Impact              string                     `json:"impact"`
	Distance            string                     `json:"distance"`
	NearestFacilityName string                     `json:"nearest_facility_name"`
	Color               string                     `json:"color"`
}
