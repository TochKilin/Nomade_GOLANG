
<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

//=================================
//        Get api language
//=================================
const isshow = ref(false)
const searchContainer = ref(null)
const dropropdownData = ref({ Sections: [] })

//=================================
//        show dropdown
//=================================
const HandleFocus = () => {
  isshow.value = true
}

//=================================
//        close dropdown
//=================================
const handleclickoutside = (event) => {
  if (searchContainer.value && !searchContainer.value.contains(event.target)) {
    isshow.value = false
  }
}

//=================================
//        Get api search dropdown
//=================================
const fetchsearchData = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/searchdropdown')
    if (res.ok) {
      dropropdownData.value = await res.json()
    }
  } catch (err) {
    console.error("Error fetching search filters:", err)
  }
}

onMounted(() => {
  document.addEventListener('click', handleclickoutside)
  fetchsearchData()
})

onUnmounted(() => {
  document.removeEventListener('click', handleclickoutside)
})
</script>

<template>
<div class="search-container tooltip-container" id="search-container-inner" ref="searchContainer">
  <input
    type="text"
    placeholder="Search or filter"
    class="f-w-800 curser-cell"
    autocomplete="off"
    @focus="HandleFocus"
  />
<div v-if="!isshow" class="plus-icon tooltip-container" id="iconplus" style="display: flex;">
  <i class="fa-solid fa-plus"></i>
</div>
<div class="search-dropdown" :class="{ 'show': isshow }" id="search-dropdown">
  <template v-for="(section, i) in dropropdownData.Sections" :key="i">
  <div class="column">
    <p 
      v-for="(item, j) in section.Items" 
      :key="j" 
      class="filter-item" 
      :data-label="item.Label"
    >
      <span class="emoji">{{ item.Emoji }}</span> {{ item.Label }}
    </p>
  </div>
  <div v-if="i < dropropdownData.Sections.length - 1" class="line-dropdown"></div>   
  </template>
</div>
</div>
</template>

