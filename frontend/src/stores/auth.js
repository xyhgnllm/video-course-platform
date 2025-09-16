import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '../api/client'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const token = ref(localStorage.getItem('token'))
  
  const isAuthenticated = computed(() => !!token.value)
  
  const login = async (phone, password, rememberMe = false) => {
    try {
      const response = await api.post('/auth/login', { phone, password })
      const { token: authToken, user: userData } = response.data
      
      token.value = authToken
      user.value = userData
      
      // 根据记住我选项决定存储方式
      const storage = rememberMe ? localStorage : sessionStorage
      storage.setItem('token', authToken)
      storage.setItem('user', JSON.stringify(userData))
      
      // 如果选择记住我，也在localStorage中存储
      if (rememberMe) {
        localStorage.setItem('rememberMe', 'true')
      }
      
      return { success: true, user: userData }
    } catch (error) {
      let errorMessage = '登录失败'
      
      if (error.response?.data?.error) {
        errorMessage = error.response.data.error
      } else if (error.response?.status === 401) {
        errorMessage = '手机号或密码错误'
      } else if (error.response?.status === 403) {
        errorMessage = '账号已被禁用，请联系管理员'
      } else if (error.response?.status === 429) {
        errorMessage = '登录尝试过于频繁，请稍后再试'
      } else if (error.response?.status >= 500) {
        errorMessage = '服务器错误，请稍后重试'
      } else if (error.code === 'NETWORK_ERROR') {
        errorMessage = '网络连接失败，请检查网络设置'
      }
      
      return { 
        success: false, 
        error: errorMessage
      }
    }
  }
  
  const register = async (phone, rabbitCode, username) => {
    try {
      const response = await api.post('/auth/register', {
        phone,
        rabbit_code: rabbitCode,
        username: username || undefined // 如果用户名为空，不发送该字段
      })
      
      return { success: true, data: response.data }
    } catch (error) {
      let errorMessage = '注册失败'
      
      if (error.response?.data?.error) {
        errorMessage = error.response.data.error
      } else if (error.response?.status === 400) {
        errorMessage = '请检查输入信息是否正确'
      } else if (error.response?.status === 409) {
        errorMessage = '手机号或红兔码已被使用'
      } else if (error.response?.status >= 500) {
        errorMessage = '服务器错误，请稍后重试'
      } else if (error.code === 'NETWORK_ERROR') {
        errorMessage = '网络连接失败，请检查网络设置'
      }
      
      return { 
        success: false, 
        error: errorMessage
      }
    }
  }
  
  const logout = () => {
    user.value = null
    token.value = null
    
    // 清除所有存储
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    localStorage.removeItem('rememberMe')
    sessionStorage.removeItem('token')
    sessionStorage.removeItem('user')
  }
  
  const initializeAuth = () => {
    // 优先检查localStorage（记住我）
    let storedToken = localStorage.getItem('token')
    let storedUser = localStorage.getItem('user')
    
    // 如果localStorage中没有，检查sessionStorage
    if (!storedToken) {
      storedToken = sessionStorage.getItem('token')
      storedUser = sessionStorage.getItem('user')
    }
    
    if (storedToken && storedUser) {
      try {
        token.value = storedToken
        user.value = JSON.parse(storedUser)
      } catch (error) {
        console.error('Failed to parse stored user data:', error)
        logout() // 清除无效数据
      }
    }
  }
  
  return {
    user,
    token,
    isAuthenticated,
    login,
    register,
    logout,
    initializeAuth
  }
})