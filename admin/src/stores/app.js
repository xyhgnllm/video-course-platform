import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  // 状态
  const sidebarCollapsed = ref(false)
  const theme = ref('light')
  const loading = ref(false)
  
  // 切换侧边栏
  const toggleSidebar = () => {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }
  
  // 设置主题
  const setTheme = (newTheme) => {
    theme.value = newTheme
    document.documentElement.className = newTheme === 'dark' ? 'dark' : ''
  }
  
  // 设置加载状态
  const setLoading = (status) => {
    loading.value = status
  }
  
  return {
    sidebarCollapsed,
    theme,
    loading,
    toggleSidebar,
    setTheme,
    setLoading
  }
})