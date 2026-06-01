<script setup>
import { ref, onMounted } from 'vue'

defineProps({
  visible: Boolean
})
//=================================
//        Get api Filterbtn
//=================================
const emit = defineEmits(['toggle']);
const FilterbtnData = ref({})
const fetchFilterData = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/filterbtn')
    if (res.ok) {
      FilterbtnData.value = await res.json()
    }
  } catch (err) {
    console.error("Error fetching filter button:", err)
  }
}

onMounted(fetchFilterData)
</script>

<template>
  <button class="btn-filter f-w-800" 
  id="filter-btn" 
  @click="emit('toggle')"

  style="position: relative;">
    {{ FilterbtnData.Label }}
    <span 
      v-if="visible" 
      id="remote-tooltip" 
      class="custom-tooltip-style"
      style="display: block;" 
    >
      {{ FilterbtnData.Tooltip }}
    </span>
  </button>
</template>
