<script setup>
import { ref, onMounted } from 'vue'

//=================================
//       Get api header
//=================================
const headerData = ref(null)
const email = ref("")
const API_BASE = "http://localhost:8080"
const fetchHeader = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/header')
    if (res.ok) headerData.value = await res.json()
  } catch (err) {
    console.error("Error:", err)
  }
}

onMounted(fetchHeader)
</script>

<template>
<div class="video-box" id="video-box" v-if="headerData">
<div class="container">
<div class="v-contaner">
<div class="leave-wrap">
  <img :src="API_BASE + headerData.Badge.Laurel" class="leave-bg" alt="badge-background" />
  <div class="leave-text">
    <span class="title">{{ headerData.Badge.Title }}</span>
    <span class="stars">{{ headerData.Badge.Stars }}</span>
    <span class="year">{{ headerData.Badge.Year }}</span>
  </div>
</div>
<h1>{{ headerData.Hero.Title }}</h1>
<p class="subtitle">{{ headerData.Hero.Subtitle }}</p>
<div class="user">
<img
  v-for="user in headerData.Users"
  :key="user.Img"
  :src="API_BASE + user.Img"
  :alt="user.Alt"
/>
<span class="more-user">{{ headerData.MoreUser }}</span>
</div>
<ul class="feature">
  <li
    v-for="item in headerData.Features"
    :key="item.text"
    :class="{ 'text-none': item.hidden }"
  >
    {{ item.Emoji }} <u>{{ item.Text }}</u>
  </li>
</ul>
</div>
<div class="bg-card">
  <div class="video-preview">
    <img :src="API_BASE + headerData.Card.Thumbnail" alt="" />
    <div class="play-btn"></div>
  </div>
  <div class="card-body">
    <input
      v-model="email"
      type="email"
      :placeholder="headerData.Card.Placeholder"
    />
    <button class="btn-join" id="btn-join">
      {{ headerData.Card.BtnText }}
    </button>
    <p class="footer-text">{{ headerData.Card.FooterText }}</p>
  </div>
</div>
</div>
<video autoplay muted loop playsinline class="bg-video">
<source :src="API_BASE + headerData.Card.BgVideo" type="video/mp4" />
</video>
</div>
</template>



