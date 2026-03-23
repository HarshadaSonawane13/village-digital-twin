<template>
  <div class="container">

    <!-- 🔷 MAP -->
    <div id="cesiumContainer"></div>

    <!-- 🔷 FILTERS -->
    <div class="filters">
      <button @click="applyFilter('all')">All</button>
      <button @click="applyFilter('underdeveloped')">Underdeveloped</button>
      <button @click="applyFilter('developed')">Developed</button>
    </div>

    <!-- 🔷 SIDE PANEL -->
    <div class="side-panel" v-if="selectedArea">
      <h2>Area Details</h2>

      <p><b>ID:</b> {{ selectedArea.area_id }}</p>
      <p><b>Population:</b> {{ selectedArea.population }}</p>

      <p>
        <b>Category:</b>
        <span :class="'badge ' + selectedArea.category">
          {{ selectedArea.category }}
        </span>
      </p>

      <p><b>Water:</b> {{ selectedArea.water }}</p>
      <p><b>Drainage:</b> {{ selectedArea.drainage }}</p>
      <p><b>Road:</b> {{ selectedArea.road }}</p>
      <p><b>Cleanliness:</b> {{ selectedArea.cleanliness }}</p>
    </div>

  </div>
</template>

<script setup>
import { onMounted, ref } from "vue";
import * as Cesium from "cesium";

const selectedArea = ref(null);
const viewerRef = ref(null);
const allAreas = ref([]);

// 🔥 APPLY FILTER FUNCTION
const applyFilter = (type) => {

  const viewer = viewerRef.value;
  viewer.entities.removeAll();

  allAreas.value.forEach(area => {

    if (type !== "all" && area.category !== type) return;

    let color = Cesium.Color.YELLOW;

    if (area.category === "underdeveloped") {
      color = Cesium.Color.RED;
    } else if (area.category === "developed") {
      color = Cesium.Color.GREEN;
    }

    // 🔥 FIX SIZE
    const height = Math.max(20, area.population * 5);

    // 🔥 OFFSET TO AVOID OVERLAP
    const offset = (Math.random() - 0.5) * 0.0003;

    viewer.entities.add({
      name: area.area_id,

      position: Cesium.Cartesian3.fromDegrees(
        area.coordinates[0][0] + offset,
        area.coordinates[0][1] + offset,
        height / 2
      ),

      box: {
        dimensions: new Cesium.Cartesian3(
          40,   // width
          40,   // depth
          height
        ),
        material: color.withAlpha(0.65),
        outline: false
      },

      properties: area
    });

  });
};

onMounted(async () => {

  Cesium.Ion.defaultAccessToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJqdGkiOiIzMjUwYzliZS03YWE1LTQwNjEtOGU3ZC0yNThkNzhiOWFlNTQiLCJpZCI6NDA1NTkwLCJpYXQiOjE3NzM4MzMzODR9.8rxleZ8RTzrcBN0Mep2CoOu1lBOT-doEheRMnW88R44";

  const viewer = new Cesium.Viewer("cesiumContainer", {
    animation: false,
    timeline: false,
    baseLayerPicker: false,
    sceneModePicker: false,
    navigationHelpButton: false,
    homeButton: false,
    geocoder: false
  });

  viewerRef.value = viewer;

  // 🔥 BETTER 3D LOOK
  viewer.scene.globe.enableLighting = true;
  viewer.scene.highDynamicRange = true;

  // 🔥 REMOVE DEFAULT
  viewer.imageryLayers.removeAll();

  const imageryProvider = await Cesium.createWorldImageryAsync({
    style: Cesium.IonWorldImageryStyle.AERIAL
  });

  viewer.imageryLayers.addImageryProvider(imageryProvider);

  // 🔥 CAMERA
  viewer.camera.setView({
    destination: Cesium.Cartesian3.fromDegrees(73.123, 19.123, 500),
    orientation: {
      heading: 0,
      pitch: Cesium.Math.toRadians(-90),
      roll: 0
    }
  });

  // 🔥 FETCH DATA
  const res = await fetch("http://localhost:8080/areas");
  const data = await res.json();

  allAreas.value = data;

  applyFilter("all");

  // 🔥 CLICK HANDLER
  const handler = new Cesium.ScreenSpaceEventHandler(viewer.scene.canvas);

  handler.setInputAction((click) => {
    const picked = viewer.scene.pick(click.position);

    if (picked && picked.id) {
      selectedArea.value = picked.id.properties.getValue();
    }
  }, Cesium.ScreenSpaceEventType.LEFT_CLICK);

});
</script>

<style>
.container {
  width: 100vw;
  height: 100vh;
  position: relative;
}

#cesiumContainer {
  width: 100%;
  height: 100%;
}

/* 🔷 MODERN GLASS PANEL */
.side-panel {
  position: absolute;
  top: 20px;
  right: 20px;

  width: 260px;
  padding: 18px;

  background: rgba(20, 20, 20, 0.6);
  backdrop-filter: blur(14px);

  border-radius: 16px;
  border: 1px solid rgba(255,255,255,0.1);

  color: #fff;
  font-family: 'Segoe UI', sans-serif;

  box-shadow: 0 8px 30px rgba(0,0,0,0.5);
}

.side-panel h2 {
  font-size: 18px;
  margin-bottom: 10px;
  color: #00eaff;
}

.side-panel p {
  font-size: 13px;
  margin: 6px 0;
}

.side-panel b {
  color: #aaa;
}

/* 🔷 BADGES */
.badge {
  padding: 3px 8px;
  border-radius: 8px;
  font-size: 11px;
  margin-left: 6px;
}

.badge.developed {
  background: #00c853;
}

.badge.underdeveloped {
  background: #ff1744;
}

/* 🔷 FILTERS */
.filters {
  position: absolute;
  top: 20px;
  left: 20px;
}

.filters button {
  margin: 5px;
  padding: 10px 14px;

  border: none;
  border-radius: 10px;

  background: rgba(0,0,0,0.6);
  color: white;

  backdrop-filter: blur(6px);

  cursor: pointer;
  transition: 0.3s;
}

.filters button:hover {
  background: #00eaff;
  color: black;
}
</style>