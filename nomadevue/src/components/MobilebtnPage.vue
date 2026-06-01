
<script setup>
import { ref, onMounted } from 'vue'

//=================================
//      Get api mobile button
//=================================
const mobileButtons = ref([])
const fetchMobileBtns = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/mobilebtn')
    if (res.ok) {
      mobileButtons.value = await res.json()
    }
  } catch (err) {
    console.error("Error fetching mobile buttons:", err)
  }
}

onMounted(fetchMobileBtns)
</script>

<template>
<div class="btn-2-hide box-2-btn hide-filter">
  <button
    v-for="btn in mobileButtons"
    :key="btn.Text"
    :class="btn.Class"
    :style="btn.Style"
  >
    {{ btn.Text }}
    <span class="tooltip-text">{{ btn.Tooltip }}</span>
  </button>
  <div></div>
  <button class="dropdown-btn dropdown-btn-l">
    <i class="fa-solid fa-angle-down"></i>
  </button>

</div>
</template>

