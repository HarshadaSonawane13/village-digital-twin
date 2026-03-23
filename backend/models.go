package main

type House struct {
	Lat float64
	Lng float64

	Members int

	Water       float64
	Drainage    float64
	Road        float64
	Cleanliness float64
}

type Area struct {
	AreaID string `json:"area_id"`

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
}
