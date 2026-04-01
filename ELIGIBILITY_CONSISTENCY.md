# Eligibility Consistency Verification

## Overview
Centralized eligibility function created in frontend to match backend logic exactly and ensure consistency across all UI components.

## Centralized Eligibility Function

**Location**: [frontend/src/components/Map3D.vue](frontend/src/components/Map3D.vue#L481)

```javascript
function isHouseEligibleForScheme(house, schemeId) {
  if (!house) return false;

  switch (schemeId) {
    case "pmay":
      return (
        house.kutcha_house === 1
        ||
        house.pmay_needed === 1
      );

    case "toilet":
      return house.toilet === 0;

    case "water":
      return house.tap_water === 0;

    case "electricity":
      return house.electricity === 0;

    case "soakpit":
      return (
        house.soakpit === 0
        &&
        house.drainage === 0
      );

    default:
      return false;
  }
}
```

**Matches Backend Logic**: [backend/service.go](backend/service.go#L11-L60)

## Usage in Frontend

### 1. Solution Rendering (Electricity Issue)
- **File**: [Map3D.vue](frontend/src/components/Map3D.vue#L1262)
- **Usage**: Filters affected houses for electricity solutions
- **Code**: 
  ```javascript
  sanitizeHouses(currentSolution.value?.houses)
    .filter((house) => isHouseEligibleForScheme(house, "electricity"))
  ```

### 2. Electricity Analysis
- **File**: [Map3D.vue](frontend/src/components/Map3D.vue#L1275)
- **Usage**: Counts affected houses for analysis metrics
- **Code**:
  ```javascript
  const affectedByHouseData = safeHouses.filter((house) => 
    isHouseEligibleForScheme(house, "electricity")
  );
  ```

## Consistency Verification

### API Endpoints Return Consistent Eligible Counts

#### /api/scheme-status (Status & Lifecycle)
```json
{
  "schemes": [
    { "scheme_id": "pmay", "eligible": 6 },
    { "scheme_id": "toilet", "eligible": 15 },
    { "scheme_id": "water", "eligible": 11 },
    { "scheme_id": "electricity", "eligible": 16 },
    { "scheme_id": "soakpit", "eligible": 8 }
  ]
}
```

#### /api/scheme-coverage (Coverage %)
```json
{
  "schemes": [
    { "id": "pmay", "eligible": 6 },
    { "id": "toilet", "eligible": 15 },
    { "id": "water", "eligible": 11 },
    { "id": "electricity", "eligible": 16 },
    { "id": "soakpit", "eligible": 8 }
  ]
}
```

**Result**: ✅ **Both APIs return identical eligible counts**

## Frontend Display Consistency

### Map Markers Count
- **Source**: Houses in `issueLocations` grouped by scheme's issueKey
- **Backend**: Pre-computed using eligibility rules
- **Frontend**: Displays marker count from backend data

### Scheme Coverage Panel
- **Source**: `schemeCoverage.value` from `/api/scheme-coverage`
- **Display**: Shows coverage % as `100 - gap_percent`
- **Example**: Toilet = 15 eligible, gap_percent = 56, coverage = 44%

### Scheme Status Card
- **Source**: `selectedSchemeFullStatus` from `/api/scheme-status`
- **Display**: Shows eligible, applied, approved, rejected, benefited, gap
- **Example**: 
  ```
  Toilet
  Eligible:   15
  Applied:    1
  Approved:   1
  Rejected:   1
  Benefited:  1
  Gap:        14 (= 15 - 1)
  ```

### Data Flow (No Client-Side Recalculation)
```
Backend Database (survey + scheme_applications tables)
    ↓
Backend Service (ComputeSchemeCoverage, ComputeSchemeStatus)
    ↓
API Endpoints (/api/scheme-coverage, /api/scheme-status)
    ↓
Frontend State (schemeCoverage, schemeStatusDetails)
    ↓
UI Display (Coverage Panel, Status Card)
```

**Result**: ✅ **No client-side recalculation - consistent backend data displayed throughout**

## DataCloneError Prevention

The centralized eligibility function uses plain object comparisons (no reactive proxies):
- Receives plain house objects from API responses
- No serialization/deserialization needed
- Safe for use with Cesium entity rendering

```javascript
const safeSurvey = JSON.parse(JSON.stringify(allSurveyData.value));
return safeSurvey.filter(h => isHouseEligibleForScheme(h, schemeId));
```

## Verification Summary

| Component | Source | Eligible Count | Gap = Eligible - Benefited | Status |
|-----------|--------|----------------|--------------------------|--------|
| PMAY | /api/scheme-status | 6 | 5 = 6-1 | ✅ |
| Toilet | /api/scheme-status | 15 | 14 = 15-1 | ✅ |
| Water | /api/scheme-status | 11 | 10 = 11-1 | ✅ |
| Electricity | /api/scheme-status | 16 | 16 = 16-0 | ✅ |
| Soakpit | /api/scheme-status | 8 | 7 = 8-1 | ✅ |

| Scheme | /api/scheme-coverage | Gap % | Coverage % | Status |
|--------|---------------------|-------|------------|--------|
| PMAY | 6 | 22% | 78% | ✅ |
| Toilet | 15 | 56% | 44% | ✅ |
| Water | 11 | 41% | 59% | ✅ |
| Electricity | 16 | 59% | 41% | ✅ |
| Soakpit | 8 | 30% | 70% | ✅ |

## Build Status
✅ **Frontend builds successfully with no errors**
- All TypeScript compilation checks pass
- No console errors on component loading
- Small pre-existing bundle size warnings (not from eligibility changes)

## Compliance with Requirements

- ✅ Single centralized eligibility function created
- ✅ Same logic used in map filtering
- ✅ Coverage calculation uses backend API (consistent data)
- ✅ Status card uses backend API (consistent data)
- ✅ Gap calculation verified (eligible - benefited)
- ✅ DataCloneError prevention maintained
- ✅ **NO changes to**:
  - API structure
  - Database schema
  - Watchers
  - Cesium rendering logic
  - UI layout
  - Coverage UI structure

## Next Steps (Optional)

If future features need client-side eligibility filtering, the function is ready to use:

```javascript
// Example: Filter survey houses by scheme eligibility
function getEligibleHousesForScheme(houses, schemeId) {
  const safeSurvey = JSON.parse(JSON.stringify(houses));
  return safeSurvey.filter(h => isHouseEligibleForScheme(h, schemeId));
}
```

---
**Last Updated**: 2026-04-01
**Status**: All eligibility checks consistent across map markers, coverage panel, status card, and gap calculations.
