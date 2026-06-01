<script setup>
import { ref, onMounted } from 'vue'

//=================================
//        Get api three card
//=================================
const pressCards = ref([])
const API_BASE = "http://localhost:8080"
const fetchPressData = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/carddes')
    if (res.ok) {
      pressCards.value = await res.json()
    }
  } catch (err) {
    console.error("Error fetching press data:", err)
  }
}

onMounted(fetchPressData)
</script>
<template>
<div class="box-3">
  <div class="box-3-sub">
    <div 
      v-for="(item, index) in pressCards" 
      :key="index" 
      :class="['card', item.Class]"
    >
      <p class="quote">"{{ item.Quote }}"</p>
      <div class="logo-card-3">
        <img :src="API_BASE+item.Img" :alt="item.Alt">
      </div>
    </div>
  </div>
</div>
</template>

