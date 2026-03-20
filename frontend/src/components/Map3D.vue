<template>
  <div id="cesiumContainer" v-show="loaded"></div>
</template>

<script setup>
import { onMounted, ref } from "vue";
import * as Cesium from "cesium";

const loaded = ref(false);

onMounted(async () => {

  Cesium.Ion.defaultAccessToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJqdGkiOiIzMjUwYzliZS03YWE1LTQwNjEtOGU3ZC0yNThkNzhiOWFlNTQiLCJpZCI6NDA1NTkwLCJpYXQiOjE3NzM4MzMzODR9.8rxleZ8RTzrcBN0Mep2CoOu1lBOT-doEheRMnW88R44";

  const viewer = new Cesium.Viewer("cesiumContainer", {
    animation: false,
    timeline: false,
    baseLayerPicker: false,
    sceneModePicker: false,
    navigationHelpButton: false,
    homeButton: false,
    geocoder: false,

    // 🔥 REMOVE BLUE COLOR
    globe: new Cesium.Globe(Cesium.Ellipsoid.WGS84)
  });

  // 🔥 make globe transparent initially
  viewer.scene.globe.baseColor = Cesium.Color.BLACK;

  // 🔥 REMOVE DEFAULT LAYER
  viewer.imageryLayers.removeAll();

  // 🔥 LOAD SATELLITE FIRST (IMPORTANT)
  const imageryProvider = await Cesium.createWorldImageryAsync({
    style: Cesium.IonWorldImageryStyle.AERIAL
  });

  viewer.imageryLayers.addImageryProvider(imageryProvider);

  // 🔥 NOW SHOW VIEWER (after load)
  loaded.value = true;

  // 🔥 STOP MOVEMENT
  viewer.scene.screenSpaceCameraController.inertiaSpin = 0;
  viewer.scene.screenSpaceCameraController.inertiaTranslate = 0;
  viewer.scene.screenSpaceCameraController.inertiaZoom = 0;

  // 🔥 FIX CAMERA
  viewer.camera.setView({
    destination: Cesium.Cartesian3.fromDegrees(73.123, 19.123, 800),
    orientation: {
      heading: 0,
      pitch: Cesium.Math.toRadians(-90),
      roll: 0
    }
  });

});
</script>

<style>
#cesiumContainer {
  width: 100vw;
  height: 100vh;
}
</style>