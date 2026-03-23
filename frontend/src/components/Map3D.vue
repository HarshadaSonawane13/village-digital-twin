<template>
  <div class="layout-root">
    <header class="page-header">
      <h1>Village Digital Twin</h1>
      <div class="top-bar card-panel">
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
    </header>

    <aside class="left-panel card-panel">
      <h2>Village Issues Alerts</h2>
      <p class="panel-subtitle">Click an issue to highlight affected areas.</p>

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
        {{ issue.label }}
        <span>{{ issue.count }}</span>
      </button>

      <p v-if="!isVillageApplied" class="empty">Select filters and click Apply to load village issues.</p>
      <p v-else-if="issueItems.length === 0" class="empty">No issues reported for this village selection.</p>
    </aside>

    <main class="map-wrap card-panel">
      <div class="map-header">
        <h3>{{ mapHeaderTitle }}</h3>
      </div>
      <div id="cesiumContainer"></div>
    </main>

    <aside class="right-panel card-panel">
      <h2>Village Performance Scorecards</h2>

      <div class="scorecard">
        <p>Sanitation Score</p>
        <div class="score-track"><div class="score-fill green" :style="{ width: `${sanitationScore}%` }"></div></div>
        <span>{{ sanitationScore }}</span>
      </div>

      <div class="scorecard">
        <p>Water Score</p>
        <div class="score-track"><div class="score-fill blue" :style="{ width: `${waterScore}%` }"></div></div>
        <span>{{ waterScore }}</span>
      </div>

      <div class="scorecard">
        <p>Infrastructure Score</p>
        <div class="score-track"><div class="score-fill amber" :style="{ width: `${infrastructureScore}%` }"></div></div>
        <span>{{ infrastructureScore }}</span>
      </div>

      <div class="scorecard">
        <p>Income Score</p>
        <div class="score-track"><div class="score-fill violet" :style="{ width: `${incomeScore}%` }"></div></div>
        <span>{{ incomeScore }}</span>
      </div>

      <h2 class="details-title">Area Details</h2>

      <template v-if="selectedArea">
        <p><b>Area ID:</b> {{ selectedArea.area_id }}</p>
        <p><b>Population:</b> {{ selectedArea.population }}</p>
        <p>
          <b>Category:</b>
          <span class="badge" :class="selectedArea.category">{{ selectedArea.category }}</span>
        </p>
        <p><b>Water Score:</b> {{ selectedArea.water }}</p>
        <p><b>Drainage Score:</b> {{ selectedArea.drainage }}</p>
        <p><b>Road Score:</b> {{ selectedArea.road }}</p>
        <p><b>Cleanliness Score:</b> {{ selectedArea.cleanliness }}</p>
      </template>

      <p v-else class="empty">Click a 3D box to view area details.</p>
    </aside>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from "vue";
import * as Cesium from "cesium";

const selectedArea = ref(null);
const selectedIssue = ref(null);
const selectedDistrictKey = ref("");
const selectedTalukaKey = ref("");
const selectedGpKey = ref("");
const selectedVillageKey = ref("");
const viewerRef = ref(null);
const allAreas = ref([]);
const isVillageApplied = ref(false);

const MAHARASHTRA_VIEW = {
  lng: 75.7139,
  lat: 19.7515,
  height: 850000
};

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
  const issueCounter = new Map();

  villageAreas.value.forEach((area) => {
    const issues = Array.isArray(area.issues) ? area.issues : [];
    issues.forEach((issue) => {
      const key = String(issue || "").trim();
      if (!key) {
        return;
      }
      issueCounter.set(key, (issueCounter.get(key) || 0) + 1);
    });
  });

  return [...issueCounter.entries()]
    .map(([label, count]) => ({ label, count }))
    .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label));
});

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

function getBoxColor(category) {
  if (category === "underdeveloped") {
    return Cesium.Color.RED;
  }
  if (category === "developed") {
    return Cesium.Color.GREEN;
  }
  return Cesium.Color.YELLOW;
}

function getIssueColor(issueText) {
  const text = String(issueText || "").toLowerCase();

  if (text.includes("water") || text.includes("drinking")) {
    return Cesium.Color.BLUE;
  }
  if (text.includes("toilet") || text.includes("sanitation") || text.includes("soakpit") || text.includes("wastewater") || text.includes("drainage")) {
    return Cesium.Color.RED;
  }
  if (text.includes("electricity") || text.includes("power")) {
    return Cesium.Color.YELLOW;
  }
  if (text.includes("road") || text.includes("connectivity") || text.includes("access road")) {
    return Cesium.Color.ORANGE;
  }
  if (text.includes("facility") || text.includes("school") || text.includes("anganwadi") || text.includes("hospital")) {
    return Cesium.Color.PURPLE;
  }
  if (text.includes("housing") || text.includes("pmay") || text.includes("kutcha")) {
    return Cesium.Color.HOTPINK;
  }

  return Cesium.Color.CYAN;
}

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

function addIssuePolygons(issueName, areas) {
  const viewer = viewerRef.value;
  const selectedIssueText = String(issueName || "").toLowerCase();

  areas.forEach((area) => {
    const issues = Array.isArray(area.issues) ? area.issues : [];
    const hasIssue = selectedIssueText && issues.some((issue) => String(issue).toLowerCase() === selectedIssueText);

    if (!hasIssue) {
      return;
    }

    const elevatedPolygon = toPolygonHeights(area.coordinates);
    if (elevatedPolygon.length < 9) {
      return;
    }

    const fillColor = getIssueColor(issueName);

    viewer.entities.add({
      name: `${issueName} - ${area.area_id}`,
      polygon: {
        hierarchy: Cesium.Cartesian3.fromDegreesArrayHeights(elevatedPolygon),
        perPositionHeight: true,
        material: fillColor.withAlpha(0.35),
        outline: true,
        outlineColor: fillColor,
        classificationType: Cesium.ClassificationType.BOTH
      },
      properties: {
        ...area,
        highlightedIssue: issueName,
        entityType: "issue"
      }
    });
  });
}

function addFacilityMarkers(areas) {
  const viewer = viewerRef.value;

  areas.forEach((area) => {
    const facilities = area.facility_locations || {};

    if (Array.isArray(facilities.schools) && facilities.schools.length > 0) {
      facilities.schools.forEach((school) => {
        if (school && school.lat && school.lng) {
          viewer.entities.add({
            position: Cesium.Cartesian3.fromDegrees(school.lng, school.lat, 100),
            point: {
              pixelSize: 8,
              color: Cesium.Color.PURPLE,
              outlineColor: Cesium.Color.WHITE,
              outlineWidth: 1
            },
            label: {
              text: "School Needed",
              fillColor: Cesium.Color.WHITE,
              font: "12px sans-serif",
              horizontalOrigin: Cesium.HorizontalOrigin.CENTER,
              verticalOrigin: Cesium.VerticalOrigin.TOP,
              pixelOffset: new Cesium.Cartesian2(0, 12)
            },
            properties: { entityType: "facility", facilityType: "school" }
          });
        }
      });
    }

    if (Array.isArray(facilities.anganwadis) && facilities.anganwadis.length > 0) {
      facilities.anganwadis.forEach((anganwadi) => {
        if (anganwadi && anganwadi.lat && anganwadi.lng) {
          viewer.entities.add({
            position: Cesium.Cartesian3.fromDegrees(anganwadi.lng, anganwadi.lat, 100),
            point: {
              pixelSize: 8,
              color: Cesium.Color.HOTPINK,
              outlineColor: Cesium.Color.WHITE,
              outlineWidth: 1
            },
            label: {
              text: "Anganwadi Needed",
              fillColor: Cesium.Color.WHITE,
              font: "12px sans-serif",
              horizontalOrigin: Cesium.HorizontalOrigin.CENTER,
              verticalOrigin: Cesium.VerticalOrigin.TOP,
              pixelOffset: new Cesium.Cartesian2(0, 12)
            },
            properties: { entityType: "facility", facilityType: "anganwadi" }
          });
        }
      });
    }

    if (Array.isArray(facilities.hospitals) && facilities.hospitals.length > 0) {
      facilities.hospitals.forEach((hospital) => {
        if (hospital && hospital.lat && hospital.lng) {
          viewer.entities.add({
            position: Cesium.Cartesian3.fromDegrees(hospital.lng, hospital.lat, 100),
            point: {
              pixelSize: 8,
              color: Cesium.Color.CYAN,
              outlineColor: Cesium.Color.WHITE,
              outlineWidth: 1
            },
            label: {
              text: "Hospital Far",
              fillColor: Cesium.Color.WHITE,
              font: "12px sans-serif",
              horizontalOrigin: Cesium.HorizontalOrigin.CENTER,
              verticalOrigin: Cesium.VerticalOrigin.TOP,
              pixelOffset: new Cesium.Cartesian2(0, 12)
            },
            properties: { entityType: "facility", facilityType: "hospital" }
          });
        }
      });
    }
  });
}

function addVillageMarker(village) {
  const viewer = viewerRef.value;
  if (!viewer || !village) {
    return;
  }

  viewer.entities.add({
    position: Cesium.Cartesian3.fromDegrees(village.lng, village.lat, 200),
    point: {
      pixelSize: 12,
      color: Cesium.Color.RED,
      outlineColor: Cesium.Color.WHITE,
      outlineWidth: 2
    },
    label: {
      text: village.label,
      fillColor: Cesium.Color.WHITE,
      font: "14px sans-serif bold",
      horizontalOrigin: Cesium.HorizontalOrigin.CENTER,
      verticalOrigin: Cesium.VerticalOrigin.TOP,
      pixelOffset: new Cesium.Cartesian2(0, 20)
    },
    properties: { entityType: "village" }
  });
}

function renderSceneData() {
  const viewer = viewerRef.value;
  if (!viewer) {
    return;
  }

  viewer.entities.removeAll();

  const areas = villageAreas.value;
  if (!areas.length) {
    return;
  }

  addPopulationBoxes(areas);
  addFacilityMarkers(areas);
  addVillageMarker(selectedVillage.value);
  
  if (selectedIssue.value) {
    addIssuePolygons(selectedIssue.value, areas);
  }
}

function flyToVillage() {
  const viewer = viewerRef.value;
  if (!viewer || !selectedVillage.value) {
    return;
  }

  viewer.camera.flyTo({
    destination: Cesium.Cartesian3.fromDegrees(
      selectedVillage.value.lng,
      selectedVillage.value.lat,
      3800
    ),
    orientation: {
      heading: Cesium.Math.toRadians(0),
      pitch: Cesium.Math.toRadians(-52),
      roll: 0
    },
    duration: 1.8
  });
}

function flyToMaharashtra() {
  const viewer = viewerRef.value;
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
  renderSceneData();
}

async function applyFilters() {
  if (!canApply.value) {
    return;
  }

  try {
    const villageName = selectedVillage.value?.label?.split(" (")[0] || "";
    const response = await fetch(`http://localhost:8080/areas?village=${encodeURIComponent(villageName)}`);
    const data = await response.json();
    allAreas.value = Array.isArray(data) ? data : [];
  } catch (error) {
    console.error("Failed to fetch village data:", error);
  }

  isVillageApplied.value = true;
  selectedIssue.value = null;
  selectedArea.value = null;
  flyToVillage();
  renderSceneData();
}

function onDistrictChange() {
  isVillageApplied.value = false;
  selectedIssue.value = null;
  selectedArea.value = null;
  selectedTalukaKey.value = "";
  selectedGpKey.value = "";
  selectedVillageKey.value = "";
}

function onTalukaChange() {
  isVillageApplied.value = false;
  selectedIssue.value = null;
  selectedArea.value = null;
  selectedGpKey.value = "";
  selectedVillageKey.value = "";
}

function onGpChange() {
  isVillageApplied.value = false;
  selectedIssue.value = null;
  selectedArea.value = null;
  selectedVillageKey.value = "";
}

function resetView() {
  selectedDistrictKey.value = "";
  selectedTalukaKey.value = "";
  selectedGpKey.value = "";
  selectedVillageKey.value = "";
  selectedIssue.value = null;
  selectedArea.value = null;
  isVillageApplied.value = false;

  if (viewerRef.value) {
    viewerRef.value.entities.removeAll();
  }

  flyToMaharashtra();
}

onMounted(async () => {
  const viewer = new Cesium.Viewer("cesiumContainer", {
    animation: false,
    timeline: false,
    baseLayerPicker: false,
    sceneModePicker: false,
    navigationHelpButton: false,
    homeButton: false,
    geocoder: false,
    terrain: Cesium.Terrain.fromWorldTerrain()
  });

  viewerRef.value = viewer;

  viewer.imageryLayers.removeAll();
  const arcGisProvider = await Cesium.ArcGisMapServerImageryProvider.fromUrl(
    "https://services.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer"
  );
  viewer.imageryLayers.addImageryProvider(arcGisProvider);

  flyToMaharashtra();

  const response = await fetch("http://localhost:8080/areas");
  const data = await response.json();
  allAreas.value = Array.isArray(data) ? data : [];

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
</script>

<style scoped>
.layout-root {
  position: relative;
  width: 100vw;
  height: 100vh;
  background: linear-gradient(180deg, #f2f5f8 0%, #e8edf3 100%);
  color: #1b2a39;
  font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
  overflow: hidden;
}

.page-header {
  position: absolute;
  top: 12px;
  left: 16px;
  right: 16px;
  z-index: 22;
}

.page-header h1 {
  margin: 0 0 8px;
  text-align: center;
  font-size: 28px;
  letter-spacing: 0.2px;
  color: #22384a;
}

.card-panel {
  background: rgba(255, 255, 255, 0.82);
  border: 1px solid rgba(222, 232, 241, 0.9);
  border-radius: 16px;
  box-shadow: 0 10px 30px rgba(25, 56, 82, 0.14);
  backdrop-filter: blur(10px);
}

.top-bar {
  display: flex;
  gap: 10px;
  padding: 10px;
}

.filter-item {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.filter-item label {
  font-size: 12px;
  font-weight: 600;
  color: #4a6278;
}

.filter-item select {
  width: 100%;
  border: 1px solid #d6e1ea;
  border-radius: 10px;
  padding: 9px 10px;
  background: #f8fbff;
  color: #1f3346;
  font-size: 14px;
  outline: none;
}

.filter-item select:disabled {
  background: #eef3f8;
  color: #8a9bad;
}

.filter-actions {
  display: flex;
  align-items: end;
  gap: 8px;
}

.btn {
  border: 1px solid transparent;
  border-radius: 10px;
  padding: 10px 14px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.btn.apply {
  background: #1d8f4a;
  color: #ffffff;
}

.btn.apply:disabled {
  background: #8cb9a0;
  cursor: not-allowed;
}

.btn.reset {
  background: #f3f6fa;
  border-color: #c9d8e5;
  color: #2f4a62;
}

.map-wrap {
  position: absolute;
  top: 126px;
  left: 340px;
  right: 340px;
  bottom: 16px;
  z-index: 8;
  overflow: hidden;
}

.map-header {
  position: absolute;
  top: 10px;
  left: 12px;
  z-index: 10;
  background: rgba(255, 255, 255, 0.86);
  border-radius: 10px;
  padding: 8px 12px;
  border: 1px solid rgba(218, 231, 243, 0.95);
}

.map-header h3 {
  margin: 0;
  font-size: 14px;
}

#cesiumContainer {
  width: 100%;
  height: 100%;
}

.left-panel,
.right-panel {
  position: absolute;
  top: 126px;
  bottom: 16px;
  width: 312px;
  z-index: 12;
  padding: 16px;
  overflow-y: auto;
}

.left-panel {
  left: 16px;
}

.right-panel {
  right: 16px;
}

.left-panel h2,
.right-panel h2 {
  margin: 0 0 10px;
  font-size: 18px;
  letter-spacing: 0.2px;
}

.panel-subtitle {
  margin: 0 0 14px;
  color: #577086;
  font-size: 12px;
}

.issue-chip {
  width: 100%;
  margin-bottom: 8px;
  padding: 10px 12px;
  border: 1px solid #d8e4ee;
  border-radius: 10px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #f8fbff;
  color: #1f3346;
  cursor: pointer;
  transition: background 0.2s ease, border-color 0.2s ease, transform 0.2s ease;
}

.issue-chip:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.issue-chip span {
  color: #2c5f95;
  font-weight: 600;
}

.issue-chip:hover {
  border-color: #84a8c9;
  background: #eef5fb;
  transform: translateY(-1px);
}

.issue-chip.active {
  background: #e7f2ff;
  border-color: #4e87b8;
}

.issue-chip.neutral {
  border-color: #a6c2d9;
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

.right-panel b {
  color: #4f687d;
}

.details-title {
  margin-top: 18px;
}

.scorecard {
  margin-bottom: 12px;
  padding: 12px;
  border: 1px solid #dbe5ee;
  border-radius: 12px;
  background: #f8fbff;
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

@media (max-width: 1024px) {
  .top-bar {
    flex-wrap: wrap;
  }

  .page-header h1 {
    font-size: 24px;
  }

  .filter-item {
    flex: 1 1 calc(50% - 8px);
  }

  .filter-actions {
    flex: 1 1 100%;
    justify-content: flex-end;
  }

  .map-wrap {
    left: 16px;
    right: 16px;
    top: 248px;
    bottom: 316px;
  }

  .left-panel,
  .right-panel {
    width: calc(50% - 24px);
    top: auto;
    bottom: 16px;
    height: 280px;
  }
}

@media (max-width: 860px) {
  .top-bar {
    padding: 8px;
  }

  .page-header {
    left: 10px;
    right: 10px;
  }

  .page-header h1 {
    font-size: 21px;
  }

  .filter-item {
    flex: 1 1 100%;
  }

  .filter-actions {
    justify-content: stretch;
  }

  .filter-actions .btn {
    flex: 1;
  }

  .map-wrap {
    top: 488px;
    left: 10px;
    right: 10px;
    bottom: 312px;
  }

  .left-panel,
  .right-panel {
    width: calc(100% - 20px);
    left: 10px;
    right: 10px;
    max-height: 136px;
  }

  .left-panel {
    bottom: 156px;
  }

  .right-panel {
    bottom: 10px;
  }
}
</style>