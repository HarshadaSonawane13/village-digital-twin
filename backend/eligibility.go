package main

import "strings"

type SchemeRule struct {
	ID       string
	Name     string
	Category string
	Rule     func(House) bool
}

type BeneficiaryHouse struct {
	HouseID int             `json:"house_id"`
	Lat     float64         `json:"lat"`
	Lng     float64         `json:"lng"`
	Schemes map[string]bool `json:"schemes"`
}

type BeneficiaryResponse struct {
	Summary map[string]int     `json:"summary"`
	Houses  []BeneficiaryHouse `json:"houses"`
}

func schemeRules() []SchemeRule {
	return []SchemeRule{
		{
			ID:       "pmay",
			Name:     "PMAY Housing",
			Category: "infrastructure",
			Rule: func(h House) bool {
				return h.KutchaHouse == 1 || h.PmayNeeded == 1
			},
		},
		{
			ID:       "toilet",
			Name:     "Toilet Subsidy",
			Category: "infrastructure",
			Rule: func(h House) bool {
				return h.Toilet == 0
			},
		},
		{
			ID:       "electricity",
			Name:     "Electricity Connection",
			Category: "infrastructure",
			Rule: func(h House) bool {
				return h.Electricity == 0
			},
		},
		{
			ID:       "water",
			Name:     "Water Connection",
			Category: "infrastructure",
			Rule: func(h House) bool {
				return h.TapWater == 0
			},
		},
		{
			ID:       "soakpit",
			Name:     "Greywater Soakpit",
			Category: "infrastructure",
			Rule: func(h House) bool {
				return h.Soakpit == 0 && h.Drainage == 0
			},
		},
	}
}

func filterRulesByCategory(rules []SchemeRule, category string) []SchemeRule {
	if strings.TrimSpace(category) == "" {
		return rules
	}

	target := strings.ToLower(strings.TrimSpace(category))
	filtered := make([]SchemeRule, 0, len(rules))
	for _, rule := range rules {
		if strings.ToLower(strings.TrimSpace(rule.Category)) == target {
			filtered = append(filtered, rule)
		}
	}

	return filtered
}

func checkEligibility(house House, rules []SchemeRule) map[string]bool {
	eligibility := make(map[string]bool, len(rules))

	for _, rule := range rules {
		eligible := false
		if rule.Rule != nil {
			eligible = rule.Rule(house)
		}
		eligibility[rule.ID] = eligible
	}

	return eligibility
}

func BuildBeneficiaryResponse(houses []House, category string) BeneficiaryResponse {
	rules := filterRulesByCategory(schemeRules(), category)

	results := make([]BeneficiaryHouse, 0, len(houses))
	summary := make(map[string]int, len(rules))

	for _, rule := range rules {
		summary[rule.ID] = 0
	}

	for _, h := range houses {
		eligibility := checkEligibility(h, rules)

		for _, rule := range rules {
			if eligibility[rule.ID] {
				summary[rule.ID]++
			}
		}

		results = append(results, BeneficiaryHouse{
			HouseID: h.HouseID,
			Lat:     h.Lat,
			Lng:     h.Lng,
			Schemes: eligibility,
		})
	}

	return BeneficiaryResponse{
		Summary: summary,
		Houses:  results,
	}
}
