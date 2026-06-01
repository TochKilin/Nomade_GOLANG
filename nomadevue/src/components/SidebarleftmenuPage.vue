<script setup>
import { ref, watch, onMounted, onUnmounted } from "vue"

const props = defineProps({
  visible: Boolean,
  email: String
})

//=================================
//        Get api sidebar left
//=================================
const emit = defineEmits(["close"])
const sidebarData = ref({ Sections: [] })
const fetchSidebar = async () => {
  const res = await fetch('http://localhost:8080/api/sidebarlef')
  sidebarData.value = await res.json()
  console.log(sidebarData.value)
}

//=================================
//        open sidebar
//=================================
onMounted(() => {
  fetchSidebar()
  document.addEventListener("keydown", handleKeydown)
  if (props.visible) document.body.classList.add("sidebar-open")
})

watch(() => props.visible, (val) => {
  document.body.classList.toggle("sidebar-open", val)
})

//=================================
//        close
//=================================
function handleKeydown(e) {
  if (e.key === "Escape" && props.visible) emit("close")
}

onUnmounted(() => {
  document.removeEventListener("keydown", handleKeydown)
  document.body.classList.remove("sidebar-open")
})
</script>

<template>
<Transition name="fade">
<div v-if="visible" class="filter-overlay" @click="emit('close')" />
</Transition>
<Transition name="slide">
<div v-if="visible" id="filter-sidebar" class="filter-sidebar">
  <template v-for="(section, i) in sidebarData.Sections" :key="i">
    <div class="header-title filter-sidebar-mobile">{{ section.Title }}</div>
    <template v-for="(group, j) in section.Groups" :key="j">
      <div v-if="group.Type === 'grid-2'" class="grid-2 filter-sidebar-mobile">
        <button v-for="(item, k) in group.Items" :key="k" class="filter-option border-raduis-12 t-align-c curser-cell">
          {{ item.Emoji }} {{ item.Label }}
        </button>
      </div>
      <div v-else-if="group.Type === 'grid-3'" class="filter-grid filter-sidebar-mobile">
        <button v-for="(item, k) in group.Items" :key="k" class="filter-option curser-cell">
          {{ item.Emoji }} {{ item.Label }}
        </button>
      </div>
      <div v-else-if="group.Type === 'grid-5'" class="grid-5-item filter-sidebar-mobile">
        <div v-for="(item, k) in group.Items" :key="k" class="grid-item curser-cell">
          {{ item.Emoji }} {{ item.Label }}
        </div>
      </div>
      <div v-else-if="group.Type === 'grid-6'" class="filter-grid-6 filter-sidebar-mobile">
        <button v-for="(item, k) in group.Items" :key="k" class="filter-option h-8-btn curser-cell">
          {{ item.Label }}
        </button>
      </div>
      <div v-else-if="group.Type === 'grid-8'" class="filter-grid-8 filter-sidebar-mobile">
        <button v-for="(item, k) in group.Items" :key="k" class="filter-option h-8-btn curser-cell">
          {{ item.Emoji }}<br />{{ item.Label }}
        </button>
      </div>
      <div v-else-if="group.Type === 'grid-10'" class="filter-grid-10 filter-sidebar-mobile">
        <button v-for="(item, k) in group.Items" :key="k" class="filter-option h-8-btn curser-cell">
          {{ item.Label }}
        </button>
      </div>
      <div v-else-if="group.Type === 'passport-select'" class="ingput-4 filter-sidebar-mobile">
        <template v-for="(select, si) in group.Selects" :key="si">
          <div v-if="si > 0" class="plus-saper">+</div>
          <div class="select-container">
            <select class="input-box">
              <option disabled selected>{{ select.Placeholder }}</option>
              <option v-for="(opt, oi) in select.Options" :key="oi" :value="opt.Value">
                {{ opt.Label }}
              </option>
            </select>
          </div>
        </template>
      </div>
    </template>
  </template>
  <div class="footer-action">
    <button class="show-result-btn" @click="emit('close')">Show results</button>
  </div>
</div>
</Transition>
</template>