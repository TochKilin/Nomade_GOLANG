
<script setup>
import { ref, onMounted } from 'vue';

//=================================
//        show popyp
//=================================
const isshow = ref(false);
const popupData = ref(null); 

//=================================
//        Get api popup
//=================================
const openpopup = () => { isshow.value = true; };
const closepopup = () => { isshow.value = false; };
const API_BASE = "http://localhost:8080"
const fetchpopupData = async () => {
  try {
    const res = await fetch('http://localhost:8080/api/popup');
    if (res.ok) {
      popupData.value = await res.json();
    }
  } catch (err) {
    console.error("Error fetching popup data:", err);
  }
};

//=================================
//     set time to show popu
//=================================
onMounted(() => {
  fetchpopupData();
  setTimeout(() => openpopup(), 1000); 
  
  window.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') closepopup();
  });
});
</script>

<template>
<div 
v-if="isshow" 
id="popup" 
class="popup-overlay-1 show" 
@click.self="closepopup"
>
<div class="popup-content" v-if="popupData">
    <span class="close" @click="closepopup">&times;</span>
        <div class="popup-main">
                <div class="popup-left">
                    <div class="popup-left-header">
                    <div class="five-star">{{ popupData.Rating.Stars }}</div>
                    <span class="cus-rate">
                        {{ popupData.Rating.Label }}
                        <strong>{{ popupData.Rating.Score }}</strong>
                    </span>
                    </div>
                <div class="popup-left-body">
                <div class="five-star-none">
                    <div class="cus-mobile">
                    <div>{{ popupData.Rating.Stars }}</div>
                    <span class="cus-rate">
                        {{ popupData.Rating.Label }}
                        <strong>{{ popupData.Rating.Score }}</strong>
                    </span>
                    </div>
                </div>
                <div v-for="(s, index) in popupData.Sections" :key="index">
                    <p><strong>{{ s.Title }}</strong> {{ s.Text1 }}</p>
                    <img :src="API_BASE + s.Img" alt="Map">
                    <p><strong>{{ s.Text2 }}</strong> {{ s.Desc }}</p>
                </div>
                <div v-for="(c, index) in popupData.Comments" :key="'comm'+index" class="comment">
                    <img :src="API_BASE + c.Img" style="width: 32px; height: 32px; border-radius: 50px;">
                    <div class="message">
                    <strong>{{ c.Name }}:</strong> "{{ c.Text }}"
                    </div>
                </div>
                <span class="footer-licene" v-html="popupData.Footer"></span>
                </div>
                </div>
        <div class="line-center"></div>
        <div class="popup-right">
            <div class="video-card">
            <img :src="API_BASE + popupData.Video.Img" class="img-tumnail">
            <div class="play-overlay">
                <div class="play-button">
                <div class="play-icon"></div>
                </div>
            </div>
            </div>
            <div class="member-count">{{ popupData.Members }}</div>
                <input type="email" placeholder="Type your email..." class="email-popup">
            <select class="select-popup">
                <option>Select your gender</option>
                <option>Male</option>
                <option>Female</option>
                <option>Other</option>
            </select>
            <button class="btn-red-popup">{{ popupData.Button }}</button>
        </div>
        </div>
<div class="profile-scroll-footer">
    <div v-for="(f, index) in popupData.FooterScroll" :key="'foot'+index" class="scroll-item-footer">
        <img :src="API_BASE + f.Img" class="popup-profilte">
        <div class="content">
        <strong>{{ f.Name }}:</strong>
        <span>"{{ f.Text }}"</span>
        </div>
    </div>
</div>
<div class="popup-footer">
    <div class="popup-left-footer">
        {{ popupData.FooterBottom }}
    </div>
</div>
<div class="popup-footer-mobile">
    <input type="email" class="input-field" placeholder="Type your email...">
    <select class="size-select">
        <option disabled selected>Select your gender</option>
        <option>Male</option>
        <option>Female</option>
    </select>
<button class="submit-btn">{{ popupData.Button }}</button>
</div>
</div>
</div>
</template>