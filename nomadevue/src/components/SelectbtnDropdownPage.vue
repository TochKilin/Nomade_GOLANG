<script setup>
import { ref, onMounted } from 'vue'

//=================================
//        Get api nomadescore
//=================================
const selectedview  = ref('Grid view')
const selectedscore = ref('Nomad Score')
const config = ref(null)
const fetchConfig = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/selectdropdown')
    if (res.ok) {
      config.value = await res.json()
    }
  } catch (err) {
    console.error("Error:", err)
  }
}

onMounted(fetchConfig)
</script>

<template>
<div class="right-btn-4" v-if="config">
<button class="btn-outline f-w-800 tooltip-container btn-hide-filter-bar compare-show g-mobile">
  {{ config.Compare.Text }}
  <span class="tooltip-text">{{ config.Compare.Tooltip }}</span>
</button>
<div class="select-group" tabindex="0">
  <button class="btn-outline btn-outline-h f-w-800 tooltip-container btn-hide-filter-bar btn-zindex btn-outline-1 g-mobile">
    {{ selectedview }}
    <span class="tooltip-text">{{ config.ViewOption.Tooltip }}</span>
  </button>
<ul class="menu-list menu-list-grid">
  <li
    v-for="item in config.ViewOption.Items"
    :key="item.Text"
    :class="{ selected: selectedview === item.Text }"
    @click="selectedview = item.Text"
  >
    {{ item.Text }}
  </li>
</ul>
</div>
<div class="select-group tooltip-container btn-outline-1" tabindex="0">
<div class="select-wrapper">
<button class="nomad-select-score btn-hide-filter-bar">
  {{ selectedscore }}
</button>
<span class="tooltip-text">{{ config.ScoreOption.Tooltip }}</span>
<ul class="menu-list">
  <template v-for="section in config.ScoreOption.Sections" :key="section.Title">
    <li v-if="section.Title" class="section-title">{{ section.Title }}</li>
    <li
      v-for="item in section.Items"
      :key="item.Text"
      :class="{ selected: selectedscore === item.Text }"
      @click="selectedscore = item.Text"
    >
      {{ item.Text }}
    </li>
  </template>
  <li class="menu-footer menu-footer-none">
    <i class="fa-solid fa-angle-down"></i>
  </li>
</ul>
</div>
  <button class="dropdown-btn btn-hide-filter-bar">
    <i class="fa-solid fa-angle-down"></i>
  </button>
</div>
<button class="btn-red f-w-800 tooltip-container" id="joinnomad">
  {{ config.JoinBtn.Text }}
  <i class="fa-solid fa-arrow-right"></i>
</button>
</div>
</template>



