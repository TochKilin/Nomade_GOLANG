Code snippet
<script setup>
import { ref, onMounted } from 'vue'

//=================================
//        Get api footer
//=================================
const footerData = ref(null)
const isopen = ref(false)
const fetchFooterData = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/footer')
    if (res.ok) {
      const data = await res.json()
      footerData.value = data
      isopen.value = data.Active 
    }
  } catch (err) {
    console.error("Error fetching footer data:", err)
  }
}

const closfooter = () => {
  isopen.value = false
}

onMounted(fetchFooterData)
</script>

<template>
  <div v-if="isopen" class="bottom-bar">
    <span>{{ footerData.Text }}</span>
    <a :href="footerData.ButtonURL" class="join-btn-small">
      {{ footerData.ButtonText }}
    </a>
    <span class="close-bar" @click="closfooter">&times;</span>
  </div>
</template>

