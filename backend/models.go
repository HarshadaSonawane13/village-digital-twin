package main

type House struct {
	Lat         float64
	Lng         float64
	Members     int
	Water       int
	Drainage    int
	Road        int
	Cleanliness int
}

type Area struct {
	AreaID           string      `json:"area_id"`
	Coordinates      [][]float64 `json:"coordinates"`
	Population       int         `json:"population"`
	DevelopmentScore float64     `json:"development_score"`
	RiskScore        int         `json:"risk_score"`
	Category         string      `json:"category"`
	Issues           []string    `json:"issues"`
	Reasons          []string    `json:"reasons"`
	Solutions        []string    `json:"solutions"`

	// internal fields
	Water       float64
	Drainage    float64
	Road        float64
	Cleanliness float64
	Count       int
}
