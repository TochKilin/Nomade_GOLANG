<script setup>
import { ref } from "vue";
import "@/assets/main.css"
import HeadersectionPage from "./components/HeadersectionPage.vue";
import CurvePage from "./components/CurvePage.vue";
import CarddesPage from "./components/CarddesPage.vue";
import LogodropdownPage from "./components/LogodropdownPage.vue";
import FilterbtnPage from "./components/FilterbtnPage.vue";
import SearchdropdownPage from "./components/SearchdropdownPage.vue";
import SelectbtnDropdownPage from "./components/SelectbtnDropdownPage.vue";
import MobilebtnPage from "./components/MobilebtnPage.vue";
import CardcityPage from "./components/CardcityPage.vue";
import SidebarleftmenuPage from "./components/SidebarleftmenuPage.vue";
import FooterbarPage from "./components/FooterbarPage.vue";
import PopupPage from "./components/PopupPage.vue";

const istooltipvisible = ref(false)
const isopen = ref(false)
const showtooltip = () => istooltipvisible.value = true
const hidetooltip = () => istooltipvisible.value = false
const toggleSidebar = () => {
  isopen.value = !isopen.value
}

const closeSidebar = () => {
  isopen.value = false
}

</script>

<template>
  <div class="left-layout" id="left-layout">
    <HeadersectionPage/>
    <CurvePage/>
    <CarddesPage/>
  </div>

  <div class="filter-bar">
    <div class="left-menu">
      <LogodropdownPage 
        @hover-on="showtooltip"
        @hover-off="hidetooltip"
      />
      <FilterbtnPage 
      :visible="istooltipvisible" 
      @toggle="toggleSidebar"
      />
       
      <SearchdropdownPage/>
    </div>
    <SelectbtnDropdownPage/>
  </div>
  <MobilebtnPage/>
  <CardcityPage/>
  <SidebarleftmenuPage :key="isopen ? 'open' : 'closed'" :visible="isopen" @close="closeSidebar"/>
    <PopupPage/>
  <FooterbarPage/>
</template>