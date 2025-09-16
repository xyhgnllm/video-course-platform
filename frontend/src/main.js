import { createApp } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import App from './App.vue'
import { useAuthStore } from './stores/auth'
import './style.css'

// 移动端适配工具
const mobileUtils = {
  isMobile() {
    return /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(navigator.userAgent)
  },
  isIOS() {
    return /iPad|iPhone|iPod/.test(navigator.userAgent)
  },
  isAndroid() {
    return /Android/.test(navigator.userAgent)
  }
}

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(router)

// 移动端初始化
if (mobileUtils.isMobile()) {
  // 设置视口元标签
  const viewport = document.querySelector('meta[name="viewport"]')
  if (viewport) {
    viewport.setAttribute('content', 'width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no, viewport-fit=cover')
  }
  
  // 添加移动端样式类
  document.documentElement.classList.add('mobile')
  
  if (mobileUtils.isIOS()) {
    document.documentElement.classList.add('ios')
  }
  
  if (mobileUtils.isAndroid()) {
    document.documentElement.classList.add('android')
  }
  
  // 禁用双击缩放
  document.addEventListener('touchstart', function(event) {
    if (event.touches.length > 1) {
      event.preventDefault()
    }
  })
  
  let lastTouchEnd = 0
  document.addEventListener('touchend', function(event) {
    const now = (new Date()).getTime()
    if (now - lastTouchEnd <= 300) {
      event.preventDefault()
    }
    lastTouchEnd = now
  }, false)
  
  // 处理iOS Safari底部安全区域
  if (mobileUtils.isIOS()) {
    const updateSafeArea = () => {
      const safeAreaTop = parseInt(getComputedStyle(document.documentElement).getPropertyValue('--sat') || '0')
      const safeAreaBottom = parseInt(getComputedStyle(document.documentElement).getPropertyValue('--sab') || '0')
      
      document.documentElement.style.setProperty('--safe-area-top', safeAreaTop + 'px')
      document.documentElement.style.setProperty('--safe-area-bottom', safeAreaBottom + 'px')
    }
    
    window.addEventListener('resize', updateSafeArea)
    window.addEventListener('orientationchange', updateSafeArea)
    updateSafeArea()
  }
}

// Initialize auth store
const authStore = useAuthStore()
authStore.initializeAuth()

app.mount('#app')