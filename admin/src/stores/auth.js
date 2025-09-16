import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import Cookies from 'js-cookie'
import { login, logout, getUserInfo } from '@/api/auth'

export const useAuthStore = defineStore('auth', () => {
  // 状态
  const token = ref(Cookies.get('admin_token') || '')
  const user = ref(null)
  const permissions = ref([])
  
  // 计算属性
  const isAuthenticated = computed(() => !!token.value)
  const hasPermission = computed(() => (permission) => {
    return permissions.value.includes(permission) || permissions.value.includes('*')
  })
  
  // 登录
  const loginAction = async (credentials) => {
    try {
      const response = await login(credentials)
      const { token: newToken, user: userInfo } = response.data
      
      token.value = newToken
      user.value = userInfo
      permissions.value = userInfo.permissions || []
      
      // 保存到 Cookie
      Cookies.set('admin_token', newToken, { expires: 7 })
      
      return response
    } catch (error) {
      throw error
    }
  }
  
  // 登出
  const logoutAction = async () => {
    try {
      await logout()
    } catch (error) {
      console.error('Logout error:', error)
    } finally {
      token.value = ''
      user.value = null
      permissions.value = []
      Cookies.remove('admin_token')
    }
  }
  
  // 获取用户信息
  const getUserInfoAction = async () => {
    try {
      const response = await getUserInfo()
      user.value = response.data.user
      permissions.value = response.data.user.permissions || []
      return response
    } catch (error) {
      // 如果获取用户信息失败，清除认证状态
      await logoutAction()
      throw error
    }
  }
  
  // 初始化
  const init = async () => {
    if (token.value && !user.value) {
      try {
        await getUserInfoAction()
      } catch (error) {
        console.error('Init auth error:', error)
      }
    }
  }
  
  return {
    token,
    user,
    permissions,
    isAuthenticated,
    hasPermission,
    loginAction,
    logoutAction,
    getUserInfoAction,
    init
  }
})