<script setup>
import { ref, computed, onMounted, nextTick, watch } from 'vue'

//=================================
//        Get api all card
//=================================
const cardData = ref({ cards: [] })
const API_BASE = "http://localhost:8080"
const fetchCards = async () => {
  const res = await fetch('http://localhost:8080/api/cardcity')
  cardData.value = await res.json()
}

//=================================
//        type of card
//=================================
const adtype = ['ad', 'meetup', 'traveling', 'new_members', 'today_pick', 'chat']

const sortedcard = computed(() => {
  return [...cardData.value.cards].sort((a, b) => {
    const isAdA = adtype.includes(a.Type)
    const isAdB = adtype.includes(b.Type)
    return isAdA - isAdB
  })
})

//=================================
//        card hover
//=================================
const hovercardref = ref(null)
const hoverdata = ref({ Img: '', Name: '', Text: '', Privacy: '' })

const inithover = () => {
  const hovercard = hovercardref.value
  if (!hovercard) return
  let hidetimer = null
  const profileimage = document.querySelectorAll('.profile-item img')
  profileimage.forEach((img) => {
    img.addEventListener('mouseenter', () => {
      clearTimeout(hidetimer)
      const firstdata = img.getAttribute('data-hovercard')
      if (!firstdata) return
      try {
        const data = JSON.parse(firstdata)
        hoverdata.value = data
      } catch (e) {
         console.error(e) 
        return 
      }
      const rect = img.getBoundingClientRect()
      const cardWidth = 230
      hovercard.style.display = 'block'
      hovercard.style.top = `${rect.bottom + window.scrollY + 50}px`
      hovercard.style.left = `${rect.left + window.scrollX - (cardWidth / 2) + (rect.width / 2)}px`
      setTimeout(() => {
        hovercard.style.opacity = '1'
        hovercard.style.transform = 'translateY(0)'
      }, 10)
    })
    img.addEventListener('mouseleave', () => {
      hidetimer = setTimeout(hidecard, 300)
    })
  })
  hovercard.onmouseenter = () => clearTimeout(hidetimer)
  hovercard.onmouseleave = () => { hidetimer = setTimeout(hidecard, 300) }

  function hidecard() {
    hovercard.style.opacity = '0'
    hovercard.style.transform = 'translateY(10px)'
    setTimeout(() => { hovercard.style.display = 'none' }, 300)
  }
}

onMounted(async () => {
  await fetchCards()
  await nextTick()
  inithover()
})

watch(() => cardData.value, async () => {
  await nextTick()
  inithover()
}, { deep: true })
</script>

<template>
<div>
<div class="grid-container" id="grid_container">
  <template v-for="(card, index) in sortedcard" :key="index">
    <div v-if="card.Type === 'city'" class="city-card img-3-position" :class="card.Img" :data-id="card.Id">
      <div v-if="card.Popular" class="popular">popular</div>
      <div class="card-header">
        <span class="rank">{{ card.Rank }}</span>
        <span class="internet">
          <i class="fa-solid fa-wifi"></i>
          <span class="internet-number-mbps">
            <span class="number">{{ card.Mbps }}</span>
            <span class="internet-mbps">Mbps</span>
          </span>
        </span>
      </div>
      <div class="card-body">
        <h1>{{ card.City }}</h1>
        <p>{{ card.Country }}</p>
      </div>
      <div class="card-footer">
        <div class="weather">
          {{ card.Weather }} {{ card.Temp }}°
          <span class="top-number" :class="{ 'red-feel-top': card.FeelHot }">Feel {{ card.Feel }}°</span>
          {{ card.FeelIcon }}
          <span class="aqi" :class="{ 'hot-text-red': card.FeelHot }">{{ card.Aqi }}<span class="num">AQI</span></span>
        </div>
        <div class="price">{{ card.Price }} / mo<br /><span class="price-sub">FOR A NOMAD</span></div>
      </div>
      <div class="hover-overlay">
        <div class="overlay-header">
          <div class="tooltip-wrapper"><i class="fa-regular fa-heart heart-hover"></i></div>
          <div class="tooltip-wrapper">
            <i class="fa-solid fa-xmark tool-tip-hover"></i>
            <span class="tooltip">Hide this — it will come back if you filter or reload</span>
          </div>
        </div>
        <div class="state-list">
          <div v-for="(s, si) in card.Stats" :key="si" class="stat-item">
            <span>{{ s.Label }}</span>
            <div class="progress-bar"><div class="fill" :class="[s.Color, s.Width]"></div></div>
          </div>
          <div class="stat-item"><span class="tap-open">Tap to Open</span></div>
        </div>
      </div>
    </div>

    <div v-else-if="card.Type === 'ad'" class="ad-card ad-card-hover">
      <img :src="API_BASE+card.AdImg" alt="ad" />
      <div class="ad-content">
        <h1>{{ card.AdTitle }}</h1>
        <button class="btn-ad">{{ card.AdBtn }}</button>
      </div>
      <span>ad</span>
    </div>

    <div v-else-if="card.Type === 'meetup'" class="ad-card">
      <div class="meetup-w">
        <div class="m-scroll-area">
          <div class="text-center"><h1 class="m-next">{{ card.Title }}</h1></div>
          <div v-for="(item, mi) in card.Items" :key="mi" class="m-item">
            <img :src="API_BASE+item.Img" alt="meetup" class="m-thumb" />
            <div class="m-info">
              <p class="m-date">{{ item.Date }}</p>
              <div class="rs r-radius-12">{{ item.Rsvp }} RSVPS</div>
            </div>
          </div>
          <div class="meetup-footer"><button class="btn-see-more">See upcoming meetups</button></div>
        </div>
      </div>
    </div>

    <div v-else-if="card.Type === 'traveling' || card.Type === 'new_members'" class="ad-card">
      <div class="meetup-w">
        <div class="m-scroll-area">
          <div class="text-center sticky-bar"><h1 class="m-next">{{ card.Title }}</h1></div>
          <div class="travel-grid">
            <div v-for="(profile, pi) in card.Profiles" :key="pi" class="profile-item">
              <img
                :src="typeof profile === 'string' ? profile : API_BASE+profile.Img"
                alt="user"
                :data-hovercard="profile.HoverCard ? JSON.stringify(profile.HoverCard) : undefined"
              />
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-else-if="card.Type === 'today_pick'" class="ad-card">
      <div class="popular">Today's pick</div>
      <div class="visit-box">
        <h2>{{ card.Title }}</h2>
        <h3>{{ card.Views }}<small class="x">X</small> viewed</h3>
        <img :src="API_BASE+card.Img" alt="visit" class="img-visit" />
      </div>
    </div>

    <div v-else-if="card.Type === 'chat'" class="ad-card">
      <div class="meetup-w">
        <div class="m-scroll-area">
          <div class="text-center"><h1 class="m-next">{{ card.Title }}</h1></div>
          <div class="new-nomad">
            <div class="img-box-new"><img :src="API_BASE+card.Img" alt="chat" /></div>
          </div>
          <div class="meetup-footer">
            <button class="btn-see-more btn-see-more-chat">See upcoming meetups</button>
          </div>
        </div>
      </div>
    </div>
  </template>
</div>

<div class="hover-card" ref="hovercardref" style="display: none;">
  <div class="img-member"><img :src="API_BASE+hoverdata.Img" class="img-hover-grid" alt="profile" /></div>
  <p class="text-blur">
    <strong style="display:block; color:#000; margin-bottom:4px;">{{ hoverdata.Name }}</strong>
    {{ hoverdata.Text }}
  </p>
  <p class="hover-privacy" style="font-size:12px; color:#000;">{{ hoverdata.Privacy }}</p>
</div>
</div>
</template>