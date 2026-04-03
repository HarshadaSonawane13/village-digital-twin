<template>
  <div class="layout-root" :class="themeClass">
    <header class="page-header">
      <h1>Village Digital Twin</h1>
      <div class="top-bar card-panel">
        <div class="filters-left">
          <div class="filter-item">
            <label for="districtSelect">District</label>
            <select id="districtSelect" v-model="selectedDistrictKey" @change="onDistrictChange">
              <option value="">Select District</option>
              <option v-for="district in districtOptions" :key="district.key" :value="district.key">
                {{ district.label }}
              </option>
            </select>
          </div>

          <div class="filter-item">
            <label for="talukaSelect">Taluka</label>
            <select id="talukaSelect" v-model="selectedTalukaKey" @change="onTalukaChange" :disabled="!selectedDistrictKey">
              <option value="">Select Taluka</option>
              <option v-for="taluka in talukaOptions" :key="taluka.key" :value="taluka.key">
                {{ taluka.label }}
              </option>
            </select>
          </div>

          <div class="filter-item">
            <label for="gpSelect">Grampanchayat</label>
            <select id="gpSelect" v-model="selectedGpKey" @change="onGpChange" :disabled="!selectedTalukaKey">
              <option value="">Select Grampanchayat</option>
              <option v-for="gp in gpOptions" :key="gp.key" :value="gp.key">
                {{ gp.label }}
              </option>
            </select>
          </div>

          <div class="filter-item">
            <label for="villageSelect">Village</label>
            <select id="villageSelect" v-model="selectedVillageKey" :disabled="!selectedGpKey">
              <option value="">Select Village</option>
              <option v-for="village in villageOptions" :key="village.key" :value="village.key">
                {{ village.label }}
              </option>
            </select>
          </div>

          <div class="filter-actions">
            <button class="btn apply" :disabled="!canApply" @click="applyFilters">Apply</button>
            <button class="btn reset" @click="resetView">Reset</button>
          </div>
        </div>

        <div class="secondary-actions">
          <button class="btn download-report" @click="downloadVillageReport" :disabled="!isVillageApplied">
            Download Report
          </button>
          <button class="theme-switch" @click="toggleTheme" :class="{ active: themeMode === 'dark' }" aria-label="Toggle theme">
            <span class="theme-track">
              <span class="theme-knob"></span>
            </span>
          </button>
        </div>
      </div>
    </header>

    <section class="dashboard-grid">
    <aside class="left-panel card-panel">
      <div class="back-container" v-if="isVillageApplied">
        <button class="back-arrow" @click="handleBackNavigation">
          ← Back
        </button>
      </div>
      <h2>Village Issues Alerts</h2>
      <p class="panel-subtitle">Click an issue to highlight affected areas.</p>

      <div class="priority-legend">
        <span class="priority-legend-label">Priority:</span>
        <span class="priority-badge issue-priority-badge priority-high">HIGH</span>
        <span class="priority-badge issue-priority-badge priority-medium">MED</span>
        <span class="priority-badge issue-priority-badge priority-low">LOW</span>
      </div>

      <button
        class="issue-chip clear neutral"
        :class="{ active: !selectedIssue }"
        :disabled="!isVillageApplied"
        @click="selectIssue(null)"
      >
        All Issues
      </button>

      <button
        v-for="issue in issueItems"
        :key="issue.label"
        class="issue-chip"
        :class="{ active: selectedIssue === issue.label }"
        :disabled="!isVillageApplied"
        @click="selectIssue(issue.label)"
      >
        <div class="issue-row">
          <span class="issue-name">{{ issue.label }}</span>
        </div>
        <div class="issue-meta-row">
          <span class="issue-count">{{ issue.meta }}</span>
          <span class="priority-badge issue-priority-badge" :class="getPriorityClass(issue.priority_level)">
            {{ getPriorityShort(issue.priority_level) }}
          </span>
        </div>
      </button>

      <p v-if="!isVillageApplied" class="empty">Select filters and click Apply to load village issues.</p>
      <p v-else-if="issueItems.length === 0" class="empty">No issues reported for this village selection.</p>
    </aside>

    <main class="map-wrap card-panel">
      <div class="map-header">
        <h3>{{ mapHeaderTitle }}</h3>
        <div class="map-view-toggle map-toggle-fixed">
          <button
            type="button"
            class="map-view-btn"
            @click="switchMap('2d')"
            :disabled="mapMode === '2d'"
            :class="{ active: mapMode === '2d' }"
          >
            2D View
          </button>
          <button
            type="button"
            class="map-view-btn"
            @click="switchMap('3d')"
            :disabled="mapMode === '3d'"
            :class="{ active: mapMode === '3d' }"
          >
            3D View
          </button>
        </div>
      </div>
      <div id="cesiumContainer"></div>
      <div id="osmContainer"></div>
      <div
        v-if="villageTooltip.visible"
        class="village-tooltip"
        :style="{ left: `${villageTooltip.left}px`, top: `${villageTooltip.top}px` }"
      >
        <p class="village-tooltip-title">{{ villageTooltip.name }}</p>
        <p class="village-tooltip-text">Population: {{ villageTooltip.population }}</p>
      </div>

      <div v-if="selectedIssue === 'Low Toilet Coverage'" class="toilet-legend">
        <div class="legend-title">Toilet Types</div>
        <div class="legend-item">
          <img :src="toiletIcons.individual" alt="Individual Toilet" />
          <span>Individual Toilet</span>
        </div>
        <div class="legend-item">
          <img :src="toiletIcons.shared" alt="Shared Toilet" />
          <span>Shared Toilet</span>
        </div>
        <div class="legend-item">
          <img :src="toiletIcons.community" alt="Community Toilet" />
          <span>Community Toilet</span>
        </div>
      </div>

      <div v-if="selectedIssue === 'Poor Wastewater Management'" class="toilet-legend">
        <div class="legend-title">Wastewater Types</div>
        <div class="legend-item">
          <span class="legend-emoji">{{ getWastewaterFacilitySymbol('individual_soak_pit') }}</span>
          <span>Individual Soak Pit</span>
        </div>
        <div class="legend-item">
          <span class="legend-emoji">{{ getWastewaterFacilitySymbol('shared_soak_pit') }}</span>
          <span>Shared Soak Pit</span>
        </div>
        <div class="legend-item">
          <span class="legend-emoji">{{ getWastewaterFacilitySymbol('drainage_pipeline') }}</span>
          <span>Drainage Pipeline</span>
        </div>
        <div class="legend-item">
          <span class="legend-emoji">{{ getWastewaterFacilitySymbol('mini_treatment_plant') }}</span>
          <span>Mini Treatment Plant</span>
        </div>
      </div>
    </main>

    <aside class="right-panel card-panel">
      <!-- VILLAGE SUMMARY (default when no issue selected) -->
      <template v-if="isVillageApplied && !selectedIssue">
        <h2>Village Summary</h2>
        <p class="panel-subtitle summary-village-name">{{ villageSummary.name }}</p>
        
        <div class="summary-card">
          <p class="summary-stat"><b>Total Houses:</b> {{ villageSummary.totalHouses }}</p>
          <p class="summary-stat"><b>Population:</b> {{ villageSummary.population }}</p>
          <div class="summary-item">
            <label>Development Score</label>
            <span>
              {{ developmentScore }}
              <span class="score-badge">{{ developmentLevel }}</span>
            </span>
          </div>
        </div>
        
        <div class="summary-card facilities-card">
          <p class="facilities-title"><b>Facilities Available:</b></p>
          <div class="facility-item">
            <span class="facility-icon school"></span>
            <span>School: {{ villageSummary.facilities.school }}</span>
          </div>
          <div class="facility-item">
            <span class="facility-icon anganwadi"></span>
            <span>Anganwadi: {{ villageSummary.facilities.anganwadi }}</span>
          </div>
          <div class="facility-item">
            <span class="facility-icon hospital"></span>
            <span>Hospital: {{ villageSummary.facilities.hospital }}</span>
          </div>
          <div class="facility-item">
            <span class="facility-icon water"></span>
            <span>Water Tank: {{ villageSummary.facilities.water_tank }}</span>
          </div>
          <div class="facility-item">
            <span class="facility-icon tower"></span>
            <span>Mobile Tower: {{ villageSummary.facilities.mobile_tower }}</span>
          </div>
        </div>

        <div class="summary-card scheme-card">
          <p class="facilities-title"><b>Scheme Beneficiaries</b></p>
          <label class="scheme-filter-label" for="schemeFilter">Scheme Filter</label>
          <select id="schemeFilter" class="scheme-filter-select" v-model="selectedScheme" :disabled="!isVillageApplied">
            <option :value="null">Select Scheme</option>
            <option v-for="option in schemeOptions" :key="option.id" :value="option.id">
              {{ option.label }}
            </option>
          </select>
        </div>

        <div v-if="selectedSchemeFullStatus" class="summary-card selected-scheme-card">
          <p class="facilities-title"><b>{{ selectedSchemeMeta?.label || selectedSchemeDetails?.name || selectedSchemeFullStatus.scheme_id }}</b></p>

          <div class="scheme-detail-row">
            <span>Eligible</span>
            <span>{{ selectedSchemeFullStatus.eligible }}</span>
          </div>

          <div class="scheme-detail-row">
            <span>Applied</span>
            <span>{{ selectedSchemeFullStatus.applied }}</span>
          </div>

          <div class="scheme-detail-row">
            <span>Approved</span>
            <span>{{ selectedSchemeFullStatus.approved }}</span>
          </div>

          <div class="scheme-detail-row">
            <span>Rejected</span>
            <span>{{ selectedSchemeFullStatus.rejected }}</span>
          </div>

          <div class="scheme-detail-row">
            <span>Benefited</span>
            <span>{{ selectedSchemeFullStatus.benefited }}</span>
          </div>

          <div class="scheme-detail-row gap-text">
            <span>Gap</span>
            <span>{{ selectedSchemeFullStatus.gap }}</span>
          </div>
        </div>

        <div class="summary-card scheme-coverage-card" v-if="schemeCoverage.length">
          <p class="facilities-title"><b>Scheme Coverage Status</b></p>
          <div v-for="s in schemeCoverage" :key="s.id" class="coverage-item">
            <div class="coverage-row">
              <span>{{ s.name }}</span>
              <span>{{ getSchemeCoveragePercent(s) }}%</span>
            </div>
            <div class="progress-track">
              <div class="progress-fill" :style="{ width: `${getSchemeCoveragePercent(s)}%` }"></div>
            </div>
          </div>
        </div>
      </template>
      
      <template v-else-if="isVillageApplied && selectedIssue">
        <h2>{{ issueAnalysis.title }}</h2>

        <div class="analysis-card">
          <h3 class="analysis-card-title">Impact Summary</h3>
          <div class="impact-grid">
            <div>
              <p class="impact-label">Affected Houses</p>
              <p class="impact-value">{{ issueAnalysis.affectedHouses }}</p>
            </div>
            <div>
              <p class="impact-label">Affected Population</p>
              <p class="impact-value">{{ issueAnalysis.affectedPopulation }} people</p>
            </div>
          </div>
          <div class="impact-row">
            <div>
              <p class="impact-label">Coverage Gap</p>
              <p class="impact-value">{{ issueAnalysis.gapPercent }}%</p>
            </div>
            <span class="priority-badge" :class="issueAnalysis.priorityClass">Severity: {{ issueAnalysis.priority }}</span>
          </div>
        </div>

        <div class="analysis-card">
          <h3 class="analysis-card-title">Coverage Visualization</h3>
          <p class="analysis-subtitle">{{ issueAnalysis.coverageSubtitle }}</p>
          <div class="coverage-chart-wrap">
            <div class="coverage-chart" :style="coverageChartStyle"></div>
          </div>
          <div class="coverage-legend">
            <p><span class="legend-dot" :style="{ background: issueAnalysis.availableColor }"></span>Available: {{ issueAnalysis.coveragePercent }}%</p>
            <p><span class="legend-dot" :style="{ background: issueAnalysis.unavailableColor }"></span>Not Available: {{ issueAnalysis.gapPercent }}%</p>
          </div>
        </div>

        <div class="analysis-card">
          <h3 class="analysis-card-title">Geographic Insight</h3>
          <p>{{ issueAnalysis.insight }}</p>
        </div>

        <div class="analysis-card">
          <h3 class="analysis-card-title">Recommended Solution</h3>
          <p>{{ issueAnalysis.recommendationText }}</p>
          <p><b>Solution Type:</b> {{ issueAnalysis.solutionType }}</p>
          <p><b>{{ issueAnalysis.metricLabel }}:</b> {{ issueAnalysis.metricValue }}</p>
          <p><b>{{ issueAnalysis.secondaryLabel }}:</b> {{ issueAnalysis.secondaryValue }}</p>
          <p v-if="getEstimatedCost(currentSolution)">
            <b>Estimated Cost:</b>
            ₹ {{ formatCost(getEstimatedCost(currentSolution)) }}
          </p>
        </div>

        <div class="analysis-card">
          <h3 class="analysis-card-title">Expected Impact</h3>
          <p>{{ issueAnalysis.coverageSubtitle }} improves: <b>{{ issueAnalysis.coveragePercent }}%</b> → <b>{{ issueAnalysis.expectedCoveragePercent }}%</b></p>
          <p class="benefits-title">Benefits</p>
          <ul class="benefits-list">
            <li v-for="benefit in issueAnalysis.benefits" :key="benefit">{{ benefit }}</li>
          </ul>
        </div>
      </template>
    </aside>
    </section>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, ref, toRaw, watch } from "vue";
import * as Cesium from "cesium";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import jsPDF from "jspdf";
import autoTable from "jspdf-autotable";
import html2canvas from "html2canvas";

const selectedArea = ref(null);
const selectedIssue = ref(null);
const currentSolution = ref(null);
const selectedDistrictKey = ref("");
const selectedTalukaKey = ref("");
const selectedGpKey = ref("");
const selectedVillageKey = ref("");
const viewerRef = ref(null);
const allAreas = ref([]);
const issueLocations = ref({});
const issueCounts = ref({});
const issueSummaries = ref([]);
const facilitiesData = ref([]);
const schemeCoverage = ref([]);
const schemeStatusDetails = ref([]);
const allHouses = ref([]);
const allSurveyData = ref([]);
const isVillageApplied = ref(false);
const markerHoverHandlerRef = ref(null);
const mapMode = ref("3d");
const themeMode = ref("light");
const selectedScheme = ref(null);
const is3DReady = ref(false);
let schemeLayer = [];
const villageTooltip = ref({
  visible: false,
  left: 0,
  top: 0,
  name: "",
  population: ""
});
let villageMarker = null;
let cesiumViewer = null;
let osmMap = null;
let osmVillageMarker = null;
let osmIssueLayer = null;
let osmFacilityLayer = null;
let osmSolutionLayer = null;
let osmBoundaryLayer = null;
let osmSchemeLayer = null;
let cesiumSolutionLayer = null;
let cesiumBoundaryEntity = null;
let maharashtraGeoJSON = null;
let maharashtraLayer2D = null;
let maharashtraDataSource3D = null;
let isRecoveringRenderError = false;
let isSchemeCoverageLoading = false;
let isSchemeStatusLoading = false;
const MAHARASHTRA_GEOJSON_URL = "https://raw.githubusercontent.com/geohacker/india/master/state/india_state.geojson";

const schemeMap = {
  pmay: {
    label: "PMAY-G Housing Scheme",
    officialName: "PMAY-G Housing Scheme",
    color: "#e74c3c",
    issueKey: "Housing Infrastructure Need"
  },
  toilet: {
    label: "Swachh Bharat Toilet (IHHL)",
    officialName: "Swachh Bharat Mission (Gramin) - IHHL Toilet",
    color: "#f39c12",
    issueKey: "Low Toilet Coverage"
  },
  water: {
    label: "Jal Jeevan Mission (Tap Water)",
    officialName: "Jal Jeevan Mission - Tap Water Connection",
    color: "#3498db",
    issueKey: "Low Drinking Water Coverage"
  },
  electricity: {
    label: "Saubhagya Electricity Connection",
    officialName: "Saubhagya - Household Electricity Connection",
    color: "#f1c40f",
    issueKey: "No Electricity Access"
  },
  soakpit: {
    label: "Greywater / Soakpit",
    officialName: "Swachh Bharat Mission (Gramin) - Greywater / Soakpit",
    color: "#9b59b6",
    issueKey: "Poor Wastewater Management"
  },
  pmjay: {
    label: "Ayushman Bharat - PMJAY",
    officialName: "Ayushman Bharat - PMJAY",
    color: "#16a085",
    future: true
  },
  ujjwala: {
    label: "Pradhan Mantri Ujjwala Yojana",
    officialName: "Pradhan Mantri Ujjwala Yojana",
    color: "#d35400",
    future: true
  },
  fasal_bima: {
    label: "Pradhan Mantri Fasal Bima Yojana",
    officialName: "Pradhan Mantri Fasal Bima Yojana",
    color: "#2e7d32",
    future: true
  },
  namo_shetkari: {
    label: "Namo Shetkari MahaSamman Nidhi",
    officialName: "Namo Shetkari MahaSamman Nidhi",
    color: "#1565c0",
    future: true
  },
  birsa_krishi: {
    label: "Birsa Munda Krishi Kranti Yojana",
    officialName: "Birsa Munda Krishi Kranti Yojana",
    color: "#6d4c41",
    future: true
  }
};

const schemeOptions = [
  { id: "pmay", label: "PMAY-G Housing Scheme" },
  { id: "toilet", label: "Swachh Bharat Toilet (IHHL)" },
  { id: "water", label: "Jal Jeevan Mission (Tap Water)" },
  { id: "electricity", label: "Saubhagya Electricity Connection" },
  { id: "soakpit", label: "Greywater / Soakpit" }
];

const selectedSchemeMap = {
  "PMAY-G Housing": "pmay",
  "PMAY-G Housing Scheme": "pmay",
  "Swachh Bharat Toilet (IHHL)": "toilet",
  "Jal Jeevan Mission (Tap Water)": "water",
  "Saubhagya Electricity": "electricity",
  "Saubhagya Electricity Connection": "electricity",
  "Greywater / Soakpit": "soakpit",
  pmay: "pmay",
  toilet: "toilet",
  water: "water",
  electricity: "electricity",
  soakpit: "soakpit"
};

const selectedSchemeId = computed(() => {
  const raw = String(selectedScheme.value || "").trim();
  if (!raw) {
    return null;
  }
  const mapped = selectedSchemeMap[raw];
  if (mapped) {
    return mapped;
  }
  return raw.toLowerCase();
});

const selectedSchemeMeta = computed(() => {
  const schemeId = selectedSchemeId.value;
  if (!schemeId) {
    return null;
  }
  return schemeMap[schemeId] || null;
});

const selectedSchemeDetails = computed(() => {
  const schemeId = selectedSchemeId.value;
  if (!schemeId) {
    return null;
  }
  return schemeCoverage.value.find((item) => String(item?.id || "").trim().toLowerCase() === schemeId) || null;
});

const selectedSchemeFullStatus = computed(() => {
  const schemeId = selectedSchemeId.value;
  if (!schemeId) {
    return null;
  }

  return schemeStatusDetails.value.find((item) => String(item?.scheme_id || "").trim().toLowerCase() === schemeId) || null;
});

function getSchemeCoveragePercent(scheme) {
  const schemeId = String(scheme?.id || "").trim().toLowerCase();
  const eligible = Number(scheme?.eligible || 0);
  const status = schemeStatusDetails.value.find(
    (item) => String(item?.scheme_id || "").trim().toLowerCase() === schemeId
  );
  const benefited = Number(status?.benefited || 0);

  if (eligible <= 0) {
    return 0;
  }

  return Math.round((benefited / eligible) * 100);
}

// === CENTRALIZED ELIGIBILITY FUNCTION ===
// Single source of truth for scheme eligibility rules.
// Matches backend logic in service.go exactly.
function isHouseEligibleForScheme(house, schemeId) {
  if (!house) return false;

  const kutchaHouse = Number(house?.kutcha_house ?? house?.KutchaHouse);
  const pmayNeeded = Number(house?.pmay_needed ?? house?.PmayNeeded);
  const toilet = Number(house?.toilet ?? house?.Toilet);
  const tapWater = Number(house?.tap_water ?? house?.TapWater);
  const electricity = Number(house?.electricity ?? house?.Electricity);
  const soakpit = Number(house?.soakpit ?? house?.Soakpit);
  const drainage = Number(house?.drainage ?? house?.Drainage);

  switch (schemeId) {
    case "pmay":
      return (
        kutchaHouse === 1
        ||
        pmayNeeded === 1
      );

    case "toilet":
      return toilet === 0;

    case "water":
      return tapWater === 0;

    case "electricity":
      return electricity === 0;

    case "soakpit":
      return (
        soakpit === 0
        &&
        drainage === 0
      );

    default:
      return false;
  }
}

function isDataCloneError(errorLike) {
  const text = String(errorLike?.message || errorLike || "").toLowerCase();
  return text.includes("datacloneerror")
    || (text.includes("postmessage") && text.includes("worker") && text.includes("clone"));
}

function recoverCesiumRenderFromCloneError(errorLike) {
  if (!cesiumViewer || isRecoveringRenderError) {
    return;
  }
  if (!isDataCloneError(errorLike)) {
    return;
  }

  isRecoveringRenderError = true;
  try {
    // Keep village + issue context intact, but clear volatile solution geometry.
    clearSolutionLayers();
    clearLegacyHouseMarkers3D();
    if (cesiumViewer.scene) {
      cesiumViewer.scene.requestRender();
    }
    cesiumViewer.useDefaultRenderLoop = true;
  } finally {
    isRecoveringRenderError = false;
  }
}

const MAHARASHTRA_VIEW = {
  lng: 75.7139,
  lat: 19.7515,
  height: 850000
};

const MAHARASHTRA_CENTER = {
  lat: 19.7515,
  lng: 75.7139
};
const MAHARASHTRA_CAMERA_POSITION = {
  lng: 75.7139,
  lat: 19.7515,
  height: 2500000
};

const GIROLA_BOUNDARY_2D = [
  [21.546827472657544, 80.16312819420429],
  [21.545829561194196, 80.16287070213099],
  [21.545470311387447, 80.16411524715194],
  [21.544632058379744, 80.16587477631953],
  [21.544991310261658, 80.16956549603687],
  [21.544991310261658, 80.17394286128302],
  [21.545669894723222, 80.17488699888516],
  [21.545071143892425, 80.17480116819404],
  [21.545031227082525, 80.17608862856058],
  [21.54323495927381, 80.17686110478047],
  [21.541438669232882, 80.17746191961818],
  [21.540201212050125, 80.17686110478047],
  [21.538444803097118, 80.17548781372287],
  [21.537167401419655, 80.17595988252391],
  [21.534732323337927, 80.1741574380108],
  [21.533614568903563, 80.17025214156568],
  [21.533894008318818, 80.16741972875934],
  [21.532856087779894, 80.1672909827227],
  [21.52850472477813, 80.16716223668604],
  [21.52814543209791, 80.166690167885],
  [21.532057682317006, 80.16278487143987],
  [21.534213366992045, 80.16106825761786],
  [21.539043581264107, 80.15917998241363],
  [21.539083499720743, 80.160767850199],
  [21.54199751740572, 80.15905123637698],
  [21.543314793870746, 80.1603386967435],
  [21.54531064452119, 80.16119700365451],
  [21.546508141735927, 80.16226988729328],
  [21.546029144035863, 80.16257029471213]
];

const toiletIcons = {
  individual: "/images/toilet-individual.png",
  shared: "/images/toilet-shared.png",
  community: "/images/toilet-community.png"
};

function getBoundaryForVillage(village) {
  const villageKey = String(village?.key || "").toLowerCase();
  if (villageKey === "girola") {
    return GIROLA_BOUNDARY_2D;
  }
  return null;
}

function toBoundary3DFlat(boundaryLatLng) {
  const safeBoundary = JSON.parse(JSON.stringify(Array.isArray(boundaryLatLng) ? boundaryLatLng : []));
  const flat = [];
  safeBoundary.forEach((point) => {
    const isArrayPoint = Array.isArray(point);
    const lat = Number(isArrayPoint ? point?.[0] : point?.lat);
    const lng = Number(isArrayPoint ? point?.[1] : point?.lng);
    if (Number.isFinite(lat) && Number.isFinite(lng)) {
      flat.push(lng, lat);
    }
  });
  return flat;
}

function sanitizeLatLngObjects(points) {
  const safePoints = JSON.parse(JSON.stringify(Array.isArray(points) ? points : []));
  return safePoints
    .map((point) => {
      const lat = Number(point?.lat);
      const lng = Number(point?.lng);
      return { lat, lng };
    })
    .filter((point) => Number.isFinite(point.lat) && Number.isFinite(point.lng));
}

function normalizePoint(point) {
  const lat = Number(point?.lat);
  const lng = Number(point?.lng);
  if (!Number.isFinite(lat) || !Number.isFinite(lng)) {
    return null;
  }
  return { lat, lng };
}

function normalizePoints(points) {
  const safePoints = sanitizeLatLngObjects(points);
  const normalized = [];
  safePoints.forEach((point) => {
    const p = normalizePoint(point);
    if (p) {
      normalized.push(p);
    }
  });
  return normalized;
}

function isPointNearAny(point, refs, toleranceMeters = 5) {
  const p = normalizePoint(point);
  if (!p) {
    return false;
  }

  const safeRefs = normalizePoints(refs);
  if (!safeRefs.length) {
    return false;
  }

  const lat1 = Number(p.lat);
  const lng1 = Number(p.lng);
  const toRad = (deg) => deg * (Math.PI / 180);

  return safeRefs.some((ref) => {
    const lat2 = Number(ref.lat);
    const lng2 = Number(ref.lng);
    const dLat = toRad(lat2 - lat1);
    const dLng = toRad(lng2 - lng1);
    const rLat1 = toRad(lat1);
    const rLat2 = toRad(lat2);
    const earthRadiusMeters = 6371000;
    const haversine =
      Math.sin(dLat / 2) * Math.sin(dLat / 2) +
      Math.sin(dLng / 2) * Math.sin(dLng / 2) * Math.cos(rLat1) * Math.cos(rLat2);
    const c = 2 * Math.atan2(Math.sqrt(haversine), Math.sqrt(1 - haversine));
    return earthRadiusMeters * c < toleranceMeters;
  });
}

function flattenLatLngNodes(input, output = []) {
  if (Array.isArray(input)) {
    input.forEach((item) => flattenLatLngNodes(item, output));
    return output;
  }

  if (!input || typeof input !== "object") {
    return output;
  }

  const lat = Number(input?.lat ?? input?.latitude);
  const lng = Number(input?.lng ?? input?.longitude);
  if (Number.isFinite(lat) && Number.isFinite(lng)) {
    output.push({ lat, lng });
  }

  return output;
}

function toDegreesArray(path) {
  const safePath = JSON.parse(JSON.stringify(Array.isArray(path) ? path : []));
  const points = flattenLatLngNodes(safePath, []);
  const degrees = [];

  points.forEach((point) => {
    const lat = Number(point?.lat);
    const lng = Number(point?.lng);
    if (Number.isFinite(lat) && Number.isFinite(lng)) {
      degrees.push(lng, lat);
    }
  });

  return degrees;
}

function cleanCoordinates(coords) {
  return (Array.isArray(coords) ? coords : [])
    .filter((point) => {
      return Array.isArray(point) && point.length >= 2 && Number.isFinite(Number(point[0])) && Number.isFinite(Number(point[1]));
    })
    .map((point) => [Number(point[0]), Number(point[1])]);
}

function toCleanLngLatPairs(points) {
  return cleanCoordinates(
    sanitizeLatLngObjects(points).map((point) => [point.lng, point.lat])
  );
}

function safePolePosition(lng, lat, height = 0) {
  const safeLng = Number(lng);
  const safeLat = Number(lat);
  const safeHeight = Number(height);
  if (!Number.isFinite(safeLng) || !Number.isFinite(safeLat) || !Number.isFinite(safeHeight)) {
    return null;
  }
  return Cesium.Cartesian3.fromDegrees(safeLng, safeLat, safeHeight);
}

function sanitizeHouses(houses) {
  const safeHouses = JSON.parse(JSON.stringify(Array.isArray(houses) ? houses : []));
  return safeHouses
    .map((house, index) => {
      const lat = Number(house?.lat);
      const lng = Number(house?.lng);
      const electricityValue = Number(house?.electricity);
      return {
        house_id: house?.house_id ?? `house-${index}`,
        lat,
        lng,
        electricity: Number.isFinite(electricityValue) ? electricityValue : 0,
        members: Number(house?.members || house?.population || 0)
      };
    })
    .filter((house) => Number.isFinite(house.lat) && Number.isFinite(house.lng));
}

function sanitizeElectricityDetails(details) {
  const safeDetails = JSON.parse(JSON.stringify(Array.isArray(details) ? details : []));
  return safeDetails.map((item, index) => {
    const affectedLat = Number(item?.affected_house?.lat);
    const affectedLng = Number(item?.affected_house?.lng);

    return {
      ...item,
      house_id: item?.house_id ?? item?.affected_house?.house_id ?? `affected-${index}`,
      affected_house: {
        lat: Number.isFinite(affectedLat) ? affectedLat : NaN,
        lng: Number.isFinite(affectedLng) ? affectedLng : NaN
      },
      connection_path: sanitizeLatLngObjects(item?.connection_path),
      pole_coordinates: sanitizeLatLngObjects(item?.pole_coordinates)
    };
  });
}

function sanitizeWaterDetails(details) {
  const safeDetails = JSON.parse(JSON.stringify(Array.isArray(details) ? details : []));
  return safeDetails.map((item, index) => {
    const affectedLat = Number(item?.affected_house?.lat);
    const affectedLng = Number(item?.affected_house?.lng);
    const sourceLat = Number(item?.nearest_source?.lat);
    const sourceLng = Number(item?.nearest_source?.lng);
    const distanceMeters = Number(item?.distance_meters);

    return {
      house_id: item?.house_id ?? `water-${index}`,
      affected_house: {
        lat: Number.isFinite(affectedLat) ? affectedLat : NaN,
        lng: Number.isFinite(affectedLng) ? affectedLng : NaN
      },
      nearest_source: Number.isFinite(sourceLat) && Number.isFinite(sourceLng)
        ? {
            name: String(item?.nearest_source?.name || ""),
            type: String(item?.nearest_source?.type || "").toLowerCase(),
            lat: sourceLat,
            lng: sourceLng,
            is_proposed: Boolean(item?.nearest_source?.is_proposed)
          }
        : null,
      distance_meters: Number.isFinite(distanceMeters) ? distanceMeters : 0,
      solution_type: String(item?.solution_type || ""),
      requires_handpump: Boolean(item?.requires_handpump),
      cluster_id: Number(item?.cluster_id || 0),
      main_pipeline_path: sanitizeLatLngObjects(item?.main_pipeline_path),
      branch_path: sanitizeLatLngObjects(item?.branch_path),
      house_path: sanitizeLatLngObjects(item?.house_path),
      connection_path: sanitizeLatLngObjects(item?.connection_path)
    };
  });
}

function sanitizeWaterSources(sources) {
  const safeSources = JSON.parse(JSON.stringify(Array.isArray(sources) ? sources : []));
  return safeSources
    .map((source, index) => {
      const lat = Number(source?.lat);
      const lng = Number(source?.lng);
      return {
        source_id: `water-source-${index}`,
        name: String(source?.name || ""),
        type: String(source?.type || "").toLowerCase(),
        lat,
        lng,
        is_proposed: Boolean(source?.is_proposed)
      };
    })
    .filter((source) => Number.isFinite(source.lat) && Number.isFinite(source.lng));
}

function sanitizeWaterAnalysis(analysis) {
  const safeAnalysis = JSON.parse(JSON.stringify(analysis || {}));
  const toFinite = (value, fallback = 0) => {
    const numeric = Number(value);
    return Number.isFinite(numeric) ? numeric : fallback;
  };

  return {
    affected_houses: Math.max(0, Math.round(toFinite(safeAnalysis.affected_houses, 0))),
    affected_population: Math.max(0, Math.round(toFinite(safeAnalysis.affected_population, 0))),
    coverage_percent: Math.max(0, Math.min(100, toFinite(safeAnalysis.coverage_percent, 0))),
    gap_percent: Math.max(0, Math.min(100, toFinite(safeAnalysis.gap_percent, 0))),
    pipeline_length: Math.max(0, toFinite(safeAnalysis.pipeline_length, 0)),
    handpump_required: Math.max(0, Math.round(toFinite(safeAnalysis.handpump_required, 0))),
    clusters_detected: Math.max(0, Math.round(toFinite(safeAnalysis.clusters_detected, 0))),
    solution_type: String(safeAnalysis.solution_type || "mixed")
  };
}

function sanitizeToiletDetails(details) {
  const safeDetails = JSON.parse(JSON.stringify(Array.isArray(details) ? details : []));
  return safeDetails.map((item, index) => {
    const clusterID = Number(item?.cluster_id ?? index + 1);
    const houses = Array.isArray(item?.houses) ? item.houses.map((h) => Number(h)).filter((h) => Number.isFinite(h)) : [];
    const peopleImpacted = Number(item?.people_impacted);
    const location = normalizePoint(item?.location);
    const connectionPaths = Array.isArray(item?.connection_paths)
      ? item.connection_paths.map((path) => sanitizeLatLngObjects(path)).filter((path) => path.length >= 2)
      : [];

    return {
      cluster_id: Number.isFinite(clusterID) ? clusterID : index + 1,
      solution_type: String(item?.solution_type || "Individual Toilet"),
      houses,
      location: location || { lat: NaN, lng: NaN },
      people_impacted: Number.isFinite(peopleImpacted) ? peopleImpacted : 0,
      connection_paths: connectionPaths
    };
  });
}

function sanitizeToiletAnalysis(analysis) {
  const safe = JSON.parse(JSON.stringify(analysis || {}));
  const asNumber = (value, fallback = 0) => {
    const n = Number(value);
    return Number.isFinite(n) ? n : fallback;
  };

  return {
    affected_houses: Math.max(0, Math.round(asNumber(safe.affected_houses, 0))),
    affected_population: Math.max(0, Math.round(asNumber(safe.affected_population, 0))),
    coverage_percent: Math.max(0, Math.min(100, asNumber(safe.coverage_percent, 0))),
    gap_percent: Math.max(0, Math.min(100, asNumber(safe.gap_percent, 0))),
    individual_toilets: Math.max(0, Math.round(asNumber(safe.individual_toilets, 0))),
    shared_toilets: Math.max(0, Math.round(asNumber(safe.shared_toilets, 0))),
    community_toilets: Math.max(0, Math.round(asNumber(safe.community_toilets, 0))),
    clusters: Math.max(0, Math.round(asNumber(safe.clusters, 0)))
  };
}

function sanitizeHospitalDetails(details) {
  const safeDetails = JSON.parse(JSON.stringify(Array.isArray(details) ? details : []));
  return safeDetails.map((item, index) => {
    const clusterID = Number(item?.cluster_id ?? index + 1);
    const coveredHouses = Array.isArray(item?.covered_houses)
      ? item.covered_houses.map((h) => Number(h)).filter((h) => Number.isFinite(h))
      : [];
    const peopleImpacted = Number(item?.people_impacted);
    const lat = Number(item?.lat);
    const lng = Number(item?.lng);
    const connectionPaths = Array.isArray(item?.connection_paths)
      ? item.connection_paths.map((path) => sanitizeLatLngObjects(path)).filter((path) => path.length >= 2)
      : [];

    return {
      cluster_id: Number.isFinite(clusterID) ? clusterID : index + 1,
      type: String(item?.type || "mobile_unit"),
      lat,
      lng,
      covered_houses: coveredHouses,
      people_impacted: Number.isFinite(peopleImpacted) ? peopleImpacted : 0,
      connection_paths: connectionPaths
    };
  }).filter((item) => Number.isFinite(item.lat) && Number.isFinite(item.lng));
}

function sanitizeHospitalAnalysis(analysis) {
  const safe = JSON.parse(JSON.stringify(analysis || {}));
  const asNumber = (value, fallback = 0) => {
    const n = Number(value);
    return Number.isFinite(n) ? n : fallback;
  };

  return {
    affected_houses: Math.max(0, Math.round(asNumber(safe.affected_houses, 0))),
    affected_population: Math.max(0, Math.round(asNumber(safe.affected_population, 0))),
    coverage_percent: Math.max(0, Math.min(100, asNumber(safe.coverage_percent, 0))),
    gap_percent: Math.max(0, Math.min(100, asNumber(safe.gap_percent, 0))),
    mobile_units: Math.max(0, Math.round(asNumber(safe.mobile_units, 0))),
    sub_centers: Math.max(0, Math.round(asNumber(safe.sub_centers, 0))),
    primary_centers: Math.max(0, Math.round(asNumber(safe.primary_centers, 0))),
    clusters: Math.max(0, Math.round(asNumber(safe.clusters, 0))),
    solution_type: String(safe.solution_type || "health_infra_plan")
  };
}

function sanitizeWastewaterDetails(details) {
  const safeDetails = JSON.parse(JSON.stringify(Array.isArray(details) ? details : []));
  return safeDetails.map((item, index) => {
    const clusterID = Number(item?.cluster_id ?? index + 1);
    const coveredHouses = Array.isArray(item?.covered_houses)
      ? item.covered_houses.map((h) => Number(h)).filter((h) => Number.isFinite(h))
      : [];
    const peopleImpacted = Number(item?.people_impacted);
    const lat = Number(item?.lat);
    const lng = Number(item?.lng);
    const connectionPaths = Array.isArray(item?.connection_paths)
      ? item.connection_paths.map((path) => sanitizeLatLngObjects(path)).filter((path) => path.length >= 2)
      : [];

    return {
      cluster_id: Number.isFinite(clusterID) ? clusterID : index + 1,
      type: String(item?.type || "individual_soak_pit"),
      lat,
      lng,
      covered_houses: coveredHouses,
      people_impacted: Number.isFinite(peopleImpacted) ? peopleImpacted : 0,
      connection_paths: connectionPaths
    };
  }).filter((item) => Number.isFinite(item.lat) && Number.isFinite(item.lng));
}

function sanitizeWastewaterAnalysis(analysis) {
  const safe = JSON.parse(JSON.stringify(analysis || {}));
  const asNumber = (value, fallback = 0) => {
    const n = Number(value);
    return Number.isFinite(n) ? n : fallback;
  };

  return {
    affected_houses: Math.max(0, Math.round(asNumber(safe.affected_houses, 0))),
    affected_population: Math.max(0, Math.round(asNumber(safe.affected_population, 0))),
    coverage_percent: Math.max(0, Math.min(100, asNumber(safe.coverage_percent, 0))),
    gap_percent: Math.max(0, Math.min(100, asNumber(safe.gap_percent, 0))),
    individual_soak_pits: Math.max(0, Math.round(asNumber(safe.individual_soak_pits, 0))),
    shared_soak_pits: Math.max(0, Math.round(asNumber(safe.shared_soak_pits, 0))),
    drainage_pipelines: Math.max(0, Math.round(asNumber(safe.drainage_pipelines, 0))),
    mini_treatment_plants: Math.max(0, Math.round(asNumber(safe.mini_treatment_plants, 0))),
    clusters: Math.max(0, Math.round(asNumber(safe.clusters, 0))),
    solution_type: String(safe.solution_type || "wastewater_infra_plan")
  };
}

function sanitizeAnganwadiDetails(solutionData) {
  const planClusters = Array.isArray(solutionData?.anganwadi_plan?.recommended_solution?.cluster_locations)
    ? solutionData.anganwadi_plan.recommended_solution.cluster_locations
    : [];
  const rawDetails = Array.isArray(solutionData?.anganwadi_details) ? solutionData.anganwadi_details : planClusters;
  const safeDetails = JSON.parse(JSON.stringify(rawDetails));

  return safeDetails.map((item, index) => {
    const clusterID = Number(item?.cluster_id ?? index + 1);
    const childrenServed = Number(item?.children_served ?? item?.children ?? 0);
    const lat = Number(item?.lat);
    const lng = Number(item?.lng);
    const proposedFacility = Boolean(item?.proposed_facility ?? true);
    const connectionPaths = Array.isArray(item?.connection_path)
      ? item.connection_path.map((path) => sanitizeLatLngObjects(path)).filter((path) => path.length >= 2)
      : Array.isArray(item?.connection_paths)
        ? item.connection_paths.map((path) => sanitizeLatLngObjects(path)).filter((path) => path.length >= 2)
        : [];

    return {
      cluster_id: Number.isFinite(clusterID) ? clusterID : index + 1,
      lat,
      lng,
      children_served: Number.isFinite(childrenServed) ? childrenServed : 0,
      proposed_facility: proposedFacility,
      connection_paths: connectionPaths
    };
  }).filter((item) => Number.isFinite(item.lat) && Number.isFinite(item.lng));
}

function sanitizeSolutionPayload(solutionData) {
  const safeData = JSON.parse(JSON.stringify(toRaw(solutionData || {})));
  const details = sanitizeElectricityDetails(safeData.electricity_details);
  const waterDetails = sanitizeWaterDetails(safeData.water_details);
  const waterSources = sanitizeWaterSources(safeData.water_sources);
  const waterAnalysis = sanitizeWaterAnalysis(safeData.water_analysis);
  const toiletDetails = sanitizeToiletDetails(safeData.toilet_details);
  const toiletAnalysis = sanitizeToiletAnalysis(safeData.toilet_analysis);
  const hospitalDetails = sanitizeHospitalDetails(safeData.hospital_details || safeData.hospital_plan?.proposed_facilities);
  const hospitalAnalysis = sanitizeHospitalAnalysis(safeData.hospital_analysis);
  const wastewaterDetails = sanitizeWastewaterDetails(safeData.wastewater_details || safeData.wastewater_plan?.clusters);
  const wastewaterAnalysis = sanitizeWastewaterAnalysis(safeData.wastewater_analysis);
  const anganwadiDetails = sanitizeAnganwadiDetails(safeData);
  const electrifiedHouses = sanitizeLatLngObjects(safeData.electrified_houses).map((house, index) => ({
    house_id: `electrified-${index}`,
    lat: house.lat,
    lng: house.lng,
    electricity: 1
  }));

  const waterAvailableHouses = sanitizeLatLngObjects(safeData.water_available_houses).map((house, index) => ({
    house_id: `water-available-${index}`,
    lat: house.lat,
    lng: house.lng,
    water_access: 1
  }));

  const affectedHouses = details.map((item, index) => ({
    house_id: item.house_id ?? `affected-${index}`,
    lat: Number(item?.affected_house?.lat),
    lng: Number(item?.affected_house?.lng),
    electricity: 0
  }));

  const waterAffectedHouses = sanitizeLatLngObjects(safeData.affected_houses).map((house, index) => ({
    house_id: `water-affected-${index}`,
    lat: house.lat,
    lng: house.lng,
    water_access: 0
  }));

  const toiletAvailableHouses = sanitizeLatLngObjects(safeData.toilet_available_houses).map((house, index) => ({
    house_id: `toilet-available-${index}`,
    lat: house.lat,
    lng: house.lng,
    toilet_access: 1
  }));

  const wastewaterAvailableHouses = sanitizeLatLngObjects(safeData.wastewater_available_houses).map((house, index) => ({
    house_id: `wastewater-available-${index}`,
    lat: house.lat,
    lng: house.lng,
    wastewater_access: 1
  }));

  const anganwadiAvailableHouses = sanitizeLatLngObjects(safeData.anganwadi_available_houses).map((house, index) => ({
    house_id: `anganwadi-available-${index}`,
    lat: house.lat,
    lng: house.lng,
    anganwadi_access: 1
  }));

  return {
    ...safeData,
    houses: sanitizeHouses([...(Array.isArray(safeData.houses) ? safeData.houses : []), ...electrifiedHouses, ...affectedHouses]),
    electrified_houses: sanitizeHouses(electrifiedHouses),
    electricity_details: details,
    water_details: waterDetails,
    water_sources: waterSources,
    water_analysis: waterAnalysis,
    water_available_houses: waterAvailableHouses,
    water_affected_houses: waterAffectedHouses,
    toilet_details: toiletDetails,
    toilet_analysis: toiletAnalysis,
    toilet_available_houses: toiletAvailableHouses,
    hospital_details: hospitalDetails,
    hospital_analysis: hospitalAnalysis,
    wastewater_details: wastewaterDetails,
    wastewater_analysis: wastewaterAnalysis,
    wastewater_available_houses: wastewaterAvailableHouses,
    anganwadi_details: anganwadiDetails,
    anganwadi_locations: anganwadiDetails,
    anganwadi_available_houses: anganwadiAvailableHouses,
    cluster_locations: anganwadiDetails
  };
}

function toFlatDegrees(points) {
  return toDegreesArray(points);
}

const geography = [
  {
    key: "gondia",
    label: "Gondia",
    talukas: [
      {
        key: "gondia",
        label: "Gondia",
        grampanchayats: [
          {
            key: "girola_gp",
            label: "Girola",
            villages: [
              { key: "girola", label: "Girola (Gondia)", lat: 21.539, lng: 80.168 }
            ]
          }
        ]
      }
    ]
  },
  {
    key: "amravati",
    label: "Amravati",
    talukas: [
      {
        key: "chikhaldara",
        label: "Chikhaldara",
        grampanchayats: [
          {
            key: "salona_gp",
            label: "Salona",
            villages: [
              { key: "salona", label: "Salona (Amravati)", lat: 21.4295, lng: 77.4157 }
            ]
          }
        ]
      }
    ]
  },
  {
    key: "nanded",
    label: "Nanded",
    talukas: [
      {
        key: "nanded",
        label: "Nanded",
        grampanchayats: [
          {
            key: "palshi_gp",
            label: "Palshi",
            villages: [
              { key: "palshi", label: "Palshi (Nanded)", lat: 19.0492, lng: 77.1744 }
            ]
          }
        ]
      }
    ]
  }
];

const districtOptions = computed(() => geography.map(({ key, label }) => ({ key, label })));

const selectedDistrict = computed(() => {
  return geography.find((item) => item.key === selectedDistrictKey.value) || geography[0];
});

const talukaOptions = computed(() => {
  return (selectedDistrict.value?.talukas || []).map(({ key, label }) => ({ key, label }));
});

const selectedTaluka = computed(() => {
  const talukas = selectedDistrict.value?.talukas || [];
  return talukas.find((item) => item.key === selectedTalukaKey.value) || talukas[0];
});

const gpOptions = computed(() => {
  return (selectedTaluka.value?.grampanchayats || []).map(({ key, label }) => ({ key, label }));
});

const selectedGp = computed(() => {
  const gps = selectedTaluka.value?.grampanchayats || [];
  return gps.find((item) => item.key === selectedGpKey.value) || gps[0];
});

const villageOptions = computed(() => {
  return selectedGp.value?.villages || [];
});

const selectedVillage = computed(() => {
  const villages = villageOptions.value;
  return villages.find((village) => village.key === selectedVillageKey.value) || villages[0];
});

const canApply = computed(() => {
  return Boolean(selectedDistrictKey.value && selectedTalukaKey.value && selectedGpKey.value && selectedVillageKey.value);
});

const mapHeaderTitle = computed(() => {
  if (!isVillageApplied.value || !selectedVillage.value) {
    return "Maharashtra Overview";
  }
  return selectedVillage.value.label;
});

const themeClass = computed(() => `theme-${themeMode.value}`);

const electricityDetails = computed(() => {
  const details = currentSolution.value?.electricity_details;
  return Array.isArray(details) ? details : [];
});

const facilityCounts = computed(() => {
  const facilities = facilitiesData.value || [];
  const counts = {
    school: 0,
    hospital: 0,
    anganwadi: 0,
    water_tank: 0,
    handpump: 0,
    mobile_tower: 0
  };
  
  facilities.forEach((f) => {
    const type = String(f?.type || "").toLowerCase();
    if (type === "school") counts.school++;
    else if (type === "hospital") counts.hospital++;
    else if (type === "anganwadi") counts.anganwadi++;
    else if (type === "water_tank") counts.water_tank++;
    else if (type === "handpump") counts.handpump++;
    else if (type === "mobile_tower") counts.mobile_tower++;
  });
  
  return counts;
});

const villageSummary = computed(() => {
  const totalHouses = villageAreas.value.reduce((sum, area) => {
    return sum + (Number(area?.count) || 0);
  }, 0);

  return {
    name: selectedVillage.value?.label?.split(" (")[0] || "Village",
    totalHouses,
    population: getVillagePopulation() || 165,
    facilities: facilityCounts.value
  };
});

const developmentScore = computed(() => {
  if (!Array.isArray(schemeCoverage.value) || !schemeCoverage.value.length) {
    return 0;
  }

  const coverageMap = {};
  schemeCoverage.value.forEach((scheme) => {
    coverageMap[String(scheme?.id || "").trim().toLowerCase()] = getSchemeCoveragePercent(scheme);
  });

  const values = [
    coverageMap.pmay || 0,
    coverageMap.toilet || 0,
    coverageMap.water || 0,
    coverageMap.electricity || 0,
    coverageMap.soakpit || 0
  ];

  const average = values.reduce((sum, value) => sum + value, 0) / values.length;
  return Math.round(average);
});

const developmentLevel = computed(() => {
  if (developmentScore.value < 40) {
    return "Low";
  }

  if (developmentScore.value < 70) {
    return "Medium";
  }

  return "High";
});

const issueAnalysis = computed(() => {
  const totalHouses = Math.max(1, Number(villageSummary.value.totalHouses) || 0);
  const villagePopulation = Number(villageSummary.value.population) || 0;
  const selectedIssueName = String(selectedIssue.value || "");
  const isElectricityIssue = selectedIssueName === "No Electricity Access";
  const isWaterIssue = selectedIssueName === "Low Drinking Water Coverage";
  const isToiletIssue = selectedIssueName === "Low Toilet Coverage";
  const isHospitalIssue = selectedIssueName === "Hospital Access Gap";
  const isWastewaterIssue = selectedIssueName === "Poor Wastewater Management";
  const waterAnalysis = sanitizeWaterAnalysis(currentSolution.value?.water_analysis);
  const toiletAnalysis = sanitizeToiletAnalysis(currentSolution.value?.toilet_analysis);
  const hospitalAnalysis = sanitizeHospitalAnalysis(currentSolution.value?.hospital_analysis);
  const wastewaterAnalysis = sanitizeWastewaterAnalysis(currentSolution.value?.wastewater_analysis);
  const waterDetails = Array.isArray(currentSolution.value?.water_details) ? currentSolution.value.water_details : [];
  const toiletDetails = Array.isArray(currentSolution.value?.toilet_details) ? currentSolution.value.toilet_details : [];
  const hospitalDetails = Array.isArray(currentSolution.value?.hospital_details) ? currentSolution.value.hospital_details : [];
  const wastewaterDetails = Array.isArray(currentSolution.value?.wastewater_details) ? currentSolution.value.wastewater_details : [];

  const coordinates = isElectricityIssue
    ? sanitizeHouses(currentSolution.value?.houses)
        .filter((house) => isHouseEligibleForScheme(house, "electricity"))
        .map((house) => ({ lat: Number(house.lat), lng: Number(house.lng) }))
    : isWaterIssue
      ? sanitizeLatLngObjects(waterDetails.map((item) => item?.affected_house))
    : isToiletIssue
      ? sanitizeLatLngObjects(toiletDetails.flatMap((item) => item?.connection_paths?.map((path) => path[path.length - 1]) || []))
    : isHospitalIssue
      ? sanitizeLatLngObjects(hospitalDetails.flatMap((item) => item?.connection_paths?.map((path) => path[path.length - 1]) || []))
    : isWastewaterIssue
      ? sanitizeLatLngObjects(wastewaterDetails.flatMap((item) => item?.connection_paths?.map((path) => path[path.length - 1]) || []))
    : sanitizeLatLngObjects(issueLocations.value?.[selectedIssueName]);

  const safeHouses = sanitizeHouses(currentSolution.value?.houses);
  const affectedByHouseData = safeHouses.filter((house) => isHouseEligibleForScheme(house, "electricity"));

  const affectedHouses = isElectricityIssue
    ? (affectedByHouseData.length || coordinates.length)
    : isWaterIssue
      ? (Number(waterAnalysis.affected_houses) || coordinates.length)
    : isToiletIssue
      ? (Number(toiletAnalysis.affected_houses) || coordinates.length)
    : isHospitalIssue
      ? (Number(hospitalAnalysis.affected_houses) || coordinates.length)
    : isWastewaterIssue
      ? (Number(wastewaterAnalysis.affected_houses) || coordinates.length)
    : coordinates.length;

  const availableHouses = Math.max(0, totalHouses - affectedHouses);
  const fallbackCoveragePercent = Math.max(0, Math.min(100, Math.round((availableHouses / totalHouses) * 100)));
  const coveragePercent = isWaterIssue
    ? Math.round(Number(waterAnalysis.coverage_percent || fallbackCoveragePercent))
    : isToiletIssue
      ? Math.round(Number(toiletAnalysis.coverage_percent || fallbackCoveragePercent))
    : isHospitalIssue
      ? Math.round(Number(hospitalAnalysis.coverage_percent || fallbackCoveragePercent))
    : isWastewaterIssue
      ? Math.round(Number(wastewaterAnalysis.coverage_percent || fallbackCoveragePercent))
    : fallbackCoveragePercent;
  const gapPercent = isWaterIssue
    ? Math.round(Number(waterAnalysis.gap_percent || Math.max(0, 100 - coveragePercent)))
    : isToiletIssue
      ? Math.round(Number(toiletAnalysis.gap_percent || Math.max(0, 100 - coveragePercent)))
    : isHospitalIssue
      ? Math.round(Number(hospitalAnalysis.gap_percent || Math.max(0, 100 - coveragePercent)))
    : isWastewaterIssue
      ? Math.round(Number(wastewaterAnalysis.gap_percent || Math.max(0, 100 - coveragePercent)))
    : Math.max(0, Math.min(100, 100 - coveragePercent));

  const avgMembersPerHouse = villagePopulation > 0 ? villagePopulation / totalHouses : 0;
  const knownAffectedPopulation = affectedByHouseData.reduce((sum, house) => {
    return sum + Math.max(0, Number(house?.members) || 0);
  }, 0);
  const affectedPopulation = isWaterIssue
    ? Math.round(Number(waterAnalysis.affected_population || 0))
    : isToiletIssue
      ? Math.round(Number(toiletAnalysis.affected_population || 0))
    : isHospitalIssue
      ? Math.round(Number(hospitalAnalysis.affected_population || 0))
    : isWastewaterIssue
      ? Math.round(Number(wastewaterAnalysis.affected_population || 0))
    : Math.round(
        knownAffectedPopulation > 0 ? knownAffectedPopulation : affectedHouses * avgMembersPerHouse
      );

  let priority = "LOW";
  let priorityClass = "priority-low";
  if (gapPercent > 40) {
    priority = "HIGH";
    priorityClass = "priority-high";
  } else if (gapPercent >= 20) {
    priority = "MEDIUM";
    priorityClass = "priority-medium";
  }

  let clustered = false;
  if (coordinates.length > 1) {
    const lats = coordinates.map((point) => Number(point.lat));
    const lngs = coordinates.map((point) => Number(point.lng));
    const latSpan = Math.max(...lats) - Math.min(...lats);
    const lngSpan = Math.max(...lngs) - Math.min(...lngs);
    clustered = Math.max(latSpan, lngSpan) < 0.006;
  }

  const insight = clustered
    ? "Most affected houses are concentrated in one cluster, indicating uneven infrastructure distribution."
    : "Affected houses are spread across the village, suggesting multiple connection paths are needed.";

  const details = Array.isArray(currentSolution.value?.electricity_details) ? currentSolution.value.electricity_details : [];
  const totalPoles = details.reduce((sum, item) => sum + (Number(item?.poles_required) || 0), 0);
  const transformerRequired = details.some((item) => Number(item?.distance_meters) > 600);
  const solutionType = isElectricityIssue
    ? (transformerRequired ? "Transformer Required" : "Grid Extension")
    : isWaterIssue
      ? String(waterAnalysis.solution_type || "mixed")
    : isToiletIssue
      ? "toilet_infra_plan"
    : isHospitalIssue
      ? String(hospitalAnalysis.solution_type || "health_infra_plan")
    : isWastewaterIssue
      ? String(wastewaterAnalysis.solution_type || "wastewater_infra_plan")
    : "Targeted Local Intervention";
  const recommendationText = isElectricityIssue
    ? "Extend electricity line from nearest connected houses."
    : isWaterIssue
      ? `Pipeline extension required for nearby houses, branch pipeline for medium distance homes, and ${Number(waterAnalysis.handpump_required || 0)} handpump recommendation(s) for far or clustered households.`
    : isToiletIssue
      ? `Individual Toilets required: ${Number(toiletAnalysis.individual_toilets || 0)}, Shared Toilets required: ${Number(toiletAnalysis.shared_toilets || 0)}, Community Toilets required: ${Number(toiletAnalysis.community_toilets || 0)}.`
    : isHospitalIssue
      ? `Mobile medical units required: ${Number(hospitalAnalysis.mobile_units || 0)}, Health sub centers required: ${Number(hospitalAnalysis.sub_centers || 0)}, Primary health centers required: ${Number(hospitalAnalysis.primary_centers || 0)}.`
    : isWastewaterIssue
      ? `Individual soak pits required: ${Number(wastewaterAnalysis.individual_soak_pits || 0)}, Shared soak pits required: ${Number(wastewaterAnalysis.shared_soak_pits || 0)}, Drainage pipelines required: ${Number(wastewaterAnalysis.drainage_pipelines || 0)}, Mini treatment plants required: ${Number(wastewaterAnalysis.mini_treatment_plants || 0)}.`
    : "Prioritize high-density affected pockets first, then expand to remaining households.";

  const waterClusters = Number(waterAnalysis.clusters_detected || 0);
  const pipelineLength = Math.round(Number(waterAnalysis.pipeline_length || 0));
  const expectedCoveragePercent = (isWaterIssue || isElectricityIssue || isToiletIssue || isHospitalIssue || isWastewaterIssue) ? 100 : Math.min(100, coveragePercent + Math.round(gapPercent * 0.7));
  const dynamicInsight = isWaterIssue
    ? (waterClusters > 0
      ? "Affected houses are concentrated in one region. Pipeline expansion and handpump placement are recommended for this cluster."
      : "Water access gaps are distributed across the village. Multiple branch pipelines are recommended.")
    : isToiletIssue
      ? (Number(toiletAnalysis.clusters || 0) > 0
        ? "Toilet gaps are concentrated in village pockets. Cluster-based toilet placement is recommended."
        : "Toilet gaps are distributed across the village and need household-level interventions.")
    : isHospitalIssue
      ? (Number(hospitalAnalysis.clusters || 0) > 0
        ? "Hospital access gaps are concentrated in healthcare desert pockets. Cluster-based facility planning is recommended."
        : "Hospital access gaps are distributed across the village and require distributed healthcare interventions.")
    : isWastewaterIssue
      ? (Number(wastewaterAnalysis.clusters || 0) > 0
        ? "Wastewater gaps are concentrated in sanitation hotspots. Cluster-based soak pits and drainage planning is recommended."
        : "Wastewater gaps are spread out and require distributed sanitation interventions.")
    : insight;
  const coverageSubtitle = isWaterIssue ? "Drinking Water Coverage" : (isToiletIssue ? "Toilet Coverage" : (isHospitalIssue ? "Hospital Access Coverage" : (isWastewaterIssue ? "Wastewater Coverage" : "Electricity Coverage")));
  const availableColor = isWaterIssue ? "#2f79b5" : (isToiletIssue ? "#2ecc71" : (isHospitalIssue ? "#43a047" : (isWastewaterIssue ? "#2e7d32" : "#2ecc71")));
  const unavailableColor = isWaterIssue ? "#f08a24" : (isToiletIssue ? "#d64541" : (isHospitalIssue ? "#e53935" : (isWastewaterIssue ? "#c62828" : "#e74c3c")));

  return {
    title: isElectricityIssue ? "Electricity Issue Analysis" : (isWaterIssue ? "Drinking Water Issue Analysis" : (isToiletIssue ? "Toilet Coverage Analysis" : (isHospitalIssue ? "Hospital Access Analysis" : (isWastewaterIssue ? "Wastewater Management Analysis" : `${selectedIssueName} Analysis`)))),
    affectedHouses,
    affectedPopulation,
    coveragePercent,
    gapPercent,
    priority,
    priorityClass,
    insight: dynamicInsight,
    solutionType,
    totalPoles,
    transformerRequired,
    recommendationText,
    expectedCoveragePercent,
    coverageSubtitle,
    availableColor,
    unavailableColor,
    metricLabel: isWaterIssue ? "Total pipeline length" : (isToiletIssue ? "Individual toilets required" : (isHospitalIssue ? "Primary health centers required" : (isWastewaterIssue ? "Drainage pipelines required" : "Total poles required"))),
    metricValue: isWaterIssue ? `${pipelineLength} m` : (isToiletIssue ? String(Number(toiletAnalysis.individual_toilets || 0)) : (isHospitalIssue ? String(Number(hospitalAnalysis.primary_centers || 0)) : (isWastewaterIssue ? String(Number(wastewaterAnalysis.drainage_pipelines || 0)) : String(totalPoles)))),
    secondaryLabel: isWaterIssue ? "Handpump required" : (isToiletIssue ? "Shared + community units" : (isHospitalIssue ? "Sub centers + mobile units" : (isWastewaterIssue ? "Shared pits + treatment plants" : "Transformer"))),
    secondaryValue: isWaterIssue ? String(Number(waterAnalysis.handpump_required || 0)) : (isToiletIssue ? `${Number(toiletAnalysis.shared_toilets || 0)} + ${Number(toiletAnalysis.community_toilets || 0)}` : (isHospitalIssue ? `${Number(hospitalAnalysis.sub_centers || 0)} + ${Number(hospitalAnalysis.mobile_units || 0)}` : (isWastewaterIssue ? `${Number(wastewaterAnalysis.shared_soak_pits || 0)} + ${Number(wastewaterAnalysis.mini_treatment_plants || 0)}` : (transformerRequired ? "Yes" : "No")))),
    benefits: isWaterIssue
      ? ["Better health", "Improved hygiene", "Reduced walking distance", "Better living conditions"]
      : isToiletIssue
        ? ["Improved sanitation", "Reduced disease risk", "Improved hygiene", "Women safety", "Better living standards"]
      : isHospitalIssue
        ? ["Faster emergency response", "Lower travel burden", "Improved maternal care", "Early diagnosis access", "Better public health outcomes"]
      : isWastewaterIssue
        ? ["Cleaner environment", "Reduced contamination", "Lower disease burden", "Improved sanitation", "Better neighborhood hygiene"]
      : ["Improved education", "Better safety", "Digital access", "Economic growth"]
  };
});

const coverageChartStyle = computed(() => {
  const available = Number(issueAnalysis.value.coveragePercent) || 0;
  return {
    background: `conic-gradient(${issueAnalysis.value.availableColor} 0 ${available}%, ${issueAnalysis.value.unavailableColor} ${available}% 100%)`
  };
});

function toggleTheme() {
  themeMode.value = themeMode.value === "light" ? "dark" : "light";
}

function initializeTheme() {
  const savedTheme = localStorage.getItem("digital-twin-theme");
  if (savedTheme === "light" || savedTheme === "dark") {
    themeMode.value = savedTheme;
  } else {
    themeMode.value = "light";
  }
}

watch(themeMode, (newTheme) => {
  localStorage.setItem("digital-twin-theme", newTheme);
});

watch(selectedScheme, async (newScheme) => {
  console.log(`[watch selectedScheme] New scheme: ${newScheme}, mapMode: ${mapMode.value}, is3DReady: ${is3DReady.value}`);

  ensureSchemeDashboardDataLoaded();

  if (newScheme) {
    selectedIssue.value = null;
  }
  
  if (!newScheme) {
    console.log(`[watch selectedScheme] No scheme selected, clearing layer`);
    clearSchemeLayer();
    if (!selectedIssue.value) {
      toggleFacilityVisibility(true);
      renderFacilities(facilitiesData.value);
      renderFacilitiesOSM(facilitiesData.value);
    }
    return;
  }

  toggleFacilityVisibility(false);

  // For 3D mode, ensure viewer is ready before rendering
  if (mapMode.value === "3d") {
    if (!is3DReady.value) {
      console.log(`[watch selectedScheme] 3D not ready yet, waiting for viewer initialization...`);
      await nextTick();
      // Wait a bit more for Cesium to be fully ready
      await new Promise(resolve => setTimeout(resolve, 300));
      console.log(`[watch selectedScheme] 3D ready check after delay: ${is3DReady.value}`);
    }
  }

  await scheduleSchemeLayerRender();
});

watch(is3DReady, async (ready) => {
  if (!ready || !selectedScheme.value) {
    return;
  }

  await scheduleSchemeLayerRender();
});

watch([allHouses, allSurveyData], async () => {
  if (!selectedScheme.value) {
    return;
  }

  await scheduleSchemeLayerRender();
});

watch(mapMode, async () => {
  if (selectedScheme.value) {
    await scheduleSchemeLayerRender();
    return;
  }

  if (selectedIssue.value) {
    await renderIssueLayer();
    return;
  }

  if (!isVillageApplied.value) {
    await renderStateBoundary();
  }

  renderFacilities(facilitiesData.value);
  renderFacilitiesOSM(facilitiesData.value);
});

watch(selectedIssue, async () => {
  if (!selectedIssue.value) {
    clearIssueLayer();
    if (!selectedScheme.value) {
      toggleFacilityVisibility(true);
      renderFacilities(facilitiesData.value);
      renderFacilitiesOSM(facilitiesData.value);
    }
    return;
  }

  selectedScheme.value = null;
  await renderIssueLayer();
});

watch(selectedVillage, async (newVillage) => {
  if (!newVillage || !isVillageApplied.value) {
    await renderStateBoundary();
  }
});

watch(is3DReady, async (ready) => {
  if (ready && !isVillageApplied.value) {
    await renderStateBoundary();
  }
});

function formatMeters(value) {
  const meters = Number(value);
  if (!Number.isFinite(meters)) {
    return "0 meters";
  }
  return `${Math.round(meters)} meters`;
}

function formatCost(value) {
  if (!value) return "0";
  return Number(value).toLocaleString("en-IN");
}

function getEstimatedCost(sol) {
  return (
    sol?.recommended_solution?.estimated_cost ||
    sol?.wastewater_plan?.recommended_solution?.estimated_cost ||
    sol?.toilet_plan?.recommended_solution?.estimated_cost ||
    sol?.hospital_plan?.recommended_solution?.estimated_cost ||
    sol?.anganwadi_plan?.recommended_solution?.estimated_cost ||
    sol?.school_plan?.recommended_solution?.estimated_cost ||
    0
  );
}

const villageAreas = computed(() => {
  if (!isVillageApplied.value) {
    return [];
  }

  const selectedVillageName = String(selectedVillage.value?.label || "").toLowerCase();

  return allAreas.value.filter((area) => {
    const villageText = String(area.village || area.village_name || "").toLowerCase();

    if (!villageText) {
      return true;
    }

    return selectedVillageName ? villageText.includes(selectedVillageName.split(" (")[0]) : true;
  });
});

const issueItems = computed(() => {
  const impactScores = {
    "Low Drinking Water Coverage": 10,
    "Low Toilet Coverage": 9,
    "No Electricity Access": 8,
    "Poor Wastewater Management": 7,
    "Hospital Access Gap": 7,
    "Anganwadi Gap": 5,
    "Poor Road Connectivity": 4,
    "Housing Infrastructure Need": 4
  };

  const importanceCategoryScores = {
    "Low Drinking Water Coverage": 10,
    "Low Toilet Coverage": 10,
    "No Electricity Access": 9,
    "Poor Wastewater Management": 8,
    "Hospital Access Gap": 8,
    "Anganwadi Gap": 6,
    "Poor Road Connectivity": 5,
    "Housing Infrastructure Need": 5
  };

  const summaries = Array.isArray(issueSummaries.value) ? issueSummaries.value : [];
  let baseItems = [];

  if (summaries.length) {
    baseItems = summaries
      .filter((item) => Number(item?.households || 0) > 0)
      .map((item, index) => ({
        label: String(item?.issue_name || ""),
        count: Number(item?.households || 0),
        sourceIndex: index
      }));
  } else {
    const counts = issueCounts.value || {};
    baseItems = Object.entries(counts)
      .filter(([, count]) => Number(count || 0) > 0)
      .map(([label, count], index) => ({
        label,
        count: Number(count || 0),
        sourceIndex: index
      }));
  }

  const maxHouseholds = Math.max(...baseItems.map((item) => Number(item.count || 0)), 0);

  const scoredItems = baseItems.map((item) => {
    const householdsAffected = Number(item.count || 0);
    const affectedScoreRaw = maxHouseholds > 0 ? (householdsAffected / maxHouseholds) * 10 : 0;
    const affectedScore = householdsAffected > 0 ? Math.max(1, affectedScoreRaw) : 0;
    const coverageGapPercent = maxHouseholds > 0 ? (householdsAffected / maxHouseholds) * 10 : 0;
    const issueImpactLevel = Number(impactScores[item.label] ?? 5);
    const issueImportanceCategory = Number(importanceCategoryScores[item.label] ?? 6);

    const priorityScore =
      0.45 * issueImpactLevel +
      0.25 * issueImportanceCategory +
      0.20 * affectedScore +
      0.10 * coverageGapPercent;

    let priorityLevel = "LOW";
    if (priorityScore >= 8) {
      priorityLevel = "HIGH";
    } else if (priorityScore >= 5) {
      priorityLevel = "MED";
    }

    return {
      ...item,
      priority_score: Math.round(priorityScore * 100) / 100,
      priority_level: priorityLevel,
      meta: householdsAffected === 1 ? "1 household" : `${householdsAffected} households`
    };
  });

  return scoredItems.sort((a, b) => {
    if (b.priority_score !== a.priority_score) {
      return b.priority_score - a.priority_score;
    }
    if (b.count !== a.count) {
      return b.count - a.count;
    }
    return a.sourceIndex - b.sourceIndex;
  });
});

function toggleFacilityVisibility(show) {
  const viewer = viewerRef.value;
  if (viewer) {
    viewer.entities.values.forEach((entity) => {
      const entityType = entity?.properties?.entityType?.getValue?.();
      if (entity?.name === "facility" || entity?.name === "facility-marker" || entityType === "facility-shape" || entityType === "facility-marker" || entityType === "facility") {
        entity.show = Boolean(show);
      }
    });
  }

  if (osmMap && osmFacilityLayer) {
    const hasLayer = osmMap.hasLayer(osmFacilityLayer);
    if (show && !hasLayer) {
      osmFacilityLayer.addTo(osmMap);
    }
    if (!show && hasLayer) {
      osmMap.removeLayer(osmFacilityLayer);
    }
  }
}

function clearSchemeLayer() {
  const viewer = viewerRef.value;
  if (viewer && Array.isArray(schemeLayer)) {
    schemeLayer.forEach((entityRef) => {
      try {
        if (typeof entityRef === "string") {
          viewer.entities.removeById(entityRef);
          return;
        }
        viewer.entities.remove(entityRef);
      } catch (err) {
        // Ignore stale Cesium entity references during layer cleanup.
      }
    });
  }
  schemeLayer = [];

  if (osmSchemeLayer) {
    osmSchemeLayer.clearLayers();
  }
}

function clearIssueLayer() {
  if (viewerRef.value) {
    viewerRef.value.entities.values
      .filter((entity) => entity.name === "issue-house-walls" || entity.name === "issue-house-roof" || entity.name === "issue-house-marker" || entity.name === "issue-electricity-marker")
      .forEach((entity) => viewerRef.value.entities.remove(entity));
  }

  clearOSMIssueMarkers();
  clearSolutionLayers();
}

function getFilteredSchemeHouses() {
  if (!selectedSchemeId.value) {
    console.log(`[getFilteredSchemeHouses] No scheme selected`);
    return [];
  }

  // === Merge survey data (eligibility) with house data (coordinates) ===
  const safeSurvey = JSON.parse(JSON.stringify(allSurveyData.value || []));
  const safeHouses = JSON.parse(JSON.stringify(allHouses.value || []));

  console.log(`[getFilteredSchemeHouses] Input: safeSurvey=${safeSurvey.length}, safeHouses=${safeHouses.length}`);

  // Create lookup for coordinates by house_id
  const houseMap = {};
  safeHouses.forEach((h) => {
    houseMap[h.house_id] = h;
  });

  // Filter eligible survey houses
  const eligibleSurveyHouses = safeSurvey.filter((h) =>
    isHouseEligibleForScheme(h, selectedSchemeId.value)
  );

  // Attach coordinates from houses table
  const result = eligibleSurveyHouses
    .map((h) => ({
      ...h,
      lat: houseMap[h.house_id]?.lat,
      lng: houseMap[h.house_id]?.lng
    }))
    .filter((h) => h.lat !== undefined && h.lng !== undefined);

  console.log(
    `[Scheme Filter] ${selectedSchemeId.value}: ${eligibleSurveyHouses.length} eligible, ${result.length} with coordinates`
  );

  return result;
}

function getSafeSchemeHouses() {
  return getFilteredSchemeHouses()
    .map((house) => ({
      lat: Number(house?.lat),
      lng: Number(house?.lng),
      eligible: Number.isFinite(Number(house?.lat)) && Number.isFinite(Number(house?.lng))
    }))
    .filter((house) => house.eligible);
}

function add3DSchemeHighlight(house, color) {
  const viewer = viewerRef.value;
  console.log(`[add3DSchemeHighlight] ENTERED - viewer exists=${!!viewer}, is3DReady=${is3DReady.value}, house.lat=${house?.lat}, house.lng=${house?.lng}`);
  
  if (!viewer || !is3DReady.value) {
    console.warn(`[add3DSchemeHighlight] ⚠️ Viewer NOT READY - viewer=${!!viewer}, is3DReady=${is3DReady.value}`);
    return;
  }

  const lng = Number(house?.lng);
  const lat = Number(house?.lat);
  console.log(`[add3DSchemeHighlight] Parsed coords: lat=${lat}, lng=${lng}, isFinite=${Number.isFinite(lng) && Number.isFinite(lat)}`);
  
  if (!Number.isFinite(lng) || !Number.isFinite(lat)) {
    console.warn(`[add3DSchemeHighlight] Invalid coordinates: lat=${lat}, lng=${lng}`);
    return;
  }

  const WALL_COLOR = "#f2e6d9";
  const ROOF_COLORS = {
    pmay: "#d63031",
    toilet: "#e67e22",
    water: "#0984e3",
    electricity: "#f1c40f",
    soakpit: "#6c5ce7"
  };
  const wallHeight = 12;
  const roofHeight = 4;
  const width = 12;
  const depth = 12;
  const roofColor = ROOF_COLORS[selectedScheme.value] || color;
  const wallPosition = Cesium.Cartesian3.fromDegrees(lng, lat, wallHeight / 2);
  const roofPosition = Cesium.Cartesian3.fromDegrees(lng, lat, wallHeight + roofHeight / 2);

  const wall = viewer.entities.add({
    name: "scheme-house",
    position: wallPosition,
    box: {
      dimensions: new Cesium.Cartesian3(width, depth, wallHeight),
      material: Cesium.Color.fromCssColorString(WALL_COLOR),
      outline: false
    }
  });

  const roof = viewer.entities.add({
    name: "scheme-house",
    position: roofPosition,
    box: {
      dimensions: new Cesium.Cartesian3(width + 1, depth + 1, roofHeight),
      material: Cesium.Color.fromCssColorString(roofColor),
      outline: false
    }
  });

  if (wall) {
    schemeLayer.push(wall);
  }
  if (roof) {
    schemeLayer.push(roof);
  }
  
  console.log(`[add3DSchemeHighlight] ✓ Created 3D entities at lat=${lat}, lng=${lng}, schemeLayer.length=${schemeLayer.length}`);
}

function add2DSchemeMarker(house, color) {
  if (!osmMap) {
    return;
  }

  if (!osmSchemeLayer) {
    osmSchemeLayer = L.layerGroup().addTo(osmMap);
  }

  const marker = L.circleMarker([house.lat, house.lng], {
    radius: 7,
    color,
    fillColor: color,
    fillOpacity: 0.92,
    weight: 1
  });

  marker.addTo(osmSchemeLayer);
}

function renderSchemeLayer() {
  console.log(`[renderSchemeLayer] CALLED schemeId=${selectedScheme.value}, mapMode=${mapMode.value}, is3DReady=${is3DReady.value}`);
  
  clearSchemeLayer();

  if (!isVillageApplied.value || !selectedVillage.value) {
    console.log(`[renderSchemeLayer] Early return: village not applied`);
    toggleFacilityVisibility(true);
    return;
  }

  if (selectedIssue.value) {
    console.log(`[renderSchemeLayer] Early return: issue selected`);
    return;
  }

  const schemeId = selectedScheme.value;
  const config = schemeMap[schemeId];
  
  console.log(`[renderSchemeLayer] schemeId=${schemeId}, config exists=${!!config}`);
  
  if (!schemeId || !config) {
    console.log(`[renderSchemeLayer] Early return: no scheme or config`);
    toggleFacilityVisibility(true);
    return;
  }

  // For 3D mode, ensure viewer is ready
  if (mapMode.value === "3d" && !is3DReady.value) {
    console.warn(`[renderSchemeLayer] ⚠️ Viewer not ready in 3D mode - aborting render`);
    return;
  }

  console.log(`[renderSchemeLayer] All guards passed, proceeding with render...`);
  console.log(`[renderSchemeLayer] mapMode=${mapMode.value}, viewerRef.value=${!!viewerRef.value}`);
  console.log(`[renderSchemeLayer] allSurveyData.length=${allSurveyData.value.length}, allHouses.length=${allHouses.value.length}`);

  ensureSchemeDashboardDataLoaded();

  toggleFacilityVisibility(false);

  const safeHouses = getSafeSchemeHouses();
  console.log(`[renderSchemeLayer] Got ${safeHouses.length} safe houses to render`);
  
  if (safeHouses.length === 0) {
    console.warn(`[renderSchemeLayer] ⚠️ NO HOUSES TO RENDER! scheme=${schemeId}`);
  }
  
  safeHouses.forEach((house, index) => {
    if (mapMode.value === "3d") {
      console.log(`[renderSchemeLayer] [${index+1}/${safeHouses.length}] Rendering 3D highlight for house at lat=${house.lat}, lng=${house.lng}`);
      add3DSchemeHighlight(house, config.color);
    } else {
      console.log(`[renderSchemeLayer] [${index+1}/${safeHouses.length}] Rendering 2D marker for house at lat=${house.lat}, lng=${house.lng}`);
      add2DSchemeMarker(house, config.color);
    }
  });
  
  console.log(`[renderSchemeLayer] ✓ COMPLETE - rendered ${safeHouses.length} entities in ${mapMode.value} mode`);
}

async function scheduleSchemeLayerRender() {
  if (!selectedScheme.value) {
    return;
  }

  if (!Array.isArray(allHouses.value) || !Array.isArray(allSurveyData.value) || !allHouses.value.length || !allSurveyData.value.length) {
    return;
  }

  await nextTick();
  await new Promise((resolve) => requestAnimationFrame(() => resolve()));
  renderSchemeLayer();
}

function getPriorityClass(level) {
  const normalized = String(level).toUpperCase();
  if (normalized === "HIGH") return "priority-high";
  if (normalized === "MEDIUM" || normalized === "MED") return "priority-medium";
  return "priority-low";
}

function getPriorityShort(level) {
  const normalized = String(level).toUpperCase();
  if (normalized === "HIGH") return "HIGH";
  if (normalized === "MEDIUM" || normalized === "MED") return "MED";
  return "LOW";
}

const sanitationScore = computed(() => {
  const issuePenalty = issueItems.value
    .filter((item) => item.label.toLowerCase().includes("sanitation"))
    .reduce((sum, item) => sum + item.count * 14, 0);
  return Math.max(12, 90 - issuePenalty);
});

const waterScore = computed(() => {
  const issuePenalty = issueItems.value
    .filter((item) => item.label.toLowerCase().includes("water"))
    .reduce((sum, item) => sum + item.count * 12, 0);
  return Math.max(10, 88 - issuePenalty);
});

const infrastructureScore = computed(() => {
  const issuePenalty = issueItems.value
    .filter((item) => {
      const text = item.label.toLowerCase();
      return text.includes("road") || text.includes("drainage") || text.includes("wastewater");
    })
    .reduce((sum, item) => sum + item.count * 10, 0);
  return Math.max(15, 86 - issuePenalty);
});

const incomeScore = computed(() => {
  const areas = villageAreas.value;
  if (!areas.length) {
    return 0;
  }

  const developed = areas.filter((area) => area.category === "developed").length;
  const semiDeveloped = areas.filter((area) => area.category === "semi-developed").length;
  const weighted = (developed * 1 + semiDeveloped * 0.6) / areas.length;

  return Math.round(weighted * 100);
});

function getVillagePopulation() {
  return villageAreas.value.reduce((sum, area) => sum + (Number(area.population) || 0), 0);
}

function getVillageScore() {
  return Math.round(
    (
      sanitationScore.value +
      waterScore.value +
      infrastructureScore.value +
      incomeScore.value
    ) / 4
  );
}

function getBoxColor(category) {
  if (category === "underdeveloped") {
    return Cesium.Color.RED;
  }
  if (category === "developed") {
    return Cesium.Color.GREEN;
  }
  return Cesium.Color.YELLOW;
}

// ...existing code...

function toPolygonHeights(coordinates) {
  if (!Array.isArray(coordinates) || coordinates.length < 3) {
    return [];
  }

  const elevated = [];
  coordinates.forEach((point) => {
    const lng = Number(point?.[0]);
    const lat = Number(point?.[1]);

    if (!Number.isFinite(lng) || !Number.isFinite(lat)) {
      return;
    }

    const polygonHeight = 10;
    elevated.push(lng, lat, polygonHeight);
  });

  return elevated;
}

function toBoundaryFlat(coordinates) {
  if (!Array.isArray(coordinates) || coordinates.length < 3) {
    return [];
  }

  const flat = [];
  coordinates.forEach((point) => {
    const lng = Number(point?.[0]);
    const lat = Number(point?.[1]);
    if (Number.isFinite(lng) && Number.isFinite(lat)) {
      flat.push(lng, lat);
    }
  });

  return flat;
}

function addPopulationBoxes(areas) {
  const viewer = viewerRef.value;

  areas.forEach((area, index) => {
    if (!Array.isArray(area.coordinates) || !area.coordinates.length) {
      return;
    }

    const firstPoint = area.coordinates[0];
    const lng = Number(firstPoint?.[0]);
    const lat = Number(firstPoint?.[1]);
    if (!Number.isFinite(lng) || !Number.isFinite(lat)) {
      return;
    }

    const population = Number(area.population) || 0;
    const height = Math.max(20, population * 5);
    const stagger = (index % 8) * 0.00004;

    viewer.entities.add({
      name: area.area_id,
      position: Cesium.Cartesian3.fromDegrees(lng + stagger, lat + stagger, height / 2),
      box: {
        dimensions: new Cesium.Cartesian3(40, 40, height),
        material: getBoxColor(area.category).withAlpha(0.8),
        outline: true,
        outlineColor: Cesium.Color.BLACK.withAlpha(0.25)
      },
      properties: {
        ...area,
        entityType: "box"
      }
    });
  });
}

function getIssueColor(issue) {
  if (issue === "Low Toilet Coverage")
    return Cesium.Color.PINK;
  if (issue === "Low Drinking Water Coverage")
    return Cesium.Color.BLUE;
  if (issue === "No Electricity Access")
    return Cesium.Color.YELLOW;
  if (issue === "Poor Road Connectivity")
    return Cesium.Color.ORANGE;
  if (issue === "Poor Wastewater Management")
    return Cesium.Color.PURPLE;
  if (issue === "Housing Infrastructure Need")
    return Cesium.Color.BROWN;
  return Cesium.Color.RED;
}

function drawAffectedHouse(lat, lng, issue) {
  const viewer = viewerRef.value;
  if (!viewer) return;

  const roofColor = getIssueColor(issue);
  const position = Cesium.Cartesian3.fromDegrees(lng, lat);

  // house walls
  viewer.entities.add({
    name: "issue-house-walls",
    position: position,
    box: {
      dimensions: new Cesium.Cartesian3(9, 9, 6),
      material: Cesium.Color.fromCssColorString("#f5d7b2")
    }
  });

  // roof
  viewer.entities.add({
    name: "issue-house-roof",
    position: Cesium.Cartesian3.fromDegrees(lng, lat, 4),
    box: {
      dimensions: new Cesium.Cartesian3(10, 10, 3.5),
      material: roofColor
    }
  });
}

function drawElectricityAffectedMarker(lat, lng) {
  const viewer = viewerRef.value;
  if (!viewer || mapMode.value === "3d") return;

  const safeLat = Number(lat);
  const safeLng = Number(lng);
  if (!Number.isFinite(safeLat) || !Number.isFinite(safeLng)) {
    return;
  }

  viewer.entities.add({
    name: "issue-electricity-marker",
    position: Cesium.Cartesian3.fromDegrees(safeLng, safeLat),
    point: {
      pixelSize: 10,
      color: Cesium.Color.RED,
      outlineColor: Cesium.Color.WHITE,
      outlineWidth: 1,
      heightReference: Cesium.HeightReference.CLAMP_TO_GROUND,
      disableDepthTestDistance: Number.POSITIVE_INFINITY
    }
  });
}

function getIssueColorHex(issue) {
  if (issue === "Low Toilet Coverage") {
    return "#ff5ea8";
  }
  if (issue === "Low Drinking Water Coverage") {
    return "#2f79b5";
  }
  if (issue === "No Electricity Access") {
    return "#f3be32";
  }
  if (issue === "Poor Road Connectivity") {
    return "#f08a24";
  }
  if (issue === "Poor Wastewater Management") {
    return "#8e5ac8";
  }
  if (issue === "Housing Infrastructure Need") {
    return "#8a5a3c";
  }
  return "#d94545";
}

function clearOSMIssueMarkers() {
  if (osmIssueLayer) {
    osmIssueLayer.clearLayers();
  }
}

function clearOSMFacilityMarkers() {
  if (osmFacilityLayer) {
    osmFacilityLayer.clearLayers();
  }
}

function clearOSMVillageMarker() {
  if (osmVillageMarker && osmMap) {
    osmMap.removeLayer(osmVillageMarker);
    osmVillageMarker = null;
  }
}

function clearVillageMarkers() {
  if (osmMap) {
    clearOSMIssueMarkers();
    clearOSMFacilityMarkers();
    clearOSMVillageMarker();
  }

  const viewer = viewerRef.value;
  if (!viewer) {
    return;
  }

  viewer.entities.values
    .filter((entity) => {
      const entityType = entity?.properties?.entityType?.getValue?.();
      return (
        entity?.name === "issue-house-walls" ||
        entity?.name === "issue-house-roof" ||
        entity?.name === "issue-house-marker" ||
        entity?.name === "issue-electricity-marker" ||
        entity?.name === "facility" ||
        entity?.name === "facility-marker" ||
        entity?.name === "scheme-house" ||
        entity?.name === "village" ||
        entityType === "facility-shape" ||
        entityType === "facility-marker" ||
        entityType === "facility"
      );
    })
    .forEach((entity) => {
      try {
        viewer.entities.remove(entity);
      } catch (error) {
        // Ignore stale entity references during overview cleanup.
      }
    });
}

async function loadMaharashtraGeoJSON() {
  if (maharashtraGeoJSON) {
    return maharashtraGeoJSON;
  }

  try {
    const res = await fetch(MAHARASHTRA_GEOJSON_URL);
    const data = await res.json();
    maharashtraGeoJSON = Array.isArray(data?.features)
      ? data.features.find((item) => item?.properties?.NAME_1 === "Maharashtra")
      : null;

    if (!maharashtraGeoJSON) {
      console.error("Maharashtra feature not found in GeoJSON");
    }
    return maharashtraGeoJSON;
  } catch (error) {
    console.error("[loadMaharashtraGeoJSON] Error:", error);
    return null;
  }
}

function clearMaharashtraBoundary() {
  if (maharashtraLayer2D && osmMap) {
    osmMap.removeLayer(maharashtraLayer2D);
    maharashtraLayer2D = null;
  }

  const viewer = viewerRef.value;
  if (viewer && maharashtraDataSource3D) {
    viewer.dataSources.remove(maharashtraDataSource3D, true);
    maharashtraDataSource3D = null;
  }
}

async function renderMaharashtra2D() {
  if (!osmMap) {
    return;
  }

  const feature = await loadMaharashtraGeoJSON();
  if (!feature) {
    return;
  }

  if (maharashtraLayer2D) {
    osmMap.removeLayer(maharashtraLayer2D);
  }

  maharashtraLayer2D = L.geoJSON(feature, {
    style: {
      color: "#1d4ed8",
      weight: 3,
      fillColor: "#3b82f6",
      fillOpacity: 0.05
    }
  });

  maharashtraLayer2D.addTo(osmMap);
}

function zoomToMaharashtra2D() {
  if (!osmMap) {
    return;
  }

  osmMap.setView([MAHARASHTRA_CENTER.lat, MAHARASHTRA_CENTER.lng], 7, {
    animate: false,
    duration: 0
  });
}

async function renderMaharashtra3D() {
  if (!viewerRef.value) {
    return;
  }

  // Force camera before loading MultiPolygon boundary to avoid stale terrain framing.
  forceMaharashtraTopView();

  const feature = await loadMaharashtraGeoJSON();
  if (!feature) {
    return;
  }

  if (maharashtraDataSource3D) {
    viewerRef.value.dataSources.remove(maharashtraDataSource3D);
  }

  try {
    const safeFeature = JSON.parse(JSON.stringify(feature));
    maharashtraDataSource3D = await Cesium.GeoJsonDataSource.load(safeFeature, {
      stroke: Cesium.Color.BLUE,
      strokeWidth: 3,
      fill: Cesium.Color.BLUE.withAlpha(0.06)
    });

    viewerRef.value.dataSources.add(maharashtraDataSource3D);
    forceMaharashtraTopView();
  } catch (error) {
    console.warn("Error rendering Maharashtra 3D boundary:", error);
    maharashtraDataSource3D = null;
  }
}

function forceMaharashtraTopView() {
  if (!viewerRef.value) {
    return;
  }

  viewerRef.value.camera.setView({
    destination: Cesium.Cartesian3.fromDegrees(
      MAHARASHTRA_CAMERA_POSITION.lng,
      MAHARASHTRA_CAMERA_POSITION.lat,
      MAHARASHTRA_CAMERA_POSITION.height
    ),
    orientation: {
      heading: 0,
      pitch: -Cesium.Math.PI_OVER_TWO,
      roll: 0
    }
  });
}

function focusCameraOnVillageBoundary3D() {
  if (!viewerRef.value || !cesiumBoundaryEntity || !cesiumViewer) {
    return;
  }

  const hierarchy = cesiumBoundaryEntity.polygon?.hierarchy?.getValue?.(Cesium.JulianDate.now());
  const positions = Array.isArray(hierarchy?.positions) ? hierarchy.positions : [];
  if (!positions.length) {
    return;
  }

  const boundingSphere = Cesium.BoundingSphere.fromPoints(positions);
  const distance = boundingSphere.radius * 2.8;

  viewerRef.value.camera.flyToBoundingSphere(boundingSphere, {
    duration: 0.8,
    offset: new Cesium.HeadingPitchRange(0, -Cesium.Math.PI_OVER_FOUR, distance)
  });
}

async function renderStateBoundary() {
  if (isVillageApplied.value) {
    return;
  }

  clearVillageMarkers();
  clearVillageBoundary();

  if (mapMode.value === "2d") {
    await renderMaharashtra2D();
    zoomToMaharashtra2D();
  } else if (mapMode.value === "3d") {
    await renderMaharashtra3D();
    forceMaharashtraTopView();
  }
}

function clearVillageBoundary() {
  if (cesiumBoundaryEntity && cesiumViewer) {
    cesiumViewer.entities.removeById(cesiumBoundaryEntity.id);
    cesiumBoundaryEntity = null;
  }

  if (osmBoundaryLayer) {
    osmBoundaryLayer.clearLayers();
  }
}

function renderVillageBoundary(village) {
  clearMaharashtraBoundary();
  clearVillageBoundary();

  const boundaryLatLng = getBoundaryForVillage(village);
  if (!boundaryLatLng || !boundaryLatLng.length) {
    return;
  }

  if (osmBoundaryLayer) {
    L.polygon(boundaryLatLng, {
      color: "#3388ff",
      weight: 2,
      fillColor: "#3388ff",
      fillOpacity: 0.15
    }).addTo(osmBoundaryLayer);
  }

  const boundary3D = toBoundary3DFlat(boundaryLatLng);
  if (cesiumViewer && boundary3D.length >= 6) {
    try {
      cesiumBoundaryEntity = cesiumViewer.entities.add({
        name: "Girola Boundary",
        polygon: {
          hierarchy: Cesium.Cartesian3.fromDegreesArray(boundary3D),
          material: Cesium.Color.BLUE.withAlpha(0.15),
          outline: true,
          outlineColor: Cesium.Color.BLUE,
          perPositionHeight: false,
          height: 0
        }
      });
    } catch (boundaryError) {
      console.warn("Skipped invalid boundary geometry:", boundaryError);
    }
  }
}

function drawAffectedHouseOSM(lat, lng, issue) {
  if (!osmIssueLayer) {
    return;
  }

  L.circleMarker([lat, lng], {
    radius: 7,
    fillColor: getIssueColorHex(issue),
    fillOpacity: 0.82,
    color: "#1f2933",
    weight: 1
  }).addTo(osmIssueLayer);
}

function showVillageTooltip(villageName, population, position) {
  villageTooltip.value = {
    visible: true,
    left: position.x,
    top: position.y,
    name: String(villageName || "").toUpperCase(),
    population: Number(population || 0).toLocaleString("en-IN")
  };
}

function hideVillageTooltip() {
  villageTooltip.value.visible = false;
}

function focusCameraOnHouses(houses) {
  if (!cesiumViewer || mapMode.value !== "3d" || !Array.isArray(houses) || !houses.length) {
    return;
  }

  const safeHouses = houses.filter((house) => Number.isFinite(Number(house?.lat)) && Number.isFinite(Number(house?.lng)));
  if (!safeHouses.length) {
    return;
  }

  const avgLat = safeHouses.reduce((sum, house) => sum + Number(house.lat), 0) / safeHouses.length;
  const avgLng = safeHouses.reduce((sum, house) => sum + Number(house.lng), 0) / safeHouses.length;

  cesiumViewer.camera.flyTo({
    destination: Cesium.Cartesian3.fromDegrees(avgLng, avgLat, 400),
    orientation: {
      heading: 0,
      pitch: Cesium.Math.toRadians(-45),
      roll: 0
    },
    duration: 1.5
  });
}

function switchMap(mode) {
  mapMode.value = mode;

  const cesiumContainer = document.getElementById("cesiumContainer");
  const osmContainer = document.getElementById("osmContainer");

  if (!cesiumContainer || !osmContainer) {
    return;
  }

  if (mode === "3d") {
    cesiumContainer.style.display = "block";
    osmContainer.style.display = "none";
    hideVillageTooltip();
    clearLegacyHouseMarkers3D();
    if (selectedIssue.value === "No Electricity Access" && currentSolution.value) {
      safeRenderElectricitySolution3D(currentSolution.value);
    }
    if (selectedIssue.value === "Low Drinking Water Coverage" && currentSolution.value) {
      safeRenderWaterSolution3D(currentSolution.value);
    }
    if (selectedIssue.value === "Low Toilet Coverage" && currentSolution.value) {
      safeRenderToiletSolution3D(currentSolution.value);
    }
    if (selectedIssue.value === "Hospital Access Gap" && currentSolution.value) {
      safeRenderHospitalSolution3D(currentSolution.value);
    }
    if (selectedIssue.value === "Poor Wastewater Management" && currentSolution.value) {
      safeRenderWastewaterSolution3D(currentSolution.value);
    }
    if (selectedIssue.value === "Anganwadi Gap" && currentSolution.value) {
      safeRenderAnganwadiSolution3D(currentSolution.value);
    }

    if (cesiumViewer && isVillageApplied.value && selectedVillage.value) {
      cesiumViewer.camera.flyTo({
        destination: Cesium.Cartesian3.fromDegrees(selectedVillage.value.lng, selectedVillage.value.lat, 900),
        orientation: {
          heading: 0,
          pitch: Cesium.Math.toRadians(-55),
          roll: 0
        },
        duration: 1.2
      });
    }

    if (!isVillageApplied.value) {
      setTimeout(() => {
        forceMaharashtraTopView();
      }, 200);
    }
  } else {
    cesiumContainer.style.display = "none";
    osmContainer.style.display = "block";
    hideVillageTooltip();
    if (osmMap) {
      setTimeout(() => osmMap.invalidateSize(), 0);
    }
    if (selectedIssue.value === "No Electricity Access" && currentSolution.value) {
      renderElectricitySolution2D(currentSolution.value);
    }
    if (selectedIssue.value === "Low Drinking Water Coverage" && currentSolution.value) {
      renderWaterSolution2D(currentSolution.value);
    }
    if (selectedIssue.value === "Low Toilet Coverage" && currentSolution.value) {
      renderToiletSolution2D(currentSolution.value);
    }
    if (selectedIssue.value === "Hospital Access Gap" && currentSolution.value) {
      renderHospitalSolution2D(currentSolution.value);
    }
    if (selectedIssue.value === "Poor Wastewater Management" && currentSolution.value) {
      renderWastewaterSolution2D(currentSolution.value);
    }
    if (selectedIssue.value === "Anganwadi Gap" && currentSolution.value) {
      renderAnganwadiSolution2D(currentSolution.value);
    }
  }

  void nextTick(async () => {
    if (isVillageApplied.value && selectedVillage.value) {
      renderVillageBoundary(selectedVillage.value);
      return;
    }

    // No village applied - show Maharashtra boundary
    await renderStateBoundary();

    if (selectedScheme.value) {
      toggleFacilityVisibility(false);
      await scheduleSchemeLayerRender();
      return;
    }

    if (selectedIssue.value) {
      await renderIssueLayer();
      return;
    }

    clearSchemeLayer();
    toggleFacilityVisibility(true);
    renderFacilities(facilitiesData.value);
    renderFacilitiesOSM(facilitiesData.value);
  });
}

function initOSM() {
  if (osmMap) {
    return;
  }

  osmMap = L.map("osmContainer", {
    zoomControl: true,
    attributionControl: true
  }).setView([MAHARASHTRA_VIEW.lat, MAHARASHTRA_VIEW.lng], 7);

  L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
    maxZoom: 19
  }).addTo(osmMap);

  osmBoundaryLayer = L.layerGroup().addTo(osmMap);
  osmIssueLayer = L.layerGroup().addTo(osmMap);
  osmFacilityLayer = L.layerGroup().addTo(osmMap);
  osmSchemeLayer = L.layerGroup().addTo(osmMap);

  if (selectedScheme.value) {
    void scheduleSchemeLayerRender();
  }

  // Render state boundary after OSM is ready
  setTimeout(() => {
    void renderStateBoundary();
  }, 500);
}

function getFacilityEmojiForType(type) {
  if (type === "school") {
    return "🏫";
  }
  if (type === "hospital") {
    return "🏨";
  }
  if (type === "water_tank") {
    return "💧";
  }
  if (type === "mobile_tower") {
    return "📡";
  }
  return "";
}

function addVillageMarkerOSM(village) {
  if (!osmMap || !village) {
    return;
  }

  clearOSMVillageMarker();

  const villageName = String(village.village_name || village.label || village.name || "Village");
  const population = Number(village.population || getVillagePopulation() || 0).toLocaleString("en-IN");

  const villageIcon = L.icon({
    iconUrl: "/marker-red.png",
    iconSize: [38, 38],
    iconAnchor: [19, 38]
  });

  osmVillageMarker = L.marker([Number(village.lat), Number(village.lng)], {
    icon: villageIcon
  }).addTo(osmMap);

  osmVillageMarker.bindTooltip(
    `<div class="leaflet-village-title">${villageName.toUpperCase()}</div><div class="leaflet-village-text">Population: ${population}</div>`,
    {
      className: "leaflet-village-tooltip",
      direction: "top",
      offset: [0, -28],
      opacity: 1
    }
  );
}

function renderFacilitiesOSM(facilities) {
  if (!osmMap || !osmFacilityLayer) {
    return;
  }

  clearOSMFacilityMarkers();

  if (!facilities || selectedIssue.value) {
    return;
  }

  (Array.isArray(facilities) ? facilities : []).forEach((f) => {
    const lat = Number(f?.lat);
    const lng = Number(f?.lng);
    const type = String(f?.type || "").toLowerCase();
    const emoji = getFacilityEmojiForType(type);

    if (!Number.isFinite(lat) || !Number.isFinite(lng) || !emoji) {
      return;
    }

    const icon = L.divIcon({
      className: "facility-emoji-icon",
      html: `<span>${emoji}</span>`,
      iconSize: [30, 30],
      iconAnchor: [15, 15]
    });

    L.marker([lat, lng], { icon })
      .bindTooltip(String(f.name || ""), { direction: "top", offset: [0, -8] })
      .addTo(osmFacilityLayer);
  });
}

function highlightIssue(issueName, areas) {
  const viewer = viewerRef.value;

  if (viewer) {
    // Remove previous issue houses
    viewer.entities.values
      .filter((entity) => entity.name === "issue-house-walls" || entity.name === "issue-house-roof" || entity.name === "issue-house-marker" || entity.name === "issue-electricity-marker")
      .forEach((entity) => viewer.entities.remove(entity));
  }

  clearOSMIssueMarkers();

  if (mapMode.value === "3d") {
    clearLegacyHouseMarkers3D();
  }

  if (!issueName) {
    return;
  }

  const issueText = String(issueName);
  const is3DMode = mapMode.value === "3d";
  const coords = Array.isArray(issueLocations.value?.[issueText])
    ? issueLocations.value[issueText]
    : [];

  coords.forEach((c) => {
    const lat = Number(c?.lat);
    const lng = Number(c?.lng);
    if (!Number.isFinite(lat) || !Number.isFinite(lng)) {
      return;
    }
    if (issueText === "No Electricity Access" || issueText === "Low Drinking Water Coverage" || issueText === "Low Toilet Coverage" || issueText === "Hospital Access Gap" || issueText === "Poor Wastewater Management" || issueText === "Anganwadi Gap") {
      return;
    }
    if (is3DMode && viewer) {
      drawAffectedHouse(lat, lng, issueText);
    }
    if (!is3DMode) {
      drawAffectedHouseOSM(lat, lng, issueText);
    }
  });

  console.log(`[${issueText}] ${coords.length} houses highlighted`);

  if (!coords.length) {
    return;
  }

  const focus = coords[0];
  const lng = Number(focus?.lng);
  const lat = Number(focus?.lat);
  if (!Number.isFinite(lng) || !Number.isFinite(lat)) {
    return;
  }

  if (mapMode.value === "2d" && osmMap) {
    osmMap.flyTo([lat, lng], 16, {
      animate: true,
      duration: 1
    });
    return;
  }

  if (mapMode.value === "3d") {
    focusCameraOnVillageBoundary3D();
    return;
  }

  if (viewer) {
    viewer.camera.flyTo({
      destination: Cesium.Cartesian3.fromDegrees(lng, lat, 1400),
      orientation: {
        heading: 0,
        pitch: Cesium.Math.toRadians(-90),
        roll: 0
      },
      duration: 1
    });
  }
}

async function renderIssueLayer() {
  if (!selectedIssue.value) {
    clearIssueLayer();
    clearSchemeLayer();
    toggleFacilityVisibility(true);
    renderFacilities(facilitiesData.value);
    renderFacilitiesOSM(facilitiesData.value);
    return;
  }

  clearSchemeLayer();
  toggleFacilityVisibility(false);
  clearIssueLayer();

  await nextTick();
  highlightIssue(selectedIssue.value);
  await loadAndRenderSolution(selectedIssue.value);
}

function issueColor(issue) {
  const colors = {
    "Low Toilet Coverage": Cesium.Color.RED,
    "Low Drinking Water Coverage": Cesium.Color.BLUE,
    "No Electricity Access": Cesium.Color.ORANGE,
    "Poor Wastewater Management": Cesium.Color.YELLOW,
    "Poor Road Connectivity": Cesium.Color.PURPLE,
    "Housing Infrastructure Need": Cesium.Color.CYAN
  };

  return colors[issue] || Cesium.Color.WHITE;
}

function clearFacilityShapes() {
  const viewer = viewerRef.value;
  if (!viewer) {
    return;
  }

  viewer.entities.values
    .filter((entity) => {
      const entityType = entity?.properties?.entityType?.getValue?.();
      return entity?.name === "facility" || entity?.name === "facility-marker" || entityType === "facility-shape" || entityType === "facility-marker" || entityType === "facility";
    })
    .forEach((entity) => viewer.entities.remove(entity));
}

const facilityIconCache = new Map();
const facilityEmojiCache = new Map();

function getCircularFacilityIcon(imagePath) {
  if (facilityIconCache.has(imagePath)) {
    return facilityIconCache.get(imagePath);
  }

  const iconPromise = new Promise((resolve) => {
    const img = new Image();

    img.onload = () => {
      const size = 512;
      const canvas = document.createElement("canvas");
      canvas.width = size;
      canvas.height = size;
      const ctx = canvas.getContext("2d");

      if (!ctx) {
        resolve(imagePath);
        return;
      }

      ctx.clearRect(0, 0, size, size);
      ctx.imageSmoothingEnabled = true;
      ctx.imageSmoothingQuality = "high";

      // Base circle to keep marker visible on satellite imagery.
      ctx.beginPath();
      ctx.arc(size / 2, size / 2, size / 2 - 4, 0, Math.PI * 2);
      ctx.closePath();
      ctx.fillStyle = "#ffffff";
      ctx.fill();
      ctx.lineWidth = 8;
      ctx.strokeStyle = "#8a8f98";
      ctx.stroke();

      ctx.beginPath();
      ctx.arc(size / 2, size / 2, size / 2 - 22, 0, Math.PI * 2);
      ctx.closePath();
      ctx.clip();

      const inset = 56;
      const drawSize = size - inset * 2;
      ctx.drawImage(img, inset, inset, drawSize, drawSize);
      resolve(canvas.toDataURL("image/png"));
    };

    img.onerror = () => resolve(imagePath);
    img.src = imagePath;
  });

  facilityIconCache.set(imagePath, iconPromise);
  return iconPromise;
}

function getEmojiIcon(emoji) {
  if (facilityEmojiCache.has(emoji)) {
    return facilityEmojiCache.get(emoji);
  }

  const iconPromise = new Promise((resolve) => {
    const size = 512;
    const canvas = document.createElement("canvas");
    canvas.width = size;
    canvas.height = size;
    const ctx = canvas.getContext("2d");

    if (!ctx) {
      resolve("");
      return;
    }

    ctx.clearRect(0, 0, size, size);
    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = "high";

    ctx.font = "380px 'Segoe UI Emoji', 'Apple Color Emoji', 'Noto Color Emoji', sans-serif";
    ctx.textAlign = "center";
    ctx.textBaseline = "middle";
    ctx.fillText(emoji, size / 2, size / 2 + 20);

    resolve(canvas.toDataURL("image/png"));
  });

  facilityEmojiCache.set(emoji, iconPromise);
  return iconPromise;
}

async function addFacilityMarker(f) {
  const viewer = viewerRef.value;
  if (!viewer) {
    return;
  }

  let markerEmoji = "";

  if (f.type === "school") {
    markerEmoji = "🏫";
  } else if (f.type === "hospital") {
    markerEmoji = "🏨";
  } else if (f.type === "water_tank") {
    markerEmoji = "💧";
  } else if (f.type === "mobile_tower") {
    markerEmoji = "📡";
  } else {
    return;
  }

  const position = Cesium.Cartesian3.fromDegrees(Number(f.lng), Number(f.lat));
  const emojiIconPath = await getEmojiIcon(markerEmoji);

  viewer.entities.add({
    name: "facility",
    position: position,
    billboard: {
      image: emojiIconPath,
      width: 34,
      height: 34,
      verticalOrigin: Cesium.VerticalOrigin.CENTER,
      horizontalOrigin: Cesium.HorizontalOrigin.CENTER,
      heightReference: Cesium.HeightReference.CLAMP_TO_GROUND,
      disableDepthTestDistance: Number.POSITIVE_INFINITY
    },
    label: {
      text: f.name,
      font: "11px sans-serif",
      fillColor: Cesium.Color.WHITE,
      outlineColor: Cesium.Color.BLACK,
      outlineWidth: 2,
      style: Cesium.LabelStyle.FILL_AND_OUTLINE,
      pixelOffset: new Cesium.Cartesian2(0, -35)
    }
  });
}

function renderFacilities(facilities) {
  const viewer = viewerRef.value;
  if (!viewer) {
    return;
  }

  clearFacilityShapes();

  if (!facilities) {
    return;
  }

  (Array.isArray(facilities) ? facilities : []).forEach((f) => {
    const lat = Number(f?.lat);
    const lng = Number(f?.lng);
    const type = String(f?.type || "").toLowerCase();

    if (!Number.isFinite(lat) || !Number.isFinite(lng) || !type) {
      return;
    }

    const facility = { lat, lng, type, name: f.name || "" };
    addFacilityMarker(facility);
  });

  renderFacilitiesOSM(facilities);
}

function addVillageMarker(village) {
  const viewer = viewerRef.value;
  if (!viewer || !village) return;

  // Remove previous marker if exists
  if (villageMarker) {
    viewer.entities.remove(villageMarker);
    villageMarker = null;
    hideVillageTooltip();
  }

  const villageName = String(village.village_name || village.label || village.name || "Village");
  const population = village.population || getVillagePopulation();

  villageMarker = viewer.entities.add({
    name: "village",
    position: Cesium.Cartesian3.fromDegrees(village.lng, village.lat),
    billboard: {
      image: "/marker-red.png",
      width: 38,
      height: 38,
      verticalOrigin: Cesium.VerticalOrigin.BOTTOM,
      horizontalOrigin: Cesium.HorizontalOrigin.CENTER,
      heightReference: Cesium.HeightReference.CLAMP_TO_GROUND,
      disableDepthTestDistance: Number.POSITIVE_INFINITY
    },
    label: {
      text: `${villageName}\nPopulation: ${population}`,
      font: "14px sans-serif",
      show: false,
      fillColor: Cesium.Color.BLACK,
      backgroundColor: Cesium.Color.WHITE,
      showBackground: true,
      pixelOffset: new Cesium.Cartesian2(0, -40)
    },
    properties: { entityType: "village" }
  });

  // Add hover popup logic
  if (!viewer.screenSpaceEventHandler) {
    viewer.screenSpaceEventHandler = new Cesium.ScreenSpaceEventHandler(viewer.scene.canvas);
  }
  viewer.screenSpaceEventHandler.setInputAction(function (movement) {
    const picked = viewer.scene.pick(movement.endPosition);
    if (picked && picked.id === villageMarker) {
      villageMarker.label.show = true;
      showVillageTooltip(villageName, population, movement.endPosition);
    } else {
      villageMarker.label.show = false;
      hideVillageTooltip();
    }
  }, Cesium.ScreenSpaceEventType.MOUSE_MOVE);
}

function renderSceneData() {
  const viewer = viewerRef.value;
  if (viewer) {
    viewer.entities.removeAll();
  }

  clearVillageBoundary();
  clearOSMIssueMarkers();
  clearOSMFacilityMarkers();
  clearOSMVillageMarker();
  hideVillageTooltip();

  if (!isVillageApplied.value || !selectedVillage.value) {
    clearSchemeLayer();
    toggleFacilityVisibility(true);
    return;
  }

  renderVillageBoundary(selectedVillage.value);
  addVillageMarker(selectedVillage.value);
  addVillageMarkerOSM(selectedVillage.value);

  if (selectedIssue.value) {
    highlightIssue(selectedIssue.value);
  } else {
    renderFacilities(facilitiesData.value);
    renderFacilitiesOSM(facilitiesData.value);
  }

  renderSchemeLayer();
}

function flyToVillage() {
  const viewer = viewerRef.value;
  if (!selectedVillage.value) {
    return;
  }

  if (mapMode.value === "2d" && osmMap) {
    osmMap.flyTo([selectedVillage.value.lat, selectedVillage.value.lng], 16, {
      animate: true,
      duration: 1.2
    });
    return;
  }

  if (!viewer) {
    return;
  }

  viewer.camera.flyTo({
    destination: Cesium.Cartesian3.fromDegrees(
      selectedVillage.value.lng,
      selectedVillage.value.lat,
      1800
    ),
    orientation: {
      heading: 0,
      pitch: Cesium.Math.toRadians(-90),
      roll: 0
    },
    duration: 1.2
  });
}

function flyToMaharashtra() {
  const viewer = viewerRef.value;
  if (mapMode.value === "2d" && osmMap) {
    osmMap.flyTo([MAHARASHTRA_VIEW.lat, MAHARASHTRA_VIEW.lng], 7, {
      animate: true,
      duration: 1.4
    });
    return;
  }

  if (!viewer) {
    return;
  }

  viewer.camera.flyTo({
    destination: Cesium.Cartesian3.fromDegrees(
      MAHARASHTRA_VIEW.lng,
      MAHARASHTRA_VIEW.lat,
      MAHARASHTRA_VIEW.height
    ),
    orientation: {
      heading: Cesium.Math.toRadians(0),
      pitch: Cesium.Math.toRadians(-70),
      roll: 0
    },
    duration: 1.6
  });
}

function selectIssue(issue) {
  if (!isVillageApplied.value) {
    return;
  }
  selectedIssue.value = issue;
  selectedScheme.value = null;
}

function handleBackNavigation() {
  if (selectedScheme.value) {
    selectedScheme.value = null;
    clearSchemeLayer();
    toggleFacilityVisibility(true);
    renderFacilities(facilitiesData.value);
    renderFacilitiesOSM(facilitiesData.value);
    return;
  }

  if (selectedIssue.value) {
    selectedIssue.value = null;
    clearIssueLayer();
    clearSolutionLayers();
    toggleFacilityVisibility(true);
    renderFacilities(facilitiesData.value);
    renderFacilitiesOSM(facilitiesData.value);
    return;
  }

  if (mapMode.value === "3d") {
    switchMap("2d");
  }
}

async function fetchSchemeCoverage(village) {
  const villageName = String(village?.label || village || "")
    .split(" (")[0]
    .trim();
  if (!villageName) {
    schemeCoverage.value = [];
    return;
  }

  try {
    const response = await fetch(`http://localhost:8080/api/scheme-coverage?village=${encodeURIComponent(villageName)}`);
    const payload = await response.json();
    const schemes = Array.isArray(payload?.schemes) ? payload.schemes : [];
    schemeCoverage.value = JSON.parse(JSON.stringify(schemes));
  } catch (error) {
    console.error("Failed to fetch scheme coverage:", error);
    schemeCoverage.value = [];
  }
}

async function fetchSchemeStatus(village) {
  const villageName = String(village?.label || village || "")
    .split(" (")[0]
    .trim();
  if (!villageName) {
    schemeStatusDetails.value = [];
    return;
  }

  try {
    const response = await fetch(`http://localhost:8080/api/scheme-status?village=${encodeURIComponent(villageName)}`);
    const payload = await response.json();
    const schemes = Array.isArray(payload?.schemes) ? payload.schemes : [];
    schemeStatusDetails.value = JSON.parse(JSON.stringify(schemes));
  } catch (error) {
    console.error("Failed to fetch scheme status:", error);
    schemeStatusDetails.value = [];
  }
}

function ensureSchemeDashboardDataLoaded() {
  if (!selectedVillage.value) {
    return;
  }

  if (!schemeCoverage.value.length && !isSchemeCoverageLoading) {
    isSchemeCoverageLoading = true;
    fetchSchemeCoverage(selectedVillage.value)
      .finally(() => {
        isSchemeCoverageLoading = false;
      });
  }

  if (!schemeStatusDetails.value.length && !isSchemeStatusLoading) {
    isSchemeStatusLoading = true;
    fetchSchemeStatus(selectedVillage.value)
      .finally(() => {
        isSchemeStatusLoading = false;
      });
  }
}

async function fetchHouses(village) {
  const villageName = String(village?.label || village || "")
    .split(" (")[0]
    .trim();
  if (!villageName) {
    allHouses.value = [];
    allSurveyData.value = [];
    return;
  }

  console.log(`[fetchHouses] Fetching for village: ${villageName}`);
  try {
    const response = await fetch(`http://localhost:8080/api/houses?village=${encodeURIComponent(villageName)}`);
    const payload = await response.json();
    const houses = Array.isArray(payload?.houses) ? payload.houses : [];

    console.log(`[fetchHouses] API returned ${houses.length} houses`);

    // Separate survey fields (eligibility) from house fields (coordinates)
    const surveyData = houses.map((h) => ({
      house_id: Number(h?.house_id ?? h?.HouseID),
      village_id: Number(h?.village_id ?? h?.VillageID),
      soakpit: Number(h?.soakpit ?? h?.Soakpit),
      drainage: Number(h?.drainage ?? h?.Drainage),
      toilet: Number(h?.toilet ?? h?.Toilet),
      tap_water: Number(h?.tap_water ?? h?.TapWater),
      electricity: Number(h?.electricity ?? h?.Electricity),
      kutcha_house: Number(h?.kutcha_house ?? h?.KutchaHouse),
      pmay_needed: Number(h?.pmay_needed ?? h?.PmayNeeded)
    }));

    const houseCoords = houses.map((h) => ({
      house_id: Number(h?.house_id ?? h?.HouseID),
      lat: Number(h?.lat ?? h?.Lat),
      lng: Number(h?.lng ?? h?.Lng)
    }));

    allSurveyData.value = JSON.parse(JSON.stringify(surveyData));
    allHouses.value = JSON.parse(JSON.stringify(houseCoords));
    
    console.log(`[fetchHouses] ✓ Loaded: surveyData=${surveyData.length}, houseCoords=${houseCoords.length}`);

    if (selectedScheme.value && isVillageApplied.value) {
      void scheduleSchemeLayerRender();
    }
  } catch (error) {
    console.error("Failed to fetch house data:", error);
    allHouses.value = [];
    allSurveyData.value = [];
  }
}

async function applyFilters() {
  if (!canApply.value) {
    return;
  }

  try {
    const villageName = selectedVillage.value?.label?.split(" (")[0] || "";
    const response = await fetch(`http://localhost:8080/areas?village=${encodeURIComponent(villageName)}`);
    const payload = await response.json();
    allAreas.value = Array.isArray(payload?.areas) ? payload.areas : [];
    issueLocations.value = payload?.issue_locations || {};
    issueCounts.value = payload?.issue_counts || {};
    issueSummaries.value = Array.isArray(payload?.issues) ? payload.issues : [];
    facilitiesData.value = Array.isArray(payload?.facilities) ? payload.facilities : [];
    await fetchHouses(selectedVillage.value);
    await fetchSchemeCoverage(villageName);
    await fetchSchemeStatus(selectedVillage.value);
  } catch (error) {
    console.error("Failed to fetch village data:", error);
    allAreas.value = [];
    issueLocations.value = {};
    issueCounts.value = {};
    issueSummaries.value = [];
    facilitiesData.value = [];
    schemeCoverage.value = [];
    schemeStatusDetails.value = [];
    allHouses.value = [];
    allSurveyData.value = [];
  }

  selectedIssue.value = null;
  selectedScheme.value = null;
  selectedArea.value = null;
  currentSolution.value = null;
  if (viewerRef.value) {
    viewerRef.value.entities.removeAll();
  }
  clearVillageBoundary();
  clearOSMIssueMarkers();
  clearOSMFacilityMarkers();
  clearOSMVillageMarker();
  clearSolutionLayers();
  isVillageApplied.value = true;
  flyToVillage();
  renderSceneData();
  renderFacilities(facilitiesData.value);
  renderFacilitiesOSM(facilitiesData.value);
  renderSchemeLayer();
}

function onDistrictChange() {
  isVillageApplied.value = false;
  selectedIssue.value = null;
  selectedScheme.value = null;
  schemeCoverage.value = [];
  schemeStatusDetails.value = [];
  allHouses.value = [];
  allSurveyData.value = [];
  selectedArea.value = null;
  selectedTalukaKey.value = "";
  selectedGpKey.value = "";
  selectedVillageKey.value = "";
  clearVillageBoundary();
}

function onTalukaChange() {
  isVillageApplied.value = false;
  selectedIssue.value = null;
  selectedScheme.value = null;
  schemeCoverage.value = [];
  schemeStatusDetails.value = [];
  allHouses.value = [];
  allSurveyData.value = [];
  selectedArea.value = null;
  selectedGpKey.value = "";
  selectedVillageKey.value = "";
  clearVillageBoundary();
}

function onGpChange() {
  isVillageApplied.value = false;
  selectedIssue.value = null;
  selectedScheme.value = null;
  schemeCoverage.value = [];
  schemeStatusDetails.value = [];
  allHouses.value = [];
  allSurveyData.value = [];
  selectedArea.value = null;
  selectedVillageKey.value = "";
  clearVillageBoundary();
}

function resetView() {
  selectedIssue.value = null;
  selectedScheme.value = null;
  selectedArea.value = null;
  currentSolution.value = null;
  hideVillageTooltip();

  if (viewerRef.value) {
    viewerRef.value.entities.removeAll();
  }
  clearVillageBoundary();
  clearOSMIssueMarkers();
  clearOSMFacilityMarkers();
  clearOSMVillageMarker();
  clearIssueLayer();
  clearSolutionLayers();
  clearSchemeLayer();
  toggleFacilityVisibility(true);

  isVillageApplied.value = false;
  selectedVillageKey.value = "";
  clearVillageMarkers();
  clearVillageBoundary();
  void (async () => {
    await nextTick();
    await renderStateBoundary();
    forceMaharashtraTopView();
  })();
}

async function downloadVillageReport() {
  try {
    // Clone reactive data safely to avoid DataCloneError
    const village = JSON.parse(JSON.stringify(villageSummary.value || {}));
    const coverageData = JSON.parse(JSON.stringify(schemeCoverage.value || []));
    const statusData = JSON.parse(JSON.stringify(schemeStatusDetails.value || []));
    const mergedSchemes = coverageData.map((c) => {
      const status = statusData.find(
        (s) => String(s?.scheme_id || "").trim().toLowerCase() === String(c?.id || "").trim().toLowerCase()
      );

      const eligible = Number(c?.eligible || 0);
      const benefited = Number(status?.benefited || 0);

      return {
        name: String(c?.name || c?.label || c?.id || "Unknown Scheme"),
        eligible,
        applied: Number(status?.applied || 0),
        approved: Number(status?.approved || 0),
        rejected: Number(status?.rejected || 0),
        benefited,
        gap: Math.max(0, eligible - benefited),
        coverage: eligible > 0 ? Math.round((benefited / eligible) * 100) : 0
      };
    });
    const issues = JSON.parse(JSON.stringify(issueSummaries.value || []));
    const facilitiesRaw = JSON.parse(JSON.stringify(facilityCounts.value || {}));

    console.log("[downloadVillageReport] Starting PDF generation...");

    // Create PDF
    const doc = new jsPDF("p", "mm", "a4");
    let y = 15;

    // === TITLE (centered) ===
    doc.setFontSize(18);
    doc.setTextColor(30, 60, 100);
    doc.text("Village Development Report", 105, y, { align: "center" });
    y += 12;

    // === BASIC INFO (horizontal layout) ===
    doc.setFontSize(11);
    doc.setTextColor(60, 60, 60);
    const villageName = village.name || "Village";
    const totalHouses = village.totalHouses ?? village.total_houses ?? 0;
    const population = village.population || 0;
    const developmentScoreJson = JSON.parse(JSON.stringify(developmentScore.value));
    const developmentLevelJson = JSON.parse(JSON.stringify(developmentLevel.value));
    const today = new Date();
    const reportDate = today.getDate().toString().padStart(2, "0") + "/" +
      (today.getMonth() + 1).toString().padStart(2, "0") + "/" +
      today.getFullYear();
    const district = selectedDistrict.value?.label || village.district || "";
    const state = village.state || "Maharashtra";

    doc.text(`Village Name: ${villageName}`, 15, y);
    doc.text(`District: ${district}`, 100, y);
    y += 6;
    doc.text(`State: ${state}`, 15, y);
    doc.text(`Report Date: ${reportDate}`, 100, y);
    y += 6;
    doc.text(`Population: ${population}`, 15, y);
    doc.text(`Total Houses: ${totalHouses}`, 100, y);
    y += 12;

    doc.text(`Development Score: ${developmentScoreJson}`, 15, y);
    doc.text(`Development Level: ${developmentLevelJson}`, 100, y);
    y += 12;

    // === FACILITIES (table row) ===
    doc.setFontSize(13);
    doc.setTextColor(40, 40, 40);
    doc.text("Facilities Available", 15, y);
    autoTable(doc, {
      startY: y + 2,
      head: [["School", "Anganwadi", "Hospital", "Water Tank", "Mobile Tower"]],
      body: [[
        Number(facilitiesRaw.school || 0),
        Number(facilitiesRaw.anganwadi || 0),
        Number(facilitiesRaw.hospital || 0),
        Number(facilitiesRaw.waterTank ?? facilitiesRaw.water_tank ?? 0),
        Number(facilitiesRaw.mobileTower ?? facilitiesRaw.mobile_tower ?? 0)
      ]],
      theme: "grid",
      styles: { fontSize: 10 }
    });
    y = doc.lastAutoTable.finalY + 10;

    // === KEY ISSUES SUMMARY (table) ===
    doc.setFontSize(13);
    doc.setTextColor(40, 40, 40);
    doc.text("Key Issues Summary", 15, y);

    autoTable(doc, {
      startY: y + 3,
      head: [["Issue", "Houses Affected"]],
      body: (Array.isArray(issues) && issues.length > 0)
        ? issues.map((issueItem) => {
            const issueName = String(issueItem.issue ?? issueItem.issue_name ?? issueItem.name ?? "Unknown Issue").trim();
            const count = Number(issueItem.count ?? issueItem.households ?? issueItem.affected_houses ?? 0);
            return [issueName || "Unknown Issue", count];
          })
        : [["No issues reported", 0]],
      theme: "grid",
      styles: { fontSize: 10 }
    });
    y = doc.lastAutoTable.finalY + 10;

    // === SCHEME ELIGIBILITY OVERVIEW (table) ===
    doc.setFontSize(13);
    doc.setTextColor(40, 40, 40);
    doc.text("Scheme Eligibility Overview", 15, y);

    autoTable(doc, {
      startY: y + 3,
      head: [["Scheme", "Eligible", "Applied", "Approved", "Benefited", "Gap"]],
      body: mergedSchemes.map((s) => [
        String(s.name),
        Number(s.eligible || 0),
        Number(s.applied || 0),
        Number(s.approved || 0),
        Number(s.benefited || 0),
        Number(s.gap || 0)
      ]),
      theme: "grid",
      styles: { fontSize: 9 }
    });
    y = doc.lastAutoTable.finalY + 10;

    // === SCHEME COVERAGE OVERVIEW (table) ===
    doc.setFontSize(13);
    doc.setTextColor(40, 40, 40);
    doc.text("Scheme Coverage Overview", 15, y);

    autoTable(doc, {
      startY: y + 3,
      head: [["Scheme", "Coverage %"]],
      body: mergedSchemes.map((s) => [String(s.name), `${Number(s.coverage || 0)}%`]),
      theme: "grid",
      styles: { fontSize: 10 }
    });
    y = doc.lastAutoTable.finalY + 10;

    // === MAP SNAPSHOT (optional) ===
    const previousMode = mapMode.value;
    try {
      if (previousMode === "3d") {
        mapMode.value = "2d";
        await nextTick();
        await new Promise((resolve) => setTimeout(resolve, 500));
      }

      await nextTick();
      await new Promise((resolve) => setTimeout(resolve, 700));

      const mapElement = document.querySelector("#osmContainer") || document.querySelector(".leaflet-container");
      if (mapElement) {
        console.log("[downloadVillageReport] Capturing map snapshot...");
        doc.addPage();
        doc.setFontSize(14);
        doc.setTextColor(40, 40, 40);
        doc.text("Village Map Overview", 15, 20);

        const canvas = await html2canvas(mapElement, {
          allowTaint: true,
          useCORS: true,
          backgroundColor: "#ffffff",
          scale: 1
        });
        const imgData = canvas.toDataURL("image/png");
        const imgWidth = 180;
        const imgHeight = (canvas.height * imgWidth) / canvas.width;
        doc.addImage(imgData, "PNG", 15, 30, imgWidth, Math.min(imgHeight, 240));
      }

      if (previousMode !== mapMode.value) {
        mapMode.value = previousMode;
        await nextTick();
      }
    } catch (mapError) {
      console.warn("[downloadVillageReport] Map capture skipped:", mapError);
    } finally {
      if (mapMode.value !== previousMode) {
        mapMode.value = previousMode;
        await nextTick();
      }
    }

    // === SAVE PDF ===
    const filename = `${villageName}_Village_Report.pdf`;
    doc.save(filename);
    console.log(`[downloadVillageReport] PDF saved as: ${filename}`);
  } catch (error) {
    console.error("[downloadVillageReport] Error generating PDF:", error);
    alert("Error generating report. Please check console for details.");
  }
}

onMounted(async () => {
  initializeTheme();

  const viewer = new Cesium.Viewer("cesiumContainer", {
    animation: false,
    timeline: false,
    baseLayerPicker: false,
    sceneModePicker: false,
    navigationHelpButton: false,
    homeButton: false,
    geocoder: false,
    showRenderLoopErrors: false,
    terrain: Cesium.Terrain.fromWorldTerrain()
  });

  viewerRef.value = viewer;
  cesiumViewer = viewer;
  is3DReady.value = true;
  console.log("[onMounted] 3D viewer initialized - is3DReady set to true");
  
  // Add Cesium error handling
  Cesium.Ion.defaultAccessToken = Cesium.Ion.defaultAccessToken || "";
  viewer.scene.renderError.addEventListener((error) => {
    if (isDataCloneError(error)) {
      console.warn("Cesium DataCloneError recovered:", error);
      recoverCesiumRenderFromCloneError(error);
      viewer.useDefaultRenderLoop = true;
      if (viewer.scene) {
        viewer.scene.requestRender();
      }
      return;
    }
    console.error("Cesium render error:", error);
    viewer.useDefaultRenderLoop = true;
    if (viewer.scene) {
      viewer.scene.requestRender();
    }
  });
  
  // Prevent DataCloneError from stopping render loop on global errors.
  window.addEventListener("error", (event) => {
    if (isDataCloneError(event?.error || event?.message)) {
      console.warn("DataCloneError caught:", event);
      recoverCesiumRenderFromCloneError(event?.error || event?.message);
      event.preventDefault();
    }
  });

  window.addEventListener("unhandledrejection", (event) => {
    const reason = event?.reason;
    if (isDataCloneError(reason)) {
      console.warn("DataCloneError promise rejection caught:", reason);
      recoverCesiumRenderFromCloneError(reason);
      event.preventDefault();
    }
  });
  
  viewer.shadows = true;
  viewer.scene.globe.enableLighting = true;

  const cameraController = viewer.scene.screenSpaceCameraController;
  cameraController.enableRotate = true;
  cameraController.enableTranslate = true;
  cameraController.enableTilt = true;
  cameraController.enableZoom = true;
  cameraController.enableLook = true;
  cameraController.translateEventTypes = [
    Cesium.CameraEventType.LEFT_DRAG,
    Cesium.CameraEventType.PINCH,
    Cesium.CameraEventType.RIGHT_DRAG
  ];
  cameraController.zoomEventTypes = [
    Cesium.CameraEventType.WHEEL,
    Cesium.CameraEventType.PINCH
  ];
  cameraController.tiltEventTypes = [
    Cesium.CameraEventType.RIGHT_DRAG,
    Cesium.CameraEventType.PINCH
  ];
  cameraController.inertiaSpin = 0.9;
  cameraController.inertiaTranslate = 0.9;
  cameraController.inertiaZoom = 0.8;
  cameraController.minimumZoomDistance = 150;
  cameraController.maximumZoomDistance = 5000;

  viewer.imageryLayers.removeAll();
  const arcGisProvider = await Cesium.ArcGisMapServerImageryProvider.fromUrl(
    "https://services.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer"
  );
  viewer.imageryLayers.addImageryProvider(arcGisProvider);

  initOSM();
  switchMap("3d");

  setTimeout(() => {
    if (!isVillageApplied.value) {
      forceMaharashtraTopView();
    }
  }, 300);

  setTimeout(() => {
    void renderStateBoundary();
  }, 500);

  const response = await fetch("http://localhost:8080/areas");
  const payload = await response.json();
  allAreas.value = Array.isArray(payload?.areas) ? payload.areas : [];
  issueLocations.value = payload?.issue_locations || {};
  issueCounts.value = payload?.issue_counts || {};
  issueSummaries.value = Array.isArray(payload?.issues) ? payload.issues : [];
  facilitiesData.value = Array.isArray(payload?.facilities) ? payload.facilities : [];

  renderSceneData();

  const handler = new Cesium.ScreenSpaceEventHandler(viewer.scene.canvas);
  handler.setInputAction((click) => {
    const picked = viewer.scene.pick(click.position);
    if (!picked?.id?.properties) {
      return;
    }

    const areaData = picked.id.properties.getValue(Cesium.JulianDate.now());
    if (areaData?.entityType === "box") {
      selectedArea.value = areaData;
    }
  }, Cesium.ScreenSpaceEventType.LEFT_CLICK);
});

// Solution Layer Functions
async function loadAndRenderSolution(issue) {
  try {
    const isElectricityIssue = issue === "No Electricity Access";
    const isWaterIssue = issue === "Low Drinking Water Coverage";
    const isToiletIssue = issue === "Low Toilet Coverage";
    const isHospitalIssue = issue === "Hospital Access Gap";
    const isWastewaterIssue = issue === "Poor Wastewater Management";
    const isAnganwadiIssue = issue === "Anganwadi Gap";
    if (!isElectricityIssue && !isWaterIssue && !isToiletIssue && !isHospitalIssue && !isWastewaterIssue && !isAnganwadiIssue) {
      clearSolutionLayers();
      currentSolution.value = null;
      return;
    }

    clearSolutionLayers();
    const villageName = selectedVillage.value?.label?.split(" (")[0] || "";
    const response = await fetch(
      `http://localhost:8080/solution?issue=${encodeURIComponent(issue)}&village=${encodeURIComponent(villageName)}`
    );
    const solution = await response.json();
    // Deep clone to ensure all references are plain serializable objects
    const deepClonedSolution = JSON.parse(JSON.stringify(toRaw(solution || {})));
    const safeSolution = sanitizeSolutionPayload(deepClonedSolution);
    currentSolution.value = safeSolution;

    const safeHouses = sanitizeHouses(safeSolution.houses);
    const solutionHouses = safeHouses.map((house) => ({ lat: house.lat, lng: house.lng }));

    if (mapMode.value === "3d") {
      try {
        clearLegacyHouseMarkers3D();
        if (isElectricityIssue) {
          try {
            safeRenderElectricitySolution3D({
              ...safeSolution,
              houses: safeHouses
            });
            focusCameraOnVillageBoundary3D();
          } catch (electricityError) {
            console.error("Electricity render error:", electricityError);
          }
        }
        if (isWaterIssue) {
          try {
            safeRenderWaterSolution3D(safeSolution);
            focusCameraOnVillageBoundary3D();
          } catch (waterError) {
            console.error("Water render error:", waterError);
          }
        }
        if (isToiletIssue) {
          try {
            safeRenderToiletSolution3D(safeSolution);
            focusCameraOnVillageBoundary3D();
          } catch (toiletError) {
            console.error("Toilet render error:", toiletError);
          }
        }
        if (isHospitalIssue) {
          try {
            safeRenderHospitalSolution3D(safeSolution);
            focusCameraOnVillageBoundary3D();
          } catch (hospitalError) {
            console.error("Hospital render error:", hospitalError);
          }
        }
        if (isWastewaterIssue) {
          try {
            safeRenderWastewaterSolution3D(safeSolution);
            focusCameraOnVillageBoundary3D();
          } catch (wastewaterError) {
            console.error("Wastewater render error:", wastewaterError);
          }
        }
        if (isAnganwadiIssue) {
          try {
            safeRenderAnganwadiSolution3D(safeSolution);
            focusCameraOnVillageBoundary3D();
          } catch (anganwadiError) {
            console.error("Anganwadi render error:", anganwadiError);
          }
        }
      } catch (generalError) {
        console.error("General 3D render error:", generalError);
      }
    }
    if (mapMode.value === "2d") {
      try {
        if (isElectricityIssue) {
          renderElectricitySolution2D(safeSolution);
        }
        if (isWaterIssue) {
          console.log("Water Solution 2D:", safeSolution);
          renderWaterSolution2D(safeSolution);
        }
        if (isToiletIssue) {
          renderToiletSolution2D(safeSolution);
        }
        if (isHospitalIssue) {
          renderHospitalSolution2D(safeSolution);
        }
        if (isWastewaterIssue) {
          renderWastewaterSolution2D(safeSolution);
        }
        if (isAnganwadiIssue) {
          renderAnganwadiSolution2D(safeSolution);
        }
      } catch (error2d) {
        console.error("2D render error:", error2d);
      }
    }
  } catch (error) {
    console.error("Failed to load solution:", error);
    currentSolution.value = null;
  }
}

function renderElectricitySolution3D(solution) {
  if (!cesiumViewer || !solution) {
    return;
  }

  cesiumViewer.entities.values
    .filter((entity) => {
      const entityId = String(entity?.id || "").toLowerCase();
      return entityId.includes("marker") || entityId.includes("point") || entityId.includes("billboard");
    })
    .forEach((entity) => cesiumViewer.entities.remove(entity));

  clearLegacyHouseMarkers3D();

  cesiumViewer.entities.values
    .filter((entity) => {
      const entityName = String(entity?.name || "").toLowerCase();
      return entityName.includes("pole-marker") || entityName.includes("pole-dot");
    })
    .forEach((entity) => cesiumViewer.entities.remove(entity));

  const safeHouses = sanitizeHouses(solution.houses);
  const details = sanitizeElectricityDetails(solution.electricity_details);
  if (!details.length && !safeHouses.length) {
    return;
  }

  if (!cesiumSolutionLayer) {
    cesiumSolutionLayer = [];
  }

  const addElectricityHouse3D = (house) => {
    const safeLat = Number(house?.lat);
    const safeLng = Number(house?.lng);
    const houseId = house?.house_id;
    const electricityValue = Number(house?.electricity);
    const wallHeight = 9;
    const houseSize = 14;
    const roofHeight = 2;
    if (!Number.isFinite(safeLat) || !Number.isFinite(safeLng)) {
      return;
    }

    const roofColor = electricityValue === 1
      ? Cesium.Color.fromCssColorString("#2ecc71")
      : Cesium.Color.fromCssColorString("#e74c3c");

    const wallEntity = cesiumViewer.entities.add({
      id: `house-wall-${houseId}`,
      name: "electricity-house-wall",
      position: Cesium.Cartesian3.fromDegrees(safeLng, safeLat, wallHeight / 2),
      box: {
        dimensions: new Cesium.Cartesian3(houseSize, houseSize, wallHeight),
        material: Cesium.Color.fromCssColorString("#f1c27d"),
        outline: false
      }
    });
    cesiumSolutionLayer.push(wallEntity.id);

    const roofEntity = cesiumViewer.entities.add({
      id: `house-roof-${houseId}`,
      name: "electricity-house-roof",
      position: Cesium.Cartesian3.fromDegrees(safeLng, safeLat, wallHeight + roofHeight / 2),
      box: {
        dimensions: new Cesium.Cartesian3(houseSize + 2, houseSize + 2, roofHeight),
        material: roofColor
      }
    });
    cesiumSolutionLayer.push(roofEntity.id);
  };

  safeHouses.forEach((house) => {
    addElectricityHouse3D(house);
  });

  const poleHeight = 18;

  details.forEach((item) => {

    const pathFlat = toDegreesArray(item.connection_path);
    if (pathFlat.length >= 4) {
      try {
        const lineEntity = cesiumViewer.entities.add({
          name: "electricity-solution-line",
          polyline: {
            positions: Cesium.Cartesian3.fromDegreesArray(pathFlat),
            width: 2,
            material: Cesium.Color.YELLOW,
            arcType: Cesium.ArcType.NONE,
            clampToGround: false
          }
        });
        cesiumSolutionLayer.push(lineEntity.id);
      } catch (lineError) {
        console.warn("Skipped invalid electricity path:", lineError);
      }
    }

    const polesFlat = toDegreesArray(item.pole_coordinates);
    for (let i = 0; i + 1 < polesFlat.length; i += 2) {
      const lng = Number(polesFlat[i]);
      const lat = Number(polesFlat[i + 1]);
      if (!Number.isFinite(lat) || !Number.isFinite(lng)) {
        continue;
      }

      const poleDegreesHeights = [lng, lat, 0, lng, lat, poleHeight];

      const poleEntity = cesiumViewer.entities.add({
        name: "electricity-pole-3d",
        polyline: {
          positions: Cesium.Cartesian3.fromDegreesArrayHeights(poleDegreesHeights),
          width: 4,
          material: Cesium.Color.BLACK,
          arcType: Cesium.ArcType.NONE,
          clampToGround: false
        }
      });
      cesiumSolutionLayer.push(poleEntity.id);

      const poleTopPosition = safePolePosition(lng, lat, poleHeight);
      if (poleTopPosition) {
        const poleTopEntity = cesiumViewer.entities.add({
          name: "electricity-pole-top",
          position: poleTopPosition,
          point: {
            pixelSize: 8,
            color: Cesium.Color.BLACK,
            disableDepthTestDistance: Number.POSITIVE_INFINITY
          }
        });
        cesiumSolutionLayer.push(poleTopEntity.id);
      }
    }
  });
}

function safeRenderElectricitySolution3D(solution) {
  try {
    const cleanSolution = JSON.parse(JSON.stringify(toRaw(solution || {})));
    renderElectricitySolution3D(cleanSolution);
  } catch (err) {
    console.warn("Cesium safe render prevented crash", err);
  }
}

function renderWaterSolution3D(solution) {
  if (!cesiumViewer || !solution) {
    return;
  }

  const waterDetails = sanitizeWaterDetails(solution.water_details);
  const waterSources = sanitizeWaterSources(solution.water_sources);
  const availableWaterHouses = normalizePoints(solution.water_available_houses);
  const affectedWaterHouses = normalizePoints(solution.affected_houses);
  const allWaterHouses = normalizePoints([...availableWaterHouses, ...affectedWaterHouses]);

  // Skip default/available markers for houses already marked as affected to avoid duplicates.
  const affectedHouseKeys = new Set(
    affectedWaterHouses.map((house) => `${Number(house.lat).toFixed(6)},${Number(house.lng).toFixed(6)}`)
  );
  const filteredAvailableWaterHouses = availableWaterHouses.filter((house) => {
    const key = `${Number(house.lat).toFixed(6)},${Number(house.lng).toFixed(6)}`;
    return !affectedHouseKeys.has(key);
  });

  if (!waterDetails.length && !waterSources.length && !availableWaterHouses.length && !affectedWaterHouses.length) {
    return;
  }

  if (!cesiumSolutionLayer) {
    cesiumSolutionLayer = [];
  }

  const addWaterHouse3D = (lng, lat, roofColor, idPrefix) => {
    if (!Number.isFinite(Number(lat)) || !Number.isFinite(Number(lng))) {
      return;
    }

    const wallHeight = 9;
    const houseSize = 14;
    const roofHeight = 2;

    const wallEntity = cesiumViewer.entities.add({
      name: "water-house-wall",
      id: `${idPrefix}-wall-${lng}-${lat}`,
      position: Cesium.Cartesian3.fromDegrees(Number(lng), Number(lat), wallHeight / 2),
      box: {
        dimensions: new Cesium.Cartesian3(houseSize, houseSize, wallHeight),
        material: Cesium.Color.fromCssColorString("#f1c27d"),
        outline: false
      }
    });
    cesiumSolutionLayer.push(wallEntity.id);

    const roofEntity = cesiumViewer.entities.add({
      name: "water-house-roof",
      id: `${idPrefix}-roof-${lng}-${lat}`,
      position: Cesium.Cartesian3.fromDegrees(Number(lng), Number(lat), wallHeight + roofHeight / 2),
      box: {
        dimensions: new Cesium.Cartesian3(houseSize + 2, houseSize + 2, roofHeight),
        material: roofColor
      }
    });
    cesiumSolutionLayer.push(roofEntity.id);
  };

  filteredAvailableWaterHouses.forEach((house, index) => {
    addWaterHouse3D(house.lng, house.lat, Cesium.Color.fromCssColorString("#2f79b5"), `water-available-${index}`);
  });

  affectedWaterHouses.forEach((house, index) => {
    addWaterHouse3D(house.lng, house.lat, Cesium.Color.fromCssColorString("#f08a24"), `water-affected-${index}`);
  });

  waterSources.forEach((source, index) => {
    if (isPointNearAny(source, allWaterHouses, 5)) {
      return;
    }

    const sourceColor = source.type === "water_tank"
      ? Cesium.Color.fromCssColorString("#0b3d91")
      : Cesium.Color.fromCssColorString("#1f77ff");

    const sourceEntity = cesiumViewer.entities.add({
      name: "water-source-marker",
      id: `water-source-${index}`,
      position: Cesium.Cartesian3.fromDegrees(source.lng, source.lat, 2),
      point: {
        pixelSize: source.type === "water_tank" ? 11 : 8,
        color: sourceColor,
        outlineColor: Cesium.Color.WHITE,
        outlineWidth: 1,
        disableDepthTestDistance: Number.POSITIVE_INFINITY
      }
    });
    cesiumSolutionLayer.push(sourceEntity.id);
  });

  waterDetails.forEach((detail, index) => {
    const mainPath = normalizePoints(detail.main_pipeline_path);
    const branchPath = normalizePoints(detail.branch_path);
    const housePath = normalizePoints(detail.house_path);
    const fallbackPath = normalizePoints(detail.connection_path);

    const segments = [];
    if (mainPath.length >= 2) segments.push({ path: mainPath, width: 4, key: "main" });
    if (branchPath.length >= 2) segments.push({ path: branchPath, width: 2, key: "branch" });
    if (housePath.length >= 2) segments.push({ path: housePath, width: 1, key: "house" });
    if (!segments.length && fallbackPath.length >= 2) {
      segments.push({ path: fallbackPath, width: 3, key: "legacy" });
    }

    segments.forEach((segment, segIndex) => {
      const pathFlat = toDegreesArray(segment.path);
      if (pathFlat.length < 4) {
        return;
      }

      try {
        const lineEntity = cesiumViewer.entities.add({
          name: "water-pipeline-line",
          id: `water-line-${index}-${segment.key}-${segIndex}`,
          polyline: {
            positions: Cesium.Cartesian3.fromDegreesArray(pathFlat),
            width: segment.width,
            material: Cesium.Color.CYAN,
            arcType: Cesium.ArcType.NONE,
            clampToGround: false
          }
        });
        cesiumSolutionLayer.push(lineEntity.id);
      } catch (lineError) {
        console.warn("Skipped invalid water pipeline segment:", lineError);
      }
    });
  });
}

function safeRenderWaterSolution3D(solution) {
  try {
    const cleanSolution = JSON.parse(JSON.stringify(toRaw(solution || {})));
    renderWaterSolution3D(cleanSolution);
  } catch (err) {
    console.warn("Cesium safe water render prevented crash", err);
  }
}

function renderToiletSolution3D(solution) {
  if (!cesiumViewer || !solution) {
    return;
  }

  const toiletDetails = sanitizeToiletDetails(solution.toilet_details);
  const availableToiletHouses = normalizePoints(solution.toilet_available_houses);
  const affectedToiletHouses = normalizePoints(solution.affected_houses);

  if (!toiletDetails.length && !availableToiletHouses.length && !affectedToiletHouses.length) {
    return;
  }

  if (!cesiumSolutionLayer) {
    cesiumSolutionLayer = [];
  }

  const addToiletHouse3D = (lng, lat, roofColor, idPrefix) => {
    if (!Number.isFinite(Number(lat)) || !Number.isFinite(Number(lng))) {
      return;
    }

    const wallHeight = 9;
    const houseSize = 14;
    const roofHeight = 2;

    const wallEntity = cesiumViewer.entities.add({
      name: "toilet-house-wall",
      id: `${idPrefix}-wall-${lng}-${lat}`,
      position: Cesium.Cartesian3.fromDegrees(Number(lng), Number(lat), wallHeight / 2),
      box: {
        dimensions: new Cesium.Cartesian3(houseSize, houseSize, wallHeight),
        material: Cesium.Color.fromCssColorString("#f1c27d"),
        outline: false
      }
    });
    cesiumSolutionLayer.push(wallEntity.id);

    const roofEntity = cesiumViewer.entities.add({
      name: "toilet-house-roof",
      id: `${idPrefix}-roof-${lng}-${lat}`,
      position: Cesium.Cartesian3.fromDegrees(Number(lng), Number(lat), wallHeight + roofHeight / 2),
      box: {
        dimensions: new Cesium.Cartesian3(houseSize + 2, houseSize + 2, roofHeight),
        material: roofColor
      }
    });
    cesiumSolutionLayer.push(roofEntity.id);
  };

  availableToiletHouses.forEach((house, index) => {
    addToiletHouse3D(house.lng, house.lat, Cesium.Color.fromCssColorString("#2ecc71"), `toilet-available-${index}`);
  });

  affectedToiletHouses.forEach((house, index) => {
    addToiletHouse3D(house.lng, house.lat, Cesium.Color.fromCssColorString("#d64541"), `toilet-affected-${index}`);
  });

  toiletDetails.forEach((detail, idx) => {
    const loc = normalizePoint(detail.location);
    if (!loc) {
      return;
    }

    const solutionType = String(detail.solution_type || "").toLowerCase();
    let iconUrl = toiletIcons.individual;
    let iconSize = 20;
    if (solutionType.includes("individual")) {
      iconSize = 18;
    }
    if (solutionType.includes("shared")) {
      iconUrl = toiletIcons.shared;
      iconSize = 20;
    }
    if (solutionType.includes("community")) {
      iconUrl = toiletIcons.community;
      iconSize = 22;
    }

    const markerEntity = cesiumViewer.entities.add({
      name: "proposed-toilet",
      id: `toilet-proposed-${idx}`,
      position: Cesium.Cartesian3.fromDegrees(loc.lng, loc.lat, 2),
      billboard: {
        image: iconUrl,
        width: iconSize,
        height: iconSize,
        verticalOrigin: Cesium.VerticalOrigin.BOTTOM,
        disableDepthTestDistance: Number.POSITIVE_INFINITY
      }
    });
    cesiumSolutionLayer.push(markerEntity.id);

    const paths = Array.isArray(detail.connection_paths) ? detail.connection_paths : [];
    paths.forEach((path, pathIndex) => {
      const points = normalizePoints(path);
      if (points.length < 2) {
        return;
      }

      const pathFlat = toDegreesArray(points);
      if (pathFlat.length < 4) {
        return;
      }

      try {
        const lineEntity = cesiumViewer.entities.add({
          name: "toilet-connection-line",
          id: `toilet-line-${idx}-${pathIndex}`,
          polyline: {
            positions: Cesium.Cartesian3.fromDegreesArray(pathFlat),
            width: 2,
            material: Cesium.Color.fromCssColorString("#00bcd4"),
            arcType: Cesium.ArcType.NONE,
            clampToGround: false
          }
        });
        cesiumSolutionLayer.push(lineEntity.id);
      } catch (lineError) {
        console.warn("Skipped invalid toilet pipeline segment:", lineError);
      }
    });
  });
}

function safeRenderToiletSolution3D(solution) {
  try {
    const cleanSolution = JSON.parse(JSON.stringify(toRaw(solution || {})));
    renderToiletSolution3D(cleanSolution);
  } catch (err) {
    console.warn("Cesium safe toilet render prevented crash", err);
  }
}

function getHospitalFacilitySymbol(type) {
  const normalized = String(type || "").toLowerCase();
  if (normalized.includes("mobile")) {
    return "🚑";
  }
  if (normalized.includes("sub")) {
    return "➕";
  }
  return "🏥";
}

function renderHospitalSolution3D(solution) {
  if (!cesiumViewer || !solution) {
    return;
  }

  const hospitalDetails = sanitizeHospitalDetails(solution.hospital_details);
  const affectedHouses = normalizePoints(solution.affected_houses);

  if (!hospitalDetails.length && !affectedHouses.length) {
    return;
  }

  if (!cesiumSolutionLayer) {
    cesiumSolutionLayer = [];
  }

  affectedHouses.forEach((house, index) => {
    const lat = Number(house?.lat);
    const lng = Number(house?.lng);
    if (!Number.isFinite(lat) || !Number.isFinite(lng)) {
      return;
    }

    const wallEntity = cesiumViewer.entities.add({
      name: "hospital-affected-house-wall",
      id: `hospital-affected-wall-${index}`,
      position: Cesium.Cartesian3.fromDegrees(lng, lat, 4.5),
      box: {
        dimensions: new Cesium.Cartesian3(14, 14, 9),
        material: Cesium.Color.fromCssColorString("#f1c27d"),
        outline: false
      }
    });
    cesiumSolutionLayer.push(wallEntity.id);

    const roofEntity = cesiumViewer.entities.add({
      name: "hospital-affected-house-roof",
      id: `hospital-affected-roof-${index}`,
      position: Cesium.Cartesian3.fromDegrees(lng, lat, 10),
      box: {
        dimensions: new Cesium.Cartesian3(16, 16, 2),
        material: Cesium.Color.fromCssColorString("#d64541")
      }
    });
    cesiumSolutionLayer.push(roofEntity.id);
  });

  hospitalDetails.forEach((detail, idx) => {
    const symbol = getHospitalFacilitySymbol(detail.type);
    const svgString = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><text x="50%" y="50%" dominant-baseline="middle" text-anchor="middle" font-size="42">${symbol}</text></svg>`;
    const utf8Bytes = unescape(encodeURIComponent(svgString));
    const facilityIconSvg = "data:image/svg+xml;base64," + btoa(utf8Bytes);

    const markerEntity = cesiumViewer.entities.add({
      name: "proposed-hospital-facility",
      id: `hospital-proposed-${idx}`,
      position: Cesium.Cartesian3.fromDegrees(detail.lng, detail.lat, 2),
      billboard: {
        image: facilityIconSvg,
        width: 24,
        height: 24,
        verticalOrigin: Cesium.VerticalOrigin.BOTTOM,
        disableDepthTestDistance: Number.POSITIVE_INFINITY
      }
    });
    cesiumSolutionLayer.push(markerEntity.id);

    const paths = Array.isArray(detail.connection_paths) ? detail.connection_paths : [];
    paths.forEach((path, pathIndex) => {
      const points = normalizePoints(path);
      if (points.length < 2) {
        return;
      }

      const pathFlat = toDegreesArray(points);
      if (pathFlat.length < 4) {
        return;
      }

      try {
        const lineEntity = cesiumViewer.entities.add({
          name: "hospital-connection-line",
          id: `hospital-line-${idx}-${pathIndex}`,
          polyline: {
            positions: Cesium.Cartesian3.fromDegreesArray(pathFlat),
            width: 2,
            material: Cesium.Color.fromCssColorString("#1e88e5"),
            arcType: Cesium.ArcType.NONE,
            clampToGround: false
          }
        });
        cesiumSolutionLayer.push(lineEntity.id);
      } catch (lineError) {
        console.warn("Skipped invalid hospital pipeline segment:", lineError);
      }
    });
  });
}

function safeRenderHospitalSolution3D(solution) {
  try {
    const cleanSolution = JSON.parse(JSON.stringify(toRaw(solution || {})));
    renderHospitalSolution3D(cleanSolution);
  } catch (err) {
    console.warn("Cesium safe hospital render prevented crash", err);
  }
}

function getWastewaterFacilitySymbol(type) {
  const normalized = String(type || "").toLowerCase();
  if (normalized.includes("individual")) {
    return "🕳️";
  }
  if (normalized.includes("shared")) {
    return "🛁";
  }
  if (normalized.includes("drainage")) {
    return "🚰";
  }
  return "🏭";
}

function renderWastewaterSolution3D(solution) {
  if (!cesiumViewer || !solution) {
    return;
  }

  const wastewaterDetails = sanitizeWastewaterDetails(solution.wastewater_details);
  const affectedHouses = normalizePoints(solution.affected_houses);
  const availableHouses = normalizePoints(solution.wastewater_available_houses);

  console.log("DEBUG 3D Wastewater - Details:", wastewaterDetails);
  console.log("DEBUG 3D Wastewater - Affected:", affectedHouses);
  console.log("DEBUG 3D Wastewater - Available:", availableHouses);

  if (!wastewaterDetails.length && !affectedHouses.length && !availableHouses.length) {
    console.log("No wastewater data for 3D rendering");
    return;
  }

  if (!cesiumSolutionLayer) {
    cesiumSolutionLayer = [];
  }

  const addWastewaterHouse3D = (lng, lat, roofColor, idPrefix) => {
    if (!Number.isFinite(Number(lat)) || !Number.isFinite(Number(lng))) {
      return;
    }

    const wallEntity = cesiumViewer.entities.add({
      name: "wastewater-house-wall",
      id: `${idPrefix}-wall-${lng}-${lat}`,
      position: Cesium.Cartesian3.fromDegrees(Number(lng), Number(lat), 4.5),
      box: {
        dimensions: new Cesium.Cartesian3(14, 14, 9),
        material: Cesium.Color.fromCssColorString("#f1c27d"),
        outline: false
      }
    });
    cesiumSolutionLayer.push(wallEntity.id);

    const roofEntity = cesiumViewer.entities.add({
      name: "wastewater-house-roof",
      id: `${idPrefix}-roof-${lng}-${lat}`,
      position: Cesium.Cartesian3.fromDegrees(Number(lng), Number(lat), 10),
      box: {
        dimensions: new Cesium.Cartesian3(16, 16, 2),
        material: roofColor
      }
    });
    cesiumSolutionLayer.push(roofEntity.id);
  };

  availableHouses.forEach((house, index) => {
    addWastewaterHouse3D(house.lng, house.lat, Cesium.Color.fromCssColorString("#2ecc71"), `wastewater-available-${index}`);
  });

  affectedHouses.forEach((house, index) => {
    addWastewaterHouse3D(house.lng, house.lat, Cesium.Color.fromCssColorString("#d64541"), `wastewater-affected-${index}`);
  });

  wastewaterDetails.forEach((detail, idx) => {
    const symbol = getWastewaterFacilitySymbol(detail.type);
    const svgString = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><text x="50%" y="50%" dominant-baseline="middle" text-anchor="middle" font-size="40">${symbol}</text></svg>`;
    const utf8Bytes = unescape(encodeURIComponent(svgString));
    const facilityIconSvg = "data:image/svg+xml;base64," + btoa(utf8Bytes);

    const markerEntity = cesiumViewer.entities.add({
      name: "proposed-wastewater-facility",
      id: `wastewater-proposed-${idx}`,
      position: Cesium.Cartesian3.fromDegrees(detail.lng, detail.lat, 2),
      billboard: {
        image: facilityIconSvg,
        width: 22,
        height: 22,
        verticalOrigin: Cesium.VerticalOrigin.BOTTOM,
        disableDepthTestDistance: Number.POSITIVE_INFINITY
      }
    });
    cesiumSolutionLayer.push(markerEntity.id);

    const paths = Array.isArray(detail.connection_paths) ? detail.connection_paths : [];
    paths.forEach((path, pathIndex) => {
      const points = normalizePoints(path);
      if (points.length < 2) {
        return;
      }

      const pathFlat = toDegreesArray(points);
      if (pathFlat.length < 4) {
        return;
      }

      try {
        const lineEntity = cesiumViewer.entities.add({
          name: "wastewater-connection-line",
          id: `wastewater-line-${idx}-${pathIndex}`,
          polyline: {
            positions: Cesium.Cartesian3.fromDegreesArray(pathFlat),
            width: 2,
            material: Cesium.Color.fromCssColorString("#1e88e5"),
            arcType: Cesium.ArcType.NONE,
            clampToGround: false
          }
        });
        cesiumSolutionLayer.push(lineEntity.id);
      } catch (lineError) {
        console.warn("Skipped invalid wastewater pipeline segment:", lineError);
      }
    });
  });
}

function safeRenderWastewaterSolution3D(solution) {
  try {
    const cleanSolution = JSON.parse(JSON.stringify(toRaw(solution || {})));
    renderWastewaterSolution3D(cleanSolution);
  } catch (err) {
    console.warn("Cesium safe wastewater render prevented crash", err);
  }
}

function getAnganwadiMarkerUrl() {
  return "/images/aganwadi.png";
}

function renderAnganwadiSolution3D(solution) {
  if (!cesiumViewer || !solution) {
    return;
  }

  // Extra cleanup for Anganwadi entities before re-rendering this layer.
  cesiumViewer.entities.values
    .filter((entity) => String(entity?.name || "").toLowerCase().includes("anganwadi"))
    .forEach((entity) => cesiumViewer.entities.remove(entity));

  const affectedHouses = normalizePoints(solution.affected_houses);
  const coveredHouses = normalizePoints(solution.anganwadi_available_houses);
  const anganwadiLocations = sanitizeAnganwadiDetails(solution);

  if (!affectedHouses.length && !coveredHouses.length && !anganwadiLocations.length) {
    return;
  }

  if (!cesiumSolutionLayer) {
    cesiumSolutionLayer = [];
  }

  const addAnganwadiHouse3D = (lng, lat, roofColor, idPrefix) => {
    if (!Number.isFinite(Number(lat)) || !Number.isFinite(Number(lng))) {
      return;
    }

    const wallEntity = cesiumViewer.entities.add({
      name: "anganwadi-house-wall",
      id: `${idPrefix}-wall-${lng}-${lat}`,
      position: Cesium.Cartesian3.fromDegrees(Number(lng), Number(lat), 4.5),
      box: {
        dimensions: new Cesium.Cartesian3(14, 14, 9),
        material: Cesium.Color.fromCssColorString("#f1c27d"),
        outline: false
      }
    });
    cesiumSolutionLayer.push(wallEntity.id);

    const roofEntity = cesiumViewer.entities.add({
      name: "anganwadi-house-roof",
      id: `${idPrefix}-roof-${lng}-${lat}`,
      position: Cesium.Cartesian3.fromDegrees(Number(lng), Number(lat), 10),
      box: {
        dimensions: new Cesium.Cartesian3(16, 16, 2),
        material: roofColor
      }
    });
    cesiumSolutionLayer.push(roofEntity.id);
  };

  coveredHouses.forEach((house, index) => {
    addAnganwadiHouse3D(house.lng, house.lat, Cesium.Color.fromCssColorString("#2ecc71"), `anganwadi-covered-${index}`);
  });

  affectedHouses.forEach((house, index) => {
    addAnganwadiHouse3D(house.lng, house.lat, Cesium.Color.fromCssColorString("#f39c12"), `anganwadi-affected-${index}`);
  });

  anganwadiLocations.forEach((loc, idx) => {
    const markerEntity = cesiumViewer.entities.add({
      name: "anganwadi-marker",
      id: `anganwadi-proposed-${idx}`,
      position: Cesium.Cartesian3.fromDegrees(loc.lng, loc.lat, 2),
      billboard: {
        image: getAnganwadiMarkerUrl(),
        scale: 0.32,
        verticalOrigin: Cesium.VerticalOrigin.BOTTOM,
        disableDepthTestDistance: Number.POSITIVE_INFINITY
      }
    });
    cesiumSolutionLayer.push(markerEntity.id);

    const paths = Array.isArray(loc.connection_paths) ? loc.connection_paths : [];
    paths.forEach((path, pathIndex) => {
      const points = normalizePoints(path);
      if (points.length < 2) {
        return;
      }

      const pathFlat = toDegreesArray(points);
      if (pathFlat.length < 4) {
        return;
      }

      try {
        const lineEntity = cesiumViewer.entities.add({
          name: "anganwadi-connection-line",
          id: `anganwadi-line-${idx}-${pathIndex}`,
          polyline: {
            positions: Cesium.Cartesian3.fromDegreesArray(pathFlat),
            width: 2,
            material: Cesium.Color.BLUE,
            arcType: Cesium.ArcType.NONE,
            clampToGround: false
          }
        });
        cesiumSolutionLayer.push(lineEntity.id);
      } catch (lineError) {
        console.warn("Skipped invalid anganwadi pipeline segment:", lineError);
      }
    });
  });
}

function safeRenderAnganwadiSolution3D(solution) {
  try {
    const cleanSolution = JSON.parse(JSON.stringify(toRaw(solution || {})));
    renderAnganwadiSolution3D(cleanSolution);
  } catch (err) {
    console.warn("Cesium safe anganwadi render prevented crash", err);
  }
}

function isLegacyHouseMarkerEntity(entity) {
  const name = String(entity?.name || "").toLowerCase();
  const id = String(entity?.id || "").toLowerCase();

  const knownLegacyHouseMarker =
    name === "issue-house-marker" ||
    name === "issue-electricity-marker" ||
    name.includes("house-marker") ||
    id.includes("house-marker") ||
    name.includes("electricity-house") ||
    id.includes("electricity-house");

  if (knownLegacyHouseMarker) {
    return true;
  }

  const issueOrElectricityTagged = name.includes("issue") || name.includes("electricity") || id.includes("issue") || id.includes("electricity");
  if (issueOrElectricityTagged && Boolean(entity?.point || entity?.billboard || entity?.ellipse)) {
    return true;
  }

  const houseTagged = name.includes("house") || id.includes("house");
  const markerGraphics = Boolean(entity?.point || entity?.billboard || entity?.ellipse);
  return houseTagged && markerGraphics;
}

function clearLegacyHouseMarkers3D() {
  if (!cesiumViewer) {
    return;
  }

  cesiumViewer.entities.values
    .filter((entity) => isLegacyHouseMarkerEntity(entity))
    .forEach((entity) => cesiumViewer.entities.remove(entity));
}

function renderElectricitySolution2D(solution) {
  if (!osmMap || !solution || selectedIssue.value !== "No Electricity Access") {
    return;
  }

  if (!osmSolutionLayer) {
    osmSolutionLayer = L.featureGroup().addTo(osmMap);
  }
  osmSolutionLayer.clearLayers();
  clearOSMIssueMarkers();

  const details = Array.isArray(solution.electricity_details) ? solution.electricity_details : [];
  const electrified = Array.isArray(solution.electrified_houses) ? solution.electrified_houses : [];
  if (!details.length && !electrified.length) {
    return;
  }

  electrified.forEach((h) => {
    const lat = Number(h?.lat);
    const lng = Number(h?.lng);
    if (!Number.isFinite(lat) || !Number.isFinite(lng)) {
      return;
    }

    L.circleMarker([lat, lng], {
      radius: 5,
      color: "#ffffff",
      fillColor: "#00aa55",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  for (const item of details) {
    const affectedLat = Number(item?.affected_house?.lat);
    const affectedLng = Number(item?.affected_house?.lng);
    if (Number.isFinite(affectedLat) && Number.isFinite(affectedLng)) {
      L.circleMarker([affectedLat, affectedLng], {
        radius: 6,
        color: "#ff0000",
        fillColor: "#ff0000",
        fillOpacity: 1,
        weight: 1
      }).addTo(osmSolutionLayer);
    }

    const path = Array.isArray(item.connection_path) ? item.connection_path : [];
    const lineCoords = [];
    path.forEach((p) => {
      const lat = Number(p?.lat);
      const lng = Number(p?.lng);
      if (Number.isFinite(lat) && Number.isFinite(lng)) {
        lineCoords.push([lat, lng]);
      }
    });

    if (lineCoords.length >= 2) {
      L.polyline(lineCoords, {
        color: "#FFD700",
        weight: 2,
        opacity: 1
      }).addTo(osmSolutionLayer);
    }

    const poles = Array.isArray(item.pole_coordinates) ? item.pole_coordinates : [];
    poles.forEach((pole) => {
      const lat = Number(pole?.lat);
      const lng = Number(pole?.lng);
      if (!Number.isFinite(lat) || !Number.isFinite(lng)) {
        return;
      }

      L.circleMarker([lat, lng], {
        radius: 3,
        color: "#333333",
        fillColor: "#333333",
        fillOpacity: 1,
        weight: 1
      }).addTo(osmSolutionLayer);
    });
  }
}

function renderWaterSolution2D(solution) {
  if (!osmMap || !solution || selectedIssue.value !== "Low Drinking Water Coverage") {
    return;
  }

  if (!osmSolutionLayer) {
    osmSolutionLayer = L.featureGroup().addTo(osmMap);
  }
  osmSolutionLayer.clearLayers();
  clearOSMIssueMarkers();

  const availableHouses = sanitizeLatLngObjects(solution.water_available_houses);
  const affectedHouses = normalizePoints(solution.affected_houses);
  const waterDetails = sanitizeWaterDetails(solution.water_details);
  const waterSources = sanitizeWaterSources(solution.water_sources);
  const allWaterHouses = normalizePoints([...availableHouses, ...affectedHouses]);

  // Skip default/available markers for houses already marked as affected to avoid duplicates.
  const affectedHouseKeys = new Set(
    affectedHouses.map((house) => `${Number(house.lat).toFixed(6)},${Number(house.lng).toFixed(6)}`)
  );
  const filteredAvailableHouses = availableHouses.filter((house) => {
    const key = `${Number(house.lat).toFixed(6)},${Number(house.lng).toFixed(6)}`;
    return !affectedHouseKeys.has(key);
  });

  filteredAvailableHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "blue",
      fillColor: "blue",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  affectedHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "orange",
      fillColor: "orange",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  waterSources.forEach((source) => {
    const lat = Number(source?.lat);
    const lng = Number(source?.lng);
    const type = String(source?.type || "").toLowerCase();
    if (!Number.isFinite(lat) || !Number.isFinite(lng)) {
      return;
    }

    if (isPointNearAny({ lat, lng }, allWaterHouses, 5)) {
      return;
    }

    if (type === "water_tank") {
      const waterTankIcon = L.icon({
        iconUrl: "/images/water_tank.png",
        iconSize: [25, 25],
        iconAnchor: [12, 25]
      });
      L.marker([lat, lng], { icon: waterTankIcon }).addTo(osmSolutionLayer);
      return;
    }

    L.circleMarker([lat, lng], {
      radius: 5,
      color: "#1f77ff",
      fillColor: "#1f77ff",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  waterDetails.forEach((detail) => {
    const mainPath = normalizePoints(detail.main_pipeline_path);
    const branchPath = normalizePoints(detail.branch_path);
    const housePath = normalizePoints(detail.house_path);
    const path = normalizePoints(detail.connection_path);

    const segments = [];
    if (mainPath.length >= 2) segments.push({ path: mainPath, weight: 4 });
    if (branchPath.length >= 2) segments.push({ path: branchPath, weight: 2 });
    if (housePath.length >= 2) segments.push({ path: housePath, weight: 1 });
    if (!segments.length && path.length >= 2) {
      segments.push({ path, weight: 3 });
    }

    segments.forEach((segment) => {
      const latlngs = segment.path.map((point) => [point.lat, point.lng]);
      if (latlngs.length < 2) {
        return;
      }
      L.polyline(latlngs, {
        color: "cyan",
        weight: segment.weight,
        opacity: 1
      }).addTo(osmSolutionLayer);
    });
  });
}

function renderToiletSolution2D(solution) {
  if (!osmMap || !solution || selectedIssue.value !== "Low Toilet Coverage") {
    return;
  }

  if (!osmSolutionLayer) {
    osmSolutionLayer = L.featureGroup().addTo(osmMap);
  }
  osmSolutionLayer.clearLayers();
  clearOSMIssueMarkers();

  const availableHouses = normalizePoints(solution.toilet_available_houses);
  const affectedHouses = normalizePoints(solution.affected_houses);
  const toiletDetails = sanitizeToiletDetails(solution.toilet_details);

  availableHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "#2ecc71",
      fillColor: "#2ecc71",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  affectedHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "#d64541",
      fillColor: "#d64541",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  toiletDetails.forEach((detail) => {
    const loc = normalizePoint(detail.location);
    if (!loc) {
      return;
    }

    const solutionType = String(detail.solution_type || "").toLowerCase();
    let iconUrl = toiletIcons.individual;
    if (solutionType.includes("shared")) {
      iconUrl = toiletIcons.shared;
    } else if (solutionType.includes("community")) {
      iconUrl = toiletIcons.community;
    }

    const icon = L.icon({
      iconUrl: iconUrl,
      iconSize: [28, 28]
    });
    L.marker([loc.lat, loc.lng], { icon }).addTo(osmSolutionLayer);

    const paths = Array.isArray(detail.connection_paths) ? detail.connection_paths : [];
    paths.forEach((path) => {
      const points = normalizePoints(path);
      if (points.length < 2) {
        return;
      }
      const latlngs = points.map((p) => [p.lat, p.lng]);
      L.polyline(latlngs, {
        color: "#00bcd4",
        weight: 2,
        opacity: 1
      }).addTo(osmSolutionLayer);
    });
  });
}

function renderHospitalSolution2D(solution) {
  if (!osmMap || !solution || selectedIssue.value !== "Hospital Access Gap") {
    return;
  }

  if (!osmSolutionLayer) {
    osmSolutionLayer = L.featureGroup().addTo(osmMap);
  }
  osmSolutionLayer.clearLayers();
  clearOSMIssueMarkers();

  const affectedHouses = normalizePoints(solution.affected_houses);
  const hospitalDetails = sanitizeHospitalDetails(solution.hospital_details);

  affectedHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "#d64541",
      fillColor: "#d64541",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  hospitalDetails.forEach((detail) => {
    const symbol = getHospitalFacilitySymbol(detail.type);
    const icon = L.divIcon({
      className: "facility-emoji-icon",
      html: `<span>${symbol}</span>`,
      iconSize: [24, 24],
      iconAnchor: [12, 12]
    });
    L.marker([detail.lat, detail.lng], { icon }).addTo(osmSolutionLayer);

    const paths = Array.isArray(detail.connection_paths) ? detail.connection_paths : [];
    paths.forEach((path) => {
      const points = normalizePoints(path);
      if (points.length < 2) {
        return;
      }
      const latlngs = points.map((p) => [p.lat, p.lng]);
      L.polyline(latlngs, {
        color: "#1e88e5",
        weight: 2,
        opacity: 1
      }).addTo(osmSolutionLayer);
    });
  });
}

function renderWastewaterSolution2D(solution) {
  if (!osmMap || !solution || selectedIssue.value !== "Poor Wastewater Management") {
    return;
  }

  if (!osmSolutionLayer) {
    osmSolutionLayer = L.featureGroup().addTo(osmMap);
  }
  osmSolutionLayer.clearLayers();
  clearOSMIssueMarkers();

  const availableHouses = normalizePoints(solution.wastewater_available_houses);
  const affectedHouses = normalizePoints(solution.affected_houses);
  const wastewaterDetails = sanitizeWastewaterDetails(solution.wastewater_details);

  console.log("DEBUG 2D Wastewater - Details:", wastewaterDetails);
  console.log("DEBUG 2D Wastewater - Affected:", affectedHouses);
  console.log("DEBUG 2D Wastewater - Available:", availableHouses);

  availableHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "#2ecc71",
      fillColor: "#2ecc71",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  affectedHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "#d64541",
      fillColor: "#d64541",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  wastewaterDetails.forEach((detail) => {
    const symbol = getWastewaterFacilitySymbol(detail.type);
    const icon = L.divIcon({
      className: "facility-emoji-icon",
      html: `<span>${symbol}</span>`,
      iconSize: [24, 24],
      iconAnchor: [12, 12]
    });
    L.marker([detail.lat, detail.lng], { icon }).addTo(osmSolutionLayer);

    const paths = Array.isArray(detail.connection_paths) ? detail.connection_paths : [];
    paths.forEach((path) => {
      const points = normalizePoints(path);
      if (points.length < 2) {
        return;
      }
      const latlngs = points.map((p) => [p.lat, p.lng]);
      L.polyline(latlngs, {
        color: "#1e88e5",
        weight: 2,
        opacity: 1
      }).addTo(osmSolutionLayer);
    });
  });
}

function renderAnganwadiSolution2D(solution) {
  if (!osmMap || !solution || selectedIssue.value !== "Anganwadi Gap") {
    return;
  }

  if (!osmSolutionLayer) {
    osmSolutionLayer = L.featureGroup().addTo(osmMap);
  }
  osmSolutionLayer.clearLayers();
  clearOSMIssueMarkers();

  const coveredHouses = normalizePoints(solution.anganwadi_available_houses);
  const affectedHouses = normalizePoints(solution.affected_houses);
  const anganwadiLocations = sanitizeAnganwadiDetails(solution);

  coveredHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "#2ecc71",
      fillColor: "#2ecc71",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  affectedHouses.forEach((house) => {
    L.circleMarker([house.lat, house.lng], {
      radius: 6,
      color: "#f39c12",
      fillColor: "#f39c12",
      fillOpacity: 1,
      weight: 1
    }).addTo(osmSolutionLayer);
  });

  const anganwadiIcon = L.icon({
    iconUrl: getAnganwadiMarkerUrl(),
    iconSize: [28, 28],
    iconAnchor: [14, 14]
  });

  anganwadiLocations.forEach((loc) => {
    L.marker([loc.lat, loc.lng], { icon: anganwadiIcon })
      .addTo(osmSolutionLayer)
      .bindPopup("Proposed Anganwadi");

    const paths = Array.isArray(loc.connection_paths) ? loc.connection_paths : [];
    paths.forEach((path) => {
      const points = normalizePoints(path);
      if (points.length < 2) {
        return;
      }
      const latlngs = points.map((p) => [p.lat, p.lng]);
      L.polyline(latlngs, {
        color: "blue",
        weight: 2,
        opacity: 0.7
      }).addTo(osmSolutionLayer);
    });
  });
}

function clearSolutionLayers() {
  if (cesiumSolutionLayer) {
    if (Array.isArray(cesiumSolutionLayer)) {
      cesiumSolutionLayer.forEach((entityId) => {
        cesiumViewer?.entities.removeById(entityId);
      });
    }
    cesiumSolutionLayer = null;
  }

  clearLegacyHouseMarkers3D();

  if (osmSolutionLayer) {
    osmSolutionLayer.clearLayers();
    osmSolutionLayer = null;
  }
}
</script>

<style scoped>
.layout-root {
  --bg-grad-start: #f8f9fa;
  --bg-grad-end: #eef2f6;
  --text-primary: #1b2a39;
  --title-color: #22384a;
  --panel-bg: #ffffff;
  --panel-border: #e9ecef;
  --panel-shadow: rgba(0, 0, 0, 0.05);
  --label-color: #4a6278;
  --select-bg: #f8fbff;
  --select-border: #d6e1ea;
  --select-text: #1f3346;
  --select-disabled-bg: #eef3f8;
  --select-disabled-text: #8a9bad;
  --btn-reset-bg: #f3f6fa;
  --btn-reset-border: #c9d8e5;
  --btn-reset-text: #2f4a62;
  --btn-toggle-bg: #f3f6fa;
  --btn-toggle-border: #c9d8e5;
  --btn-toggle-text: #2f4a62;
  --map-header-bg: rgba(255, 255, 255, 0.86);
  --map-header-border: rgba(218, 231, 243, 0.95);
  --panel-subtitle: #577086;
  --chip-bg: #f8fbff;
  --chip-border: #d8e4ee;
  --chip-text: #1f3346;
  --chip-meta: #2c5f95;
  --chip-hover-bg: #eef5fb;
  --chip-hover-border: #84a8c9;
  --chip-active-bg: #e7f2ff;
  --chip-active-border: #4e87b8;
  --chip-neutral-border: #a6c2d9;
  --scorecard-bg: #f8fbff;
  --scorecard-border: #dbe5ee;
  --solution-item-bg: #f8fbff;
  --solution-item-border: #dbe5ee;
  --detail-label: #4f687d;
  --tooltip-bg: #f7f8fa;
  --tooltip-border: rgba(210, 214, 220, 0.95);
  --tooltip-title: #0a3760;
  --tooltip-text: #34363b;
  --leaflet-tooltip-bg: #f7f8fa;
  --leaflet-tooltip-text: #1b2a39;
}

.layout-root.theme-dark {
  --bg-grad-start: #111826;
  --bg-grad-end: #0a111d;
  --text-primary: #dbe7f3;
  --title-color: #f2f7ff;
  --panel-bg: rgba(17, 26, 38, 0.86);
  --panel-border: rgba(76, 95, 119, 0.55);
  --panel-shadow: rgba(2, 7, 15, 0.45);
  --label-color: #afc3d9;
  --select-bg: #0f1a2a;
  --select-border: #38506a;
  --select-text: #dbe7f3;
  --select-disabled-bg: #111b2b;
  --select-disabled-text: #8195ab;
  --btn-reset-bg: #132338;
  --btn-reset-border: #3d5875;
  --btn-reset-text: #c8d8e8;
  --btn-toggle-bg: #132338;
  --btn-toggle-border: #3d5875;
  --btn-toggle-text: #c8d8e8;
  --map-header-bg: rgba(15, 26, 40, 0.9);
  --map-header-border: rgba(73, 96, 122, 0.6);
  --panel-subtitle: #9fb5cd;
  --chip-bg: #0f1a2a;
  --chip-border: #2f4863;
  --chip-text: #d4e3f2;
  --chip-meta: #8eb6de;
  --chip-hover-bg: #17263a;
  --chip-hover-border: #5b7ea1;
  --chip-active-bg: #173251;
  --chip-active-border: #4e87b8;
  --chip-neutral-border: #4b6b8b;
  --scorecard-bg: #0f1a2a;
  --scorecard-border: #2f4863;
  --solution-item-bg: #0f1a2a;
  --solution-item-border: #2f4863;
  --detail-label: #aac1d8;
  --tooltip-bg: #101d2f;
  --tooltip-border: rgba(82, 104, 131, 0.7);
  --tooltip-title: #e5f0fb;
  --tooltip-text: #c0d1e3;
  --leaflet-tooltip-bg: #101d2f;
  --leaflet-tooltip-text: #dbe7f3;
}

.layout-root {
  position: relative;
  width: 100%;
  max-width: 100%;
  height: 100vh;
  min-height: 100vh;
  padding: 16px;
  background: linear-gradient(180deg, var(--bg-grad-start) 0%, var(--bg-grad-end) 100%);
  color: var(--text-primary);
  font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  gap: 16px;
  font-size: 14px;
}

.page-header {
  position: relative;
  z-index: 22;
}

.page-header h1 {
  margin: 0 0 10px;
  text-align: center;
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 0.2px;
  color: var(--title-color);
}

.card-panel {
  background: var(--panel-bg);
  border: 1px solid var(--panel-border);
  border-radius: 10px;
  box-shadow: 0 2px 8px var(--panel-shadow);
}

.top-bar {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  padding: 12px;
}

.filters-left {
  display: grid;
  gap: 12px;
  align-items: end;
  grid-template-columns: repeat(4, minmax(140px, 1fr)) auto;
  flex: 1;
}

.secondary-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
}

.filter-item {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.filter-item label {
  font-size: 12px;
  font-weight: 600;
  color: var(--label-color);
}

.filter-item select {
  width: 100%;
  border: 1px solid var(--select-border);
  border-radius: 10px;
  padding: 9px 10px;
  background: var(--select-bg);
  color: var(--select-text);
  font-size: 14px;
  outline: none;
}

.filter-item select:disabled {
  background: var(--select-disabled-bg);
  color: var(--select-disabled-text);
}

.filter-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.btn {
  border: 1px solid transparent;
  border-radius: 8px;
  padding: 8px 14px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}

.btn.apply {
  background: #2e7d32;
  color: #ffffff;
  border-color: #2e7d32;
  padding: 8px 18px;
}

.btn.apply:disabled {
  background: #8cb9a0;
  cursor: not-allowed;
}

.btn.reset {
  background: var(--btn-reset-bg);
  border-color: var(--btn-reset-border);
  color: var(--btn-reset-text);
  font-size: 13px;
  padding: 8px 12px;
}

.btn.download-report {
  background: #2c7be5;
  color: white;
  border: 1px solid #2c7be5;
  border-radius: 8px;
  padding: 8px 18px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s ease;
}

.btn.download-report:hover:not(:disabled) {
  background: #1a68d1;
}

.btn.download-report:disabled {
  background: #a0aec0;
  border-color: #a0aec0;
  cursor: not-allowed;
  opacity: 0.6;
}

.theme-switch {
  border: 1px solid #cfd9e3;
  background: #f1f3f5;
  border-radius: 999px;
  width: 52px;
  height: 30px;
  padding: 2px;
  display: inline-flex;
  align-items: center;
  cursor: pointer;
}

.theme-track {
  width: 100%;
  height: 100%;
  display: inline-flex;
  align-items: center;
}

.theme-knob {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: #2c7be5;
  transition: transform 0.2s ease;
}

.theme-switch.active .theme-knob {
  transform: translateX(22px);
  background: #1b2a39;
}

.dashboard-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 320px 1fr 340px;
  gap: 16px;
}

.map-wrap {
  position: relative;
  z-index: 8;
  overflow: hidden;
  border-radius: 12px;
}

.village-tooltip {
  position: absolute;
  z-index: 30;
  pointer-events: none;
  transform: translate(-50%, calc(-100% - 22px));
  min-width: 260px;
  max-width: 320px;
  padding: 16px 20px;
  border-radius: 16px;
  background: var(--tooltip-bg);
  box-shadow: 0 10px 26px rgba(0, 0, 0, 0.18);
  border: 1px solid var(--tooltip-border);
}

.village-tooltip::after {
  content: "";
  position: absolute;
  left: 50%;
  bottom: -10px;
  width: 18px;
  height: 18px;
  transform: translateX(-50%) rotate(45deg);
  background: var(--tooltip-bg);
  border-right: 1px solid var(--tooltip-border);
  border-bottom: 1px solid var(--tooltip-border);
}

.village-tooltip-title {
  margin: 0;
  font-size: 40px;
  line-height: 1;
  font-weight: 800;
  letter-spacing: 0.8px;
  color: var(--tooltip-title);
  text-transform: uppercase;
}

.village-tooltip-text {
  margin: 12px 0 0;
  font-size: 22px;
  line-height: 1.2;
  color: var(--tooltip-text);
}

.map-header {
  position: absolute;
  top: 12px;
  left: 12px;
  right: 12px;
  z-index: 10;
  background: var(--map-header-bg);
  border-radius: 10px;
  padding: 8px 12px;
  border: 1px solid var(--map-header-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.map-header h3 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}

.map-view-toggle,
.map-toggle-fixed {
  position: absolute;
  top: 12px;
  right: 12px;
  display: flex;
  gap: 8px;
}

.map-view-btn,
.view-btn {
  border: 1px solid #d7dce3;
  background: #f1f3f5;
  border-radius: 20px;
  padding: 6px 14px;
  font-size: 13px;
  font-weight: 600;
  color: #435a6f;
  cursor: pointer;
}

.map-view-btn:disabled,
.view-btn:disabled {
  cursor: default;
}

.map-view-btn.active,
.view-btn.active {
  background: #dce3ea;
  color: #1b2a39;
}

#cesiumContainer {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}

#osmContainer {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  display: none;
}

.toilet-legend {
  position: absolute;
  right: 20px;
  bottom: 20px;
  z-index: 999;
  background: #ffffff;
  padding: 10px 12px;
  border-radius: 8px;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
  font-size: 12px;
  color: #1f2937;
}

.legend-title {
  margin-bottom: 6px;
  font-weight: 600;
}

.legend-item {
  display: flex;
  align-items: center;
  margin-bottom: 4px;
}

.legend-item:last-child {
  margin-bottom: 0;
}

.legend-item img {
  width: 18px;
  height: 18px;
  margin-right: 6px;
}

.legend-emoji {
  width: 18px;
  height: 18px;
  margin-right: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  line-height: 1;
}

:deep(.facility-emoji-icon) {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  line-height: 1;
  text-align: center;
}

:deep(.leaflet-village-tooltip) {
  border: 1px solid var(--tooltip-border);
  border-radius: 16px;
  box-shadow: 0 10px 26px rgba(0, 0, 0, 0.18);
  background: var(--leaflet-tooltip-bg);
  color: var(--leaflet-tooltip-text);
  padding: 12px 16px;
}

:deep(.leaflet-village-tooltip::before) {
  border-top-color: var(--leaflet-tooltip-bg);
}

:deep(.leaflet-village-title) {
  font-size: 18px;
  font-weight: 800;
  color: var(--tooltip-title);
  letter-spacing: 0.6px;
  text-transform: uppercase;
}

:deep(.leaflet-village-text) {
  margin-top: 6px;
  font-size: 14px;
  color: var(--tooltip-text);
}

.left-panel,
.right-panel {
  width: 100%;
  z-index: 12;
  padding: 12px;
  overflow-y: auto;
}

.left-panel h2,
.right-panel h2 {
  margin: 0 0 8px;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.2px;
}

.back-container {
  margin-bottom: 6px;
}

.back-arrow {
  background: transparent;
  border: none;
  font-size: 14px;
  color: #2563eb;
  cursor: pointer;
  padding: 4px 0;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.back-arrow:hover {
  text-decoration: underline;
}

.panel-subtitle {
  margin: 0 0 12px;
  color: var(--panel-subtitle);
  font-size: 13px;
}

.summary-village-name {
  margin-top: -4px;
}

.priority-legend {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 10px;
}

.priority-legend-label {
  font-size: 12px;
  color: var(--panel-subtitle);
  font-weight: 600;
}

.issue-chip {
  width: 100%;
  margin-bottom: 10px;
  padding: 12px;
  border: 1px solid var(--chip-border);
  border-radius: 10px;
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 4px;
  background: var(--chip-bg);
  color: var(--chip-text);
  cursor: pointer;
  transition: background 0.2s ease, border-color 0.2s ease, transform 0.2s ease;
}

.issue-chip:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.issue-chip .issue-count {
  color: var(--chip-meta);
  font-weight: 600;
  text-align: left;
  font-size: 12px;
}

.issue-meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
}

.issue-row {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  width: 100%;
}

.issue-name {
  text-align: left;
  font-weight: 600;
}

.issue-priority-badge {
  font-size: 12px;
  line-height: 1;
  padding: 4px 10px;
  border-radius: 12px;
  font-weight: 600;
  min-width: 50px;
  text-align: center;
}

.issue-priority-badge.priority-high {
  background-color: #ffe5e5;
  color: #d32f2f;
}

.issue-priority-badge.priority-medium {
  background-color: #fff3e0;
  color: #f57c00;
}

.issue-priority-badge.priority-low {
  background-color: #e8f5e9;
  color: #2e7d32;
}

.issue-chip:hover {
  border-color: var(--chip-hover-border);
  background: var(--chip-hover-bg);
  transform: translateY(-1px);
}

.issue-chip.active {
  background: var(--chip-active-bg);
  border-color: var(--chip-active-border);
}

.issue-chip.neutral {
  border-color: var(--chip-neutral-border);
}

.issue-chip.clear {
  margin-bottom: 12px;
}

.badge {
  display: inline-block;
  margin-left: 6px;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 12px;
  color: #12222f;
  font-weight: 600;
}

.badge.underdeveloped {
  background: #ff6f7f;
}

.badge.semi-developed {
  background: #ffd95b;
}

.badge.developed {
  background: #8fe28b;
}

.right-panel p {
  margin: 8px 0;
  font-size: 13px;
}

.solution-total {
  margin-bottom: 12px;
}

.electricity-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.electricity-item {
  border: 1px solid var(--solution-item-border);
  background: var(--solution-item-bg);
  border-radius: 12px;
  padding: 10px;
}

.electricity-item p {
  margin: 5px 0;
}

.electricity-item-title {
  font-weight: 700;
}

.right-panel b {
  color: var(--detail-label);
}

.details-title {
  margin-top: 18px;
}

.scorecard {
  margin-bottom: 12px;
  padding: 12px;
  border: 1px solid var(--scorecard-border);
  border-radius: 12px;
  background: var(--scorecard-bg);
}

.layout-root.theme-dark #cesiumContainer :deep(canvas),
.layout-root.theme-dark #osmContainer :deep(.leaflet-tile) {
  filter: brightness(0.8) contrast(1.08) saturate(0.88);
}

.scorecard p {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
}

.scorecard span {
  display: block;
  margin-top: 6px;
  font-size: 12px;
  color: #4f687d;
  text-align: right;
}

.score-track {
  width: 100%;
  height: 10px;
  border-radius: 999px;
  background: #dfe8f1;
  overflow: hidden;
}

.score-fill {
  height: 100%;
  border-radius: inherit;
}

.score-fill.green {
  background: linear-gradient(90deg, #41c56d, #2ca75d);
}

.score-fill.blue {
  background: linear-gradient(90deg, #3f9ae0, #2f79b5);
}

.score-fill.amber {
  background: linear-gradient(90deg, #f4c44c, #e19f1f);
}

.score-fill.violet {
  background: linear-gradient(90deg, #a567dc, #7844ba);
}

.empty {
  margin-top: 10px;
  color: #587086;
  font-size: 13px;
}

.summary-card {
  background: var(--scorecard-bg);
  border: 1px solid var(--scorecard-border);
  border-radius: 10px;
  padding: 12px;
  margin-bottom: 12px;
}

.summary-stat {
  margin: 8px 0;
  font-size: 14px;
  color: var(--text-primary);
}

.summary-item {
  margin-top: 6px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 14px;
  color: var(--text-primary);
}

.summary-item label {
  color: var(--label-color);
  font-weight: 600;
}

.score-badge {
  margin-left: 8px;
  padding: 3px 8px;
  border-radius: 999px;
  background: #eef5ff;
  color: #2563eb;
  font-size: 12px;
  font-weight: 700;
}

.facilities-card {
  margin-top: 12px;
}

.facilities-title {
  margin: 0 0 10px 0;
  font-size: 14px;
  color: var(--text-primary);
}

.facility-item {
  margin: 8px 0;
  padding: 2px 0;
  font-size: 13px;
  color: var(--text-primary);
  display: flex;
  align-items: center;
  gap: 10px;
}

.facility-icon {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  display: inline-block;
}

.facility-icon.school {
  background: #2c7be5;
}

.facility-icon.anganwadi {
  background: #f59f00;
}

.facility-icon.hospital {
  background: #ef4444;
}

.facility-icon.water {
  background: #3b82f6;
}

.facility-icon.tower {
  background: #1d4f91;
}

.scheme-card {
  margin-top: 12px;
}

.scheme-filter-label {
  display: block;
  margin: 0 0 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--label-color);
}

.scheme-filter-select {
  width: 100%;
  border: 1px solid var(--select-border);
  border-radius: 10px;
  padding: 9px 10px;
  background: var(--select-bg);
  color: var(--select-text);
  font-size: 14px;
  outline: none;
}

.scheme-filter-select:disabled {
  background: var(--select-disabled-bg);
  color: var(--select-disabled-text);
}

.scheme-coverage-card {
  margin-top: 12px;
}

.selected-scheme-card {
  margin-top: 10px;
  padding: 10px;
  font-size: 13px;
}

.scheme-detail-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
}

.gap-text {
  color: #e74c3c;
  font-weight: 600;
  border-top: 1px solid #eee;
  padding-top: 5px;
  margin-top: 5px;
}

.coverage-row {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  margin-bottom: 6px;
  opacity: 0.85;
}

.coverage-item {
  margin-bottom: 10px;
}

.coverage-item:last-child {
  margin-bottom: 0;
}

.progress-track {
  height: 6px;
  background: #e9ecef;
  border-radius: 6px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: #2c7be5;
  border-radius: 6px;
}

.analysis-card {
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  padding: 12px;
  margin-bottom: 12px;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.08);
}

.layout-root.theme-dark .analysis-card {
  background: #0f1a2a;
  border-color: #2f4863;
  box-shadow: 0 2px 8px rgba(2, 7, 15, 0.35);
}

.analysis-card-title {
  margin: 0 0 8px;
  font-size: 17px;
}

.analysis-subtitle {
  margin: 0 0 10px;
  color: var(--panel-subtitle);
}

.impact-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.impact-label {
  margin: 0;
  font-size: 12px;
  color: var(--panel-subtitle);
}

.impact-value {
  margin: 4px 0 0;
  font-size: 34px;
  line-height: 1;
  font-weight: 800;
}

.impact-row {
  margin-top: 10px;
  display: flex;
  align-items: end;
  justify-content: space-between;
}

.priority-badge {
  border-radius: 999px;
  padding: 6px 12px;
  font-size: 12px;
  font-weight: 700;
  color: #ffffff;
}

.priority-high {
  background: #ef4444;
}

.priority-medium {
  background: #f97316;
}

.priority-low {
  background: #16a34a;
}

.coverage-chart-wrap {
  display: flex;
  justify-content: center;
}

.coverage-chart {
  width: 220px;
  height: 220px;
  border-radius: 50%;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.2);
}

.coverage-legend {
  margin-top: 10px;
}

.coverage-legend p {
  margin: 6px 0;
  display: flex;
  align-items: center;
  gap: 8px;
}

.legend-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  display: inline-block;
}

.legend-dot.available {
  background: #2ecc71;
}

.legend-dot.unavailable {
  background: #e74c3c;
}

.benefits-title {
  margin-top: 10px;
  font-weight: 700;
}

.benefits-list {
  margin: 6px 0 0;
  padding-left: 18px;
}

.benefits-list li {
  margin: 4px 0;
}

@media (max-width: 1024px) {
  .layout-root {
    height: auto;
    min-height: 100vh;
    overflow: auto;
  }

  .top-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .filters-left {
    grid-template-columns: repeat(2, minmax(140px, 1fr));
  }

  .filter-actions {
    grid-column: span 2;
  }

  .secondary-actions {
    justify-content: flex-end;
  }

  .dashboard-grid {
    grid-template-columns: 1fr;
    grid-template-rows: auto 55vh auto;
  }

  .map-wrap {
    min-height: 55vh;
  }

  .left-panel,
  .right-panel {
    max-height: 42vh;
  }
}

@media (max-width: 860px) {
  .layout-root {
    padding: 10px;
  }

  .filters-left {
    grid-template-columns: 1fr;
  }

  .filter-actions {
    grid-column: span 1;
    justify-content: flex-start;
  }

  .secondary-actions {
    justify-content: flex-start;
  }

  .map-header {
    gap: 8px;
    align-items: flex-start;
    flex-direction: column;
  }

  .map-view-toggle {
    width: 100%;
    justify-content: flex-start;
  }

  .left-panel,
  .right-panel {
    max-height: none;
  }
}
</style>