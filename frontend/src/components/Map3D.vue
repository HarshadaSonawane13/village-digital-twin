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
        <span>{{ issue.meta }}</span>
      </button>

      <p v-if="!isVillageApplied" class="empty">Select filters and click Apply to load village issues.</p>
      <p v-else-if="issueItems.length === 0" class="empty">No issues reported for this village selection.</p>
    </aside>

    <main class="map-wrap card-panel">
      <div class="map-header">
        <h3>{{ mapHeaderTitle }}</h3>
      </div>
      <div id="cesiumContainer"></div>
      <div
        v-if="villageTooltip.visible"
        class="village-tooltip"
        :style="{ left: `${villageTooltip.left}px`, top: `${villageTooltip.top}px` }"
      >
        <p class="village-tooltip-title">{{ villageTooltip.name }}</p>
        <p class="village-tooltip-text">Population: {{ villageTooltip.population }}</p>
      </div>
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
const issueLocations = ref({});
const issueCounts = ref({});
const facilitiesData = ref([]);
const isVillageApplied = ref(false);
const markerHoverHandlerRef = ref(null);
const villageTooltip = ref({
  visible: false,
  left: 0,
  top: 0,
  name: "",
  population: ""
});
let villageMarker = null;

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
  // 🔥 USE ISSUE COUNTS DIRECTLY FROM API (NOT CALCULATED FROM AREAS)
  const counts = issueCounts.value || {};
  
  return Object.entries(counts)
    .filter(([, count]) => count > 0)
    .map(([label, count]) => ({
      label,
      count,
      meta: count === 1 ? "1 household" : `${count} households`
    }))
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

function highlightIssue(issueName, areas) {
  const viewer = viewerRef.value;
  if (!viewer) {
    return;
  }

  // Remove previous issue houses
  viewer.entities.values
    .filter((entity) => entity.name === "issue-house-walls" || entity.name === "issue-house-roof" || entity.name === "issue-house-marker")
    .forEach((entity) => viewer.entities.remove(entity));

  if (!issueName) {
    return;
  }

  const issueText = String(issueName);
  const coords = Array.isArray(issueLocations.value?.[issueText])
    ? issueLocations.value[issueText]
    : [];

  coords.forEach((c) => {
    const lat = Number(c?.lat);
    const lng = Number(c?.lng);
    if (!Number.isFinite(lat) || !Number.isFinite(lng)) {
      return;
    }
    drawAffectedHouse(lat, lng, issueText);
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
  if (!viewer) {
    return;
  }

  // 🔥 CLEAR ALL ENTITIES INCLUDING ISSUE SQUARES
  viewer.entities.removeAll();

  if (!isVillageApplied.value || !selectedVillage.value) {
    return;
  }

  const areas = villageAreas.value;
  addVillageMarker(selectedVillage.value);
  renderFacilities(facilitiesData.value);

  if (selectedIssue.value) {
    highlightIssue(selectedIssue.value);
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
  highlightIssue(issue);

  const viewer = viewerRef.value;
  if (!viewer) return;

  if (issue) {
    // Hide facility markers when an issue is selected
    clearFacilityShapes();
  } else {
    // Restore facility markers when no issue is selected
    renderFacilities(facilitiesData.value);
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
    facilitiesData.value = Array.isArray(payload?.facilities) ? payload.facilities : [];
  } catch (error) {
    console.error("Failed to fetch village data:", error);
    allAreas.value = [];
    issueLocations.value = {};
    issueCounts.value = {};
    facilitiesData.value = [];
  }

  selectedIssue.value = null;
  selectedArea.value = null;
  viewerRef.value.entities.removeAll();
  isVillageApplied.value = true;
  flyToVillage();
  renderSceneData();
  renderFacilities(facilitiesData.value);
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
  selectedIssue.value = null;
  selectedArea.value = null;

  if (viewerRef.value) {
    viewerRef.value.entities.removeAll();
  }

  if (selectedVillage.value) {
    isVillageApplied.value = true;
    createVillageMarker(selectedVillage.value);
    flyToVillage();
    return;
  }

  isVillageApplied.value = false;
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
  const payload = await response.json();
  allAreas.value = Array.isArray(payload?.areas) ? payload.areas : [];
  issueLocations.value = payload?.issue_locations || {};
  issueCounts.value = payload?.issue_counts || {};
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

.village-tooltip {
  position: absolute;
  z-index: 30;
  pointer-events: none;
  transform: translate(-50%, calc(-100% - 22px));
  min-width: 260px;
  max-width: 320px;
  padding: 16px 20px;
  border-radius: 16px;
  background: #f7f8fa;
  box-shadow: 0 10px 26px rgba(0, 0, 0, 0.18);
  border: 1px solid rgba(210, 214, 220, 0.95);
}

.village-tooltip::after {
  content: "";
  position: absolute;
  left: 50%;
  bottom: -10px;
  width: 18px;
  height: 18px;
  transform: translateX(-50%) rotate(45deg);
  background: #f7f8fa;
  border-right: 1px solid rgba(210, 214, 220, 0.95);
  border-bottom: 1px solid rgba(210, 214, 220, 0.95);
}

.village-tooltip-title {
  margin: 0;
  font-size: 40px;
  line-height: 1;
  font-weight: 800;
  letter-spacing: 0.8px;
  color: #0a3760;
  text-transform: uppercase;
}

.village-tooltip-text {
  margin: 12px 0 0;
  font-size: 22px;
  line-height: 1.2;
  color: #34363b;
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