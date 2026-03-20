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
      <p><b>Category:</b> {{ selectedArea.category }}</p>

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

  // 🔥 CLEAR OLD ENTITIES
  viewer.entities.removeAll();

  allAreas.value.forEach(area => {

    if (type !== "all" && area.category !== type) return;

    let color = Cesium.Color.YELLOW;

    if (area.category === "underdeveloped") {
      color = Cesium.Color.RED;
    } else if (area.category === "developed") {
      color = Cesium.Color.GREEN;
    }

    viewer.entities.add({
      name: area.area_id,

      position: Cesium.Cartesian3.fromDegrees(
        area.coordinates[0][0],
        area.coordinates[0][1],
        area.population * 5
      ),

      box: {
        dimensions: new Cesium.Cartesian3(
          120,
          120,
          area.population * 15
        ),
        material: color.withAlpha(0.85),
        outline: true,
        outlineColor: Cesium.Color.BLACK
      },

      properties: area
    });

  });
};

onMounted(async () => {

  Cesium.Ion.defaultAccessToken = "YOUR_TOKEN";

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

  // 🔥 INITIAL LOAD
  applyFilter("all");

  // 🔥 CLICK HANDLER
  const handler = new Cesium.ScreenSpaceEventHandler(viewer.scene.canvas);

  handler.setInputAction((click) => {

    const picked = viewer.scene.pick(click.position);

    if (picked && picked.id) {
      const area = picked.id.properties.getValue();
      selectedArea.value = area;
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

/* 🔷 SIDE PANEL */
.side-panel {
  position: absolute;
  top: 20px;
  right: 20px;

  width: 260px;
  padding: 15px;

  background: rgba(0, 0, 0, 0.75);
  color: white;

  border-radius: 12px;
  box-shadow: 0 0 10px rgba(0,0,0,0.5);
}

/* 🔷 FILTERS */
.filters {
  position: absolute;
  top: 20px;
  left: 20px;
}

.filters button {
  margin: 5px;
  padding: 8px 12px;
  border: none;
  background: #333;
  color: white;
  border-radius: 6px;
  cursor: pointer;
}

.filters button:hover {
  background: #555;
}
</style>