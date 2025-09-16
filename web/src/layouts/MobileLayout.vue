<template>
  <div class="mobile-layout" :class="layoutClasses">
    <!-- 状态栏占位 -->
    <div v-if="showStatusBar" class="status-bar-placeholder"></div>
    
    <!-- 顶部导航 -->
    <MobileNavigation v-if="showNavigation" />
    
    <!-- 主要内容区域 -->
    <main class="main-content" :style="mainContentStyle">
      <slot />
    </main>
    
    <!-- 全局加载指示器 -->
    <div v-if="globalLoading" class="global-loading">
      <div class="loading-spinner"></div>
      <div class="loading-text">{{ loadingText }}</div>
    </div>
    
    <!-- Toast 消息 -->
    <transition-group name="toast" tag="div" class="toast-container">
      <div 
        v-for="toast in toasts" 
        :key="toast.id"
        class="toast-item"
        :class="[`toast-${toast.type}`]"
      >
        <i :class="getToastIcon(toast.type)"></i>
        <span class="toast-message">{{ toast.message }}</span>
        <button class="toast-close" @click="removeToast(toast.id)">
          <i class="icon-close"></i>
        </button>
      </div>
    </transition-group>
    
    <!-- 模态框容器 -->
    <div v-if="showModal" class="modal-container">
      <slot name="modal" />
    </div>
    
    <!-- 底部安全区域 -->
    <div v-if="showSafeArea" class="safe-area-bottom"></div>
  </div>
</template>

<script>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import MobileNavigation from '@/components/MobileNavigation.vue'
import { mobileUtils } from '@/utils/touchGestures'

export default {
  name: 'MobileLayout',
  components: {
    MobileNavigation
  },
  props: {
    showNavigation: {
      type: Boolean,
      default: true
    },
    showStatusBar: {
      type: Boolean,
      default: true
    },
    showSafeArea: {
      type: Boolean,
      default: true
    },
    backgroundColor: {
      type: String,
      default: '#f8f9fa'
    },
    fullscreen: {
      type: Boolean,
      default: false
    }
  },
  setup(props) {
    const router = useRouter()
    const route = useRoute()
    
    // 响应式数据
    const globalLoading = ref(false)
    const loadingText = ref('加载中...')
    const showModal = ref(false)
    const toasts = ref([])
    const viewportHeight = ref(window.innerHeight)
    const isLandscape = ref(false)
    const safeAreaInsets = ref({ top: 0, bottom: 0, left: 0, right: 0 })
    
    // 计算属性
    const layoutClasses = computed(() => ({
      'layout-fullscreen': props.fullscreen,
      'layout-landscape': isLandscape.value,
      'layout-ios': mobileUtils.isIOS(),
      'layout-android': mobileUtils.isAndroid()
    }))
    
    const mainContentStyle = computed(() => ({
      backgroundColor: props.backgroundColor,
      minHeight: `${viewportHeight.value}px`,
      paddingTop: props.showNavigation ? '56px' : '0',
      paddingBottom: props.showNavigation ? '60px' : '0'
    }))
    
    // Toast 管理
    let toastId = 0
    
    const showToast = (message, type = 'info', duration = 3000) => {
      const toast = {
        id: ++toastId,
        message,
        type,
        duration
      }
      
      toasts.value.push(toast)
      
      if (duration > 0) {
        setTimeout(() => {
          removeToast(toast.id)
        }, duration)
      }
      
      return toast.id
    }
    
    const removeToast = (id) => {
      const index = toasts.value.findIndex(toast => toast.id === id)
      if (index > -1) {
        toasts.value.splice(index, 1)
      }
    }
    
    const getToastIcon = (type) => {
      const icons = {\n        success: 'icon-check-circle',\n        error: 'icon-x-circle',\n        warning: 'icon-alert-triangle',\n        info: 'icon-info-circle'\n      }\n      return icons[type] || icons.info\n    }\n    \n    // 全局加载管理\n    const showGlobalLoading = (text = '加载中...') => {\n      globalLoading.value = true\n      loadingText.value = text\n    }\n    \n    const hideGlobalLoading = () => {\n      globalLoading.value = false\n    }\n    \n    // 模态框管理\n    const openModal = () => {\n      showModal.value = true\n      mobileUtils.disableScroll()\n    }\n    \n    const closeModal = () => {\n      showModal.value = false\n      mobileUtils.enableScroll()\n    }\n    \n    // 视口变化处理\n    const handleResize = mobileUtils.debounce(() => {\n      viewportHeight.value = window.innerHeight\n      isLandscape.value = window.innerWidth > window.innerHeight\n      updateSafeAreaInsets()\n    }, 100)\n    \n    const handleOrientationChange = () => {\n      setTimeout(() => {\n        viewportHeight.value = window.innerHeight\n        isLandscape.value = window.innerWidth > window.innerHeight\n      }, 100)\n    }\n    \n    // 更新安全区域\n    const updateSafeAreaInsets = () => {\n      if (mobileUtils.isIOS()) {\n        safeAreaInsets.value = mobileUtils.getSafeAreaInsets()\n      }\n    }\n    \n    // 路由变化处理\n    const handleRouteChange = () => {\n      // 清除所有 toast\n      toasts.value = []\n      \n      // 关闭模态框\n      if (showModal.value) {\n        closeModal()\n      }\n      \n      // 隐藏全局加载\n      if (globalLoading.value) {\n        hideGlobalLoading()\n      }\n    }\n    \n    // 返回按钮处理\n    const handleBackButton = (event) => {\n      if (showModal.value) {\n        event.preventDefault()\n        closeModal()\n        return\n      }\n      \n      if (toasts.value.length > 0) {\n        event.preventDefault()\n        toasts.value = []\n        return\n      }\n      \n      // 默认返回行为\n      if (router.canGoBack()) {\n        router.back()\n      } else {\n        router.push('/')\n      }\n    }\n    \n    // 网络状态监听\n    const handleOnline = () => {\n      showToast('网络连接已恢复', 'success')\n    }\n    \n    const handleOffline = () => {\n      showToast('网络连接已断开', 'error', 0)\n    }\n    \n    // 页面可见性变化\n    const handleVisibilityChange = () => {\n      if (document.hidden) {\n        // 页面隐藏时的处理\n        console.log('页面隐藏')\n      } else {\n        // 页面显示时的处理\n        console.log('页面显示')\n      }\n    }\n    \n    onMounted(() => {\n      // 初始化\n      updateSafeAreaInsets()\n      \n      // 事件监听\n      window.addEventListener('resize', handleResize)\n      window.addEventListener('orientationchange', handleOrientationChange)\n      window.addEventListener('online', handleOnline)\n      window.addEventListener('offline', handleOffline)\n      document.addEventListener('visibilitychange', handleVisibilityChange)\n      \n      // Android 返回按钮\n      if (mobileUtils.isAndroid()) {\n        document.addEventListener('backbutton', handleBackButton)\n      }\n      \n      // 路由监听\n      router.afterEach(handleRouteChange)\n    })\n    \n    onUnmounted(() => {\n      window.removeEventListener('resize', handleResize)\n      window.removeEventListener('orientationchange', handleOrientationChange)\n      window.removeEventListener('online', handleOnline)\n      window.removeEventListener('offline', handleOffline)\n      document.removeEventListener('visibilitychange', handleVisibilityChange)\n      \n      if (mobileUtils.isAndroid()) {\n        document.removeEventListener('backbutton', handleBackButton)\n      }\n    })\n    \n    // 暴露方法给子组件使用\n    const layoutMethods = {\n      showToast,\n      removeToast,\n      showGlobalLoading,\n      hideGlobalLoading,\n      openModal,\n      closeModal\n    }\n    \n    // 提供给子组件\n    provide('mobileLayout', layoutMethods)\n    \n    return {\n      globalLoading,\n      loadingText,\n      showModal,\n      toasts,\n      layoutClasses,\n      mainContentStyle,\n      showToast,\n      removeToast,\n      getToastIcon,\n      showGlobalLoading,\n      hideGlobalLoading,\n      openModal,\n      closeModal\n    }\n  }\n}\n</script>\n\n<style scoped>\n.mobile-layout {\n  position: relative;\n  min-height: 100vh;\n  background: #f8f9fa;\n  overflow-x: hidden;\n}\n\n.status-bar-placeholder {\n  height: env(safe-area-inset-top, 0);\n  background: #fff;\n}\n\n.main-content {\n  position: relative;\n  z-index: 1;\n  transition: padding 0.3s ease;\n}\n\n.layout-fullscreen .main-content {\n  padding: 0 !important;\n}\n\n/* 全局加载 */\n.global-loading {\n  position: fixed;\n  top: 0;\n  left: 0;\n  right: 0;\n  bottom: 0;\n  background: rgba(255, 255, 255, 0.9);\n  display: flex;\n  flex-direction: column;\n  align-items: center;\n  justify-content: center;\n  z-index: 9999;\n}\n\n.loading-spinner {\n  width: 40px;\n  height: 40px;\n  border: 3px solid #e0e0e0;\n  border-top: 3px solid #007bff;\n  border-radius: 50%;\n  animation: spin 1s linear infinite;\n  margin-bottom: 16px;\n}\n\n@keyframes spin {\n  0% { transform: rotate(0deg); }\n  100% { transform: rotate(360deg); }\n}\n\n.loading-text {\n  font-size: 14px;\n  color: #666;\n}\n\n/* Toast 消息 */\n.toast-container {\n  position: fixed;\n  top: 80px;\n  left: 16px;\n  right: 16px;\n  z-index: 9998;\n  pointer-events: none;\n}\n\n.toast-item {\n  display: flex;\n  align-items: center;\n  padding: 12px 16px;\n  margin-bottom: 8px;\n  background: white;\n  border-radius: 8px;\n  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);\n  pointer-events: auto;\n  border-left: 4px solid #007bff;\n}\n\n.toast-success {\n  border-left-color: #28a745;\n}\n\n.toast-error {\n  border-left-color: #dc3545;\n}\n\n.toast-warning {\n  border-left-color: #ffc107;\n}\n\n.toast-info {\n  border-left-color: #17a2b8;\n}\n\n.toast-item i:first-child {\n  font-size: 18px;\n  margin-right: 12px;\n}\n\n.toast-success i:first-child {\n  color: #28a745;\n}\n\n.toast-error i:first-child {\n  color: #dc3545;\n}\n\n.toast-warning i:first-child {\n  color: #ffc107;\n}\n\n.toast-info i:first-child {\n  color: #17a2b8;\n}\n\n.toast-message {\n  flex: 1;\n  font-size: 14px;\n  color: #333;\n}\n\n.toast-close {\n  background: none;\n  border: none;\n  color: #999;\n  cursor: pointer;\n  padding: 4px;\n  margin-left: 8px;\n}\n\n/* Toast 动画 */\n.toast-enter-active {\n  transition: all 0.3s ease;\n}\n\n.toast-leave-active {\n  transition: all 0.3s ease;\n}\n\n.toast-enter-from {\n  transform: translateX(100%);\n  opacity: 0;\n}\n\n.toast-leave-to {\n  transform: translateX(100%);\n  opacity: 0;\n}\n\n/* 模态框 */\n.modal-container {\n  position: fixed;\n  top: 0;\n  left: 0;\n  right: 0;\n  bottom: 0;\n  z-index: 9997;\n}\n\n/* 安全区域 */\n.safe-area-bottom {\n  height: env(safe-area-inset-bottom, 0);\n  background: #fff;\n}\n\n/* iOS 特定样式 */\n.layout-ios {\n  -webkit-overflow-scrolling: touch;\n}\n\n.layout-ios .main-content {\n  padding-top: calc(56px + env(safe-area-inset-top, 0));\n  padding-bottom: calc(60px + env(safe-area-inset-bottom, 0));\n}\n\n/* 横屏模式 */\n.layout-landscape {\n  /* 横屏特定样式 */\n}\n\n.layout-landscape .toast-container {\n  top: 20px;\n  left: 80px;\n  right: 80px;\n}\n\n/* 小屏幕优化 */\n@media (max-width: 360px) {\n  .toast-container {\n    left: 12px;\n    right: 12px;\n  }\n  \n  .toast-item {\n    padding: 10px 12px;\n  }\n  \n  .toast-message {\n    font-size: 13px;\n  }\n}\n\n/* 超小屏幕 */\n@media (max-width: 320px) {\n  .loading-spinner {\n    width: 32px;\n    height: 32px;\n  }\n  \n  .loading-text {\n    font-size: 13px;\n  }\n}\n</style>"