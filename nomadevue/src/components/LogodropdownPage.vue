<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

//=================================
//        show dropdown
//=================================
const isshow = ref(false)
const dropdownref = ref(null)
const popupSections = ref([])

const toggledropdown = () => {
  isshow.value = !isshow.value
}

//=================================
//        close dropdown
//=================================
const handleclickoutside = (event) => {
  if (dropdownref.value && !dropdownref.value.contains(event.target)) {
    isshow.value = false
  }
}

//=================================
//        Get api dropdown
//=================================
const fetchDropdown = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/logodropdown')
    if (res.ok) {
      popupSections.value = await res.json()
    }
  } catch (err) {
    console.error("Failed to fetch dropdown:", err)
  }
}

onMounted(() => {
  document.addEventListener('click', handleclickoutside)
  fetchDropdown()
})

onUnmounted(() => {
  document.removeEventListener('click', handleclickoutside)
})

const emit = defineEmits(['hover-on', 'hover-off'])
</script>

<template>
<div class="logo-dropdown" ref="dropdownref">
  <div class="logo-circle" 
  @click="toggledropdown"
  @mouseenter="emit('hover-on')"
  @mouseleave="emit('hover-off')"
  >
    <i class="fa-solid fa-map"></i>
  </div>
  <i class="fa-solid fa-angle-down" :class="{ 'rotate': isshow }"></i>
  <div class="nomad-popup" v-if="isshow" >
    <div v-for="(group, tittle) in popupSections" :key="tittle">
      <div v-if="group.Section" class="popup-header-dropdown">
        {{ group.Section }}
      </div>

    <div class="popup-grid">
        <div 
          v-for="(item, title) in group.Items" 
          :key="title" 
          :href="item.URL" 
          class="popup-item"
        >
          {{ item.Text }}
          <span v-if="item.Badge" class="badge-new">{{ item.Badge }}</span>
      </div>
    </div>
    </div>
  </div>
</div>
</template>

