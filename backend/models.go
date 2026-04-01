package main

type House struct {
	HouseID    int
	Lat        float64
	Lng        float64
	VillageID  int
	VillageLat float64
	VillageLng float64

	Members  int
	Children int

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

type IssueSummary struct {
	IssueName          string  `json:"issue_name"`
	Households         int     `json:"households"`
	AffectedPopulation int     `json:"affected_population"`
	PriorityScore      float64 `json:"priority_score"`
	PriorityLevel      string  `json:"priority_level"`
}

type SchemeCoverageItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Eligible   int    `json:"eligible"`
	Covered    int    `json:"covered"`
	GapPercent int    `json:"gap_percent"`
}

type SchemeCoverageResponse struct {
	Schemes []SchemeCoverageItem `json:"schemes"`
}

type SchemeStatusDetail struct {
	SchemeID  string `json:"scheme_id"`
	Eligible  int    `json:"eligible"`
	Applied   int    `json:"applied"`
	Approved  int    `json:"approved"`
	Rejected  int    `json:"rejected"`
	Benefited int    `json:"benefited"`
	Gap       int    `json:"gap"`
}

type SchemeStatusResponse struct {
	Schemes []SchemeStatusDetail `json:"schemes"`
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

type WaterSource struct {
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
	IsProposed bool    `json:"is_proposed,omitempty"`
}

type WaterSolutionHouse struct {
	HouseID          int              `json:"house_id"`
	AffectedHouse    PathCoordinate   `json:"affected_house"`
	NearestSource    *WaterSource     `json:"nearest_source,omitempty"`
	DistanceMeters   float64          `json:"distance_meters"`
	SolutionType     string           `json:"solution_type"`
	ConnectionPath   []PathCoordinate `json:"connection_path"`
	MainPipelinePath []PathCoordinate `json:"main_pipeline_path,omitempty"`
	BranchPath       []PathCoordinate `json:"branch_path,omitempty"`
	HousePath        []PathCoordinate `json:"house_path,omitempty"`
	ClusterID        int              `json:"cluster_id,omitempty"`
	RequiresHandpump bool             `json:"requires_handpump"`
}

type WaterAnalysis struct {
	AffectedHouses     int     `json:"affected_houses"`
	AffectedPopulation int     `json:"affected_population"`
	CoveragePercent    float64 `json:"coverage_percent"`
	GapPercent         float64 `json:"gap_percent"`
	PipelineLength     float64 `json:"pipeline_length"`
	HandpumpRequired   int     `json:"handpump_required"`
	ClustersDetected   int     `json:"clusters_detected"`
	SolutionType       string  `json:"solution_type"`
}

type ToiletSolutionDetail struct {
	ClusterID       int                `json:"cluster_id"`
	SolutionType    string             `json:"solution_type"`
	Houses          []int              `json:"houses"`
	Location        PathCoordinate     `json:"location"`
	PeopleImpacted  int                `json:"people_impacted"`
	ConnectionPaths [][]PathCoordinate `json:"connection_paths,omitempty"`
}

type ToiletAnalysis struct {
	AffectedHouses     int     `json:"affected_houses"`
	AffectedPopulation int     `json:"affected_population"`
	CoveragePercent    float64 `json:"coverage_percent"`
	GapPercent         float64 `json:"gap_percent"`
	IndividualToilets  int     `json:"individual_toilets"`
	SharedToilets      int     `json:"shared_toilets"`
	CommunityToilets   int     `json:"community_toilets"`
	Clusters           int     `json:"clusters"`
}

type ToiletRecommendedSolution struct {
	IndividualToilets int                `json:"individual_toilets_required"`
	SharedToilets     int                `json:"shared_toilets_required"`
	CommunityToilets  int                `json:"community_toilets_required"`
	EstimatedCost     float64            `json:"estimated_cost"`
	CostBreakdown     map[string]float64 `json:"cost_breakdown"`
}

type ToiletInfraPlan struct {
	SolutionType        string                    `json:"solution_type"`
	RecommendedSolution ToiletRecommendedSolution `json:"recommended_solution"`
}

type HospitalProposedFacility struct {
	ClusterID       int                `json:"cluster_id"`
	Type            string             `json:"type"`
	Lat             float64            `json:"lat"`
	Lng             float64            `json:"lng"`
	CoveredHouses   []int              `json:"covered_houses"`
	PeopleImpacted  int                `json:"people_impacted"`
	ConnectionPaths [][]PathCoordinate `json:"connection_paths,omitempty"`
}

type HospitalInfraPlan struct {
	SolutionType          string                      `json:"solution_type"`
	IndividualMobileUnits int                         `json:"individual_mobile_units"`
	SubCenters            int                         `json:"sub_centers"`
	PrimaryCenters        int                         `json:"primary_centers"`
	ProposedFacilities    []HospitalProposedFacility  `json:"proposed_facilities"`
	RecommendedSolution   HospitalRecommendedSolution `json:"recommended_solution"`
}

type HospitalRecommendedSolution struct {
	SubCenters     int                `json:"sub_centers_required"`
	PrimaryCenters int                `json:"primary_health_centers_required"`
	EstimatedCost  float64            `json:"estimated_cost"`
	CostBreakdown  map[string]float64 `json:"cost_breakdown"`
}

type HospitalAnalysis struct {
	AffectedHouses     int     `json:"affected_houses"`
	AffectedPopulation int     `json:"affected_population"`
	CoveragePercent    float64 `json:"coverage_percent"`
	GapPercent         float64 `json:"gap_percent"`
	MobileUnits        int     `json:"mobile_units"`
	SubCenters         int     `json:"sub_centers"`
	PrimaryCenters     int     `json:"primary_centers"`
	Clusters           int     `json:"clusters"`
	SolutionType       string  `json:"solution_type"`
}

type WastewaterSolutionDetail struct {
	ClusterID       int                `json:"cluster_id"`
	Type            string             `json:"type"`
	Lat             float64            `json:"lat"`
	Lng             float64            `json:"lng"`
	CoveredHouses   []int              `json:"covered_houses"`
	PeopleImpacted  int                `json:"people_impacted"`
	ConnectionPaths [][]PathCoordinate `json:"connection_paths,omitempty"`
}

type WastewaterInfraPlan struct {
	SolutionType        string                        `json:"solution_type"`
	AffectedHousesCount int                           `json:"affected_houses_count"`
	AffectedPopulation  int                           `json:"affected_population"`
	CoverageGapPercent  float64                       `json:"coverage_gap_percent"`
	CoverageBefore      float64                       `json:"coverage_before"`
	CoverageAfter       float64                       `json:"coverage_after"`
	RecommendedSolution WastewaterRecommendedSolution `json:"recommended_solution"`
	Clusters            []WastewaterSolutionDetail    `json:"clusters"`
}

type WastewaterRecommendedSolution struct {
	IndividualSoakPits  int                `json:"individual_soak_pits_required"`
	SharedSoakPits      int                `json:"shared_soak_pits_required"`
	DrainagePipelines   int                `json:"drainage_pipelines_required"`
	MiniTreatmentPlants int                `json:"mini_treatment_plants_required"`
	EstimatedCost       float64            `json:"estimated_cost"`
	CostBreakdown       map[string]float64 `json:"cost_breakdown"`
}

type WastewaterAnalysis struct {
	AffectedHouses      int     `json:"affected_houses"`
	AffectedPopulation  int     `json:"affected_population"`
	CoveragePercent     float64 `json:"coverage_percent"`
	GapPercent          float64 `json:"gap_percent"`
	IndividualSoakPits  int     `json:"individual_soak_pits"`
	SharedSoakPits      int     `json:"shared_soak_pits"`
	DrainagePipelines   int     `json:"drainage_pipelines"`
	MiniTreatmentPlants int     `json:"mini_treatment_plants"`
	Clusters            int     `json:"clusters"`
	SolutionType        string  `json:"solution_type"`
}

type AnganwadiClusterLocation struct {
	ClusterID        int                `json:"cluster_id"`
	Lat              float64            `json:"lat"`
	Lng              float64            `json:"lng"`
	Children         int                `json:"children"`
	CoveredHouses    []int              `json:"covered_houses"`
	ProposedFacility bool               `json:"proposed_facility"`
	ConnectionPaths  [][]PathCoordinate `json:"connection_paths,omitempty"`
}

type AnganwadiRecommendedSolution struct {
	TotalNewAnganwadi int                        `json:"total_new_anganwadi"`
	ChildrenCovered   int                        `json:"children_covered"`
	ClusterLocations  []AnganwadiClusterLocation `json:"cluster_locations"`
	EstimatedCost     float64                    `json:"estimated_cost"`
	CostBreakdown     map[string]float64         `json:"cost_breakdown,omitempty"`
}

type AnganwadiInfraPlan struct {
	SolutionType        string                       `json:"solution_type"`
	AffectedHouses      int                          `json:"affected_houses"`
	AffectedChildren    int                          `json:"affected_children"`
	CoverageBefore      float64                      `json:"coverage_before"`
	CoverageAfter       float64                      `json:"coverage_after"`
	CoverageGapPercent  float64                      `json:"coverage_gap_percent"`
	RecommendedSolution AnganwadiRecommendedSolution `json:"recommended_solution"`
	ExpectedImpact      []string                     `json:"expected_impact"`
	GeographicInsight   string                       `json:"geographic_insight"`
}

type SchoolRecommendedSolution struct {
	NewSchoolsRequired int                `json:"new_schools_required"`
	EstimatedCost      float64            `json:"estimated_cost"`
	CostBreakdown      map[string]float64 `json:"cost_breakdown"`
}

type SchoolInfraPlan struct {
	SolutionType        string                    `json:"solution_type"`
	RecommendedSolution SchoolRecommendedSolution `json:"recommended_solution"`
}

type AnganwadiAnalysis struct {
	AffectedHouses   int     `json:"affected_houses"`
	AffectedChildren int     `json:"affected_children"`
	CoveragePercent  float64 `json:"coverage_percent"`
	GapPercent       float64 `json:"gap_percent"`
	NewAnganwadis    int     `json:"new_anganwadis"`
	ChildrenCovered  int     `json:"children_covered"`
	Clusters         int     `json:"clusters"`
	SolutionType     string  `json:"solution_type"`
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
	Issue                     string                     `json:"issue"`
	AffectedHouses            []IssueLocation            `json:"affected_houses"`
	Connections               []Connection               `json:"connections"`
	RecommendedSolution       map[string]any             `json:"recommended_solution,omitempty"`
	EstimatedCost             float64                    `json:"estimated_cost"`
	CostBreakdown             map[string]float64         `json:"cost_breakdown,omitempty"`
	ElectricityDetails        []ElectricitySolutionHouse `json:"electricity_details,omitempty"`
	ElectrifiedHouses         []ElectrifiedHouse         `json:"electrified_houses,omitempty"`
	WaterDetails              []WaterSolutionHouse       `json:"water_details,omitempty"`
	WaterSources              []WaterSource              `json:"water_sources,omitempty"`
	WaterAvailableHouses      []ElectrifiedHouse         `json:"water_available_houses,omitempty"`
	WaterAnalysis             *WaterAnalysis             `json:"water_analysis,omitempty"`
	ToiletPlan                *ToiletInfraPlan           `json:"toilet_plan,omitempty"`
	ToiletDetails             []ToiletSolutionDetail     `json:"toilet_details,omitempty"`
	ToiletAvailableHouses     []ElectrifiedHouse         `json:"toilet_available_houses,omitempty"`
	ToiletAnalysis            *ToiletAnalysis            `json:"toilet_analysis,omitempty"`
	HospitalPlan              *HospitalInfraPlan         `json:"hospital_plan,omitempty"`
	HospitalDetails           []HospitalProposedFacility `json:"hospital_details,omitempty"`
	HospitalAnalysis          *HospitalAnalysis          `json:"hospital_analysis,omitempty"`
	AnganwadiPlan             *AnganwadiInfraPlan        `json:"anganwadi_plan,omitempty"`
	AnganwadiDetails          []AnganwadiClusterLocation `json:"anganwadi_details,omitempty"`
	AnganwadiAvailableHouses  []ElectrifiedHouse         `json:"anganwadi_available_houses,omitempty"`
	AnganwadiAnalysis         *AnganwadiAnalysis         `json:"anganwadi_analysis,omitempty"`
	SchoolPlan                *SchoolInfraPlan           `json:"school_plan,omitempty"`
	WastewaterPlan            *WastewaterInfraPlan       `json:"wastewater_plan,omitempty"`
	WastewaterDetails         []WastewaterSolutionDetail `json:"wastewater_details,omitempty"`
	WastewaterAvailableHouses []ElectrifiedHouse         `json:"wastewater_available_houses,omitempty"`
	WastewaterAnalysis        *WastewaterAnalysis        `json:"wastewater_analysis,omitempty"`
	SuggestedFacility         *SuggestedFacility         `json:"suggested_facility"`
	Problem                   string                     `json:"problem"`
	SolutionText              string                     `json:"solution"`
	Impact                    string                     `json:"impact"`
	Distance                  string                     `json:"distance"`
	NearestFacilityName       string                     `json:"nearest_facility_name"`
	Color                     string                     `json:"color"`
}
