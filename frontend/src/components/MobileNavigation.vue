<template>
  <div class="mobile-navigation">
    <!-- 移动端顶部导航栏 -->
    <nav class="mobile-navbar" :class="{ 'navbar-scrolled': isScrolled }">
      <div class="navbar-container">
        <!-- Logo -->
        <router-link to="/" class="navbar-brand">
          <img src="/logo.png" alt="Logo" class="logo" />
        </router-link>
        
        <!-- 搜索按钮 -->
        <button 
          class="search-btn"
          @click="showSearch = !showSearch"
          :class="{ active: showSearch }"
        >
          <i class="icon-search">🔍</i>
        </button>
        
        <!-- 菜单按钮 -->
        <button 
          class="menu-toggle"
          @click="showMenu = !showMenu"
          :class="{ active: showMenu }"
        >
          <span class="hamburger-line"></span>
          <span class="hamburger-line"></span>
          <span class="hamburger-line"></span>
        </button>
      </div>
      
      <!-- 搜索栏 -->
      <transition name="slide-down">
        <div v-if="showSearch" class="mobile-search">
          <div class="search-container">
            <input 
              v-model="searchQuery"
              type="text" 
              placeholder="搜索课程、讲师..."
              class="search-input"
              @keyup.enter="handleSearch"
            />
            <button class="search-submit" @click="handleSearch">
              <i class="icon-search">🔍</i>
            </button>
          </div>
        </div>
      </transition>
    </nav>
    
    <!-- 侧边菜单 -->
    <transition name="slide-right">
      <div v-if="showMenu" class="mobile-menu-overlay" @click="showMenu = false">
        <div class="mobile-menu" @click.stop>
          <!-- 用户信息 -->
          <div class="menu-header">
            <div v-if="user" class="user-info">
              <div class="user-avatar">
                <img :src="user.avatar || '/default-avatar.png'" :alt="user.name" />
              </div>
              <div class="user-details">
                <div class="user-name">{{ user.name }}</div>
                <div class="user-role">{{ getRoleText(user.role) }}</div>
              </div>
            </div>
            <div v-else class="guest-info">
              <router-link to="/login" class="login-btn" @click="showMenu = false">
                登录
              </router-link>
              <router-link to="/register" class="register-btn" @click="showMenu = false">
                注册
              </router-link>
            </div>
          </div>
          
          <!-- 菜单项 -->
          <div class="menu-content">
            <div class="menu-section">
              <h3 class="menu-section-title">学习</h3>
              <router-link 
                v-for="item in learningMenuItems" 
                :key="item.path"
                :to="item.path" 
                class="menu-item"
                @click="showMenu = false"
              >
                <i :class="item.icon">{{ item.emoji }}</i>
                <span>{{ item.title }}</span>
                <i class="icon-arrow-right">→</i>
              </router-link>
            </div>
            
            <div class="menu-section">
              <h3 class="menu-section-title">个人中心</h3>
              <router-link 
                v-for="item in profileMenuItems" 
                :key="item.path"
                :to="item.path" 
                class="menu-item"
                @click="showMenu = false"
              >
                <i :class="item.icon">{{ item.emoji }}</i>
                <span>{{ item.title }}</span>
                <i class="icon-arrow-right">→</i>
              </router-link>
            </div>
            
            <div class="menu-section">
              <h3 class="menu-section-title">设置</h3>
              <router-link 
                v-for="item in settingsMenuItems" 
                :key="item.path"
                :to="item.path" 
                class="menu-item"
                @click="showMenu = false"
              >
                <i :class="item.icon">{{ item.emoji }}</i>
                <span>{{ item.title }}</span>
                <i class="icon-arrow-right">→</i>
              </router-link>
            </div>
          </div>
          
          <!-- 底部操作 -->
          <div class="menu-footer">
            <button v-if="user" class="logout-btn" @click="handleLogout">
              <i class="icon-logout">🚪</i>
              <span>退出登录</span>
            </button>
          </div>
        </div>
      </div>
    </transition>
    
    <!-- 底部导航栏 -->
    <nav class="bottom-navigation">
      <router-link 
        v-for="item in bottomNavItems" 
        :key="item.path"
        :to="item.path" 
        class="bottom-nav-item"
        :class="{ active: $route.path === item.path }"
      >
        <i :class="item.icon">{{ item.emoji }}</i>
        <span class="nav-label">{{ item.title }}</span>
        <div v-if="item.badge" class="nav-badge">{{ item.badge }}</div>
      </router-link>
    </nav>
  </div>
</template>

<script>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

export default {
  name: 'MobileNavigation',
  setup() {
    const router = useRouter()
    const authStore = useAuthStore()
    
    const showMenu = ref(false)
    const showSearch = ref(false)
    const searchQuery = ref('')
    const isScrolled = ref(false)
    
    const user = computed(() => authStore.user)
    
    // 菜单项配置
    const learningMenuItems = ref([
      { path: '/courses', title: '全部课程', icon: 'icon-book', emoji: '📚' },
      { path: '/my-courses', title: '我的课程', icon: 'icon-user-book', emoji: '📖' },
      { path: '/favorites', title: '收藏夹', icon: 'icon-heart', emoji: '❤️' },
      { path: '/history', title: '学习历史', icon: 'icon-history', emoji: '📜' },
      { path: '/downloads', title: '离线下载', icon: 'icon-download', emoji: '⬇️' }
    ])
    
    const profileMenuItems = ref([
      { path: '/profile', title: '个人资料', icon: 'icon-user', emoji: '👤' },
      { path: '/achievements', title: '学习成就', icon: 'icon-trophy', emoji: '🏆' },
      { path: '/certificates', title: '证书管理', icon: 'icon-certificate', emoji: '🎓' },
      { path: '/notes', title: '我的笔记', icon: 'icon-note', emoji: '📝' }
    ])
    
    const settingsMenuItems = ref([
      { path: '/settings', title: '系统设置', icon: 'icon-settings', emoji: '⚙️' },
      { path: '/help', title: '帮助中心', icon: 'icon-help', emoji: '❓' },
      { path: '/feedback', title: '意见反馈', icon: 'icon-feedback', emoji: '💬' },
      { path: '/about', title: '关于我们', icon: 'icon-info', emoji: 'ℹ️' }
    ])
    
    const bottomNavItems = ref([
      { path: '/', title: '首页', icon: 'icon-home', emoji: '🏠' },
      { path: '/courses', title: '课程', icon: 'icon-book', emoji: '📚' },
      { path: '/my-learning', title: '学习', icon: 'icon-play', emoji: '▶️', badge: null },
      { path: '/messages', title: '消息', icon: 'icon-message', emoji: '💬', badge: 3 },
      { path: '/profile', title: '我的', icon: 'icon-user', emoji: '👤' }
    ])
    
    // 滚动监听
    const handleScroll = () => {
      isScrolled.value = window.scrollY > 50
    }
    
    // 搜索处理
    const handleSearch = () => {
      if (searchQuery.value.trim()) {
        router.push({
          path: '/search',
          query: { q: searchQuery.value }
        })
        showSearch.value = false
        searchQuery.value = ''
      }
    }
    
    // 退出登录
    const handleLogout = async () => {
      try {
        await authStore.logout()
        showMenu.value = false
        router.push('/login')
      } catch (error) {
        console.error('退出登录失败:', error)
      }
    }
    
    // 获取角色文本
    const getRoleText = (role) => {
      const roleMap = {
        'guest': '游客',
        'registered': '注册用户',
        'vip': 'VIP用户',
        'private_tutor': '私教用户'
      }
      return roleMap[role] || role
    }
    
    onMounted(() => {
      window.addEventListener('scroll', handleScroll)
    })
    
    onUnmounted(() => {
      window.removeEventListener('scroll', handleScroll)
    })
    
    return {
      showMenu,
      showSearch,
      searchQuery,
      isScrolled,
      user,
      learningMenuItems,
      profileMenuItems,
      settingsMenuItems,
      bottomNavItems,
      handleSearch,
      handleLogout,
      getRoleText
    }
  }
}
</script>

<style scoped>
.mobile-navigation {
  position: relative;
}

/* 顶部导航栏 */
.mobile-navbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 1000;
  background: #fff;
  border-bottom: 1px solid #e0e0e0;
  transition: all 0.3s ease;
}

.mobile-navbar.navbar-scrolled {
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.navbar-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  height: 56px;
}

.navbar-brand {
  display: flex;
  align-items: center;
}

.logo {
  height: 32px;
  width: auto;
}

.search-btn,
.menu-toggle {
  background: none;
  border: none;
  padding: 8px;
  cursor: pointer;
  border-radius: 50%;
  transition: background-color 0.2s;
}

.search-btn:hover,
.menu-toggle:hover {
  background-color: #f5f5f5;
}

.search-btn.active {
  color: #007bff;
}

/* 汉堡菜单图标 */
.menu-toggle {
  display: flex;
  flex-direction: column;
  justify-content: center;
  width: 40px;
  height: 40px;
}

.hamburger-line {
  width: 20px;
  height: 2px;
  background-color: #333;
  margin: 2px 0;
  transition: 0.3s;
  transform-origin: center;
}

.menu-toggle.active .hamburger-line:nth-child(1) {
  transform: rotate(45deg) translate(5px, 5px);
}

.menu-toggle.active .hamburger-line:nth-child(2) {
  opacity: 0;
}

.menu-toggle.active .hamburger-line:nth-child(3) {
  transform: rotate(-45deg) translate(7px, -6px);
}

/* 搜索栏 */
.mobile-search {
  padding: 12px 16px;
  border-top: 1px solid #e0e0e0;
  background: #f8f9fa;
}

.search-container {
  display: flex;
  align-items: center;
  background: #fff;
  border-radius: 24px;
  padding: 8px 16px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.search-input {
  flex: 1;
  border: none;
  outline: none;
  font-size: 16px;
  padding: 4px 0;
}

.search-submit {
  background: none;
  border: none;
  color: #007bff;
  cursor: pointer;
  padding: 4px;
}

/* 侧边菜单 */
.mobile-menu-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1001;
  display: flex;
  justify-content: flex-end;
}

.mobile-menu {
  width: 280px;
  height: 100%;
  background: #fff;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}

.menu-header {
  padding: 24px 16px;
  background: linear-gradient(135deg, #007bff, #0056b3);
  color: white;
}

.user-info {
  display: flex;
  align-items: center;
}

.user-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  overflow: hidden;
  margin-right: 12px;
}

.user-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.user-name {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 4px;
}

.user-role {
  font-size: 12px;
  opacity: 0.8;
}

.guest-info {
  display: flex;
  gap: 12px;
}

.login-btn,
.register-btn {
  padding: 8px 16px;
  border-radius: 20px;
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
}

.login-btn {
  background: rgba(255, 255, 255, 0.2);
  color: white;
  border: 1px solid rgba(255, 255, 255, 0.3);
}

.register-btn {
  background: white;
  color: #007bff;
}

.menu-content {
  flex: 1;
  padding: 16px 0;
}

.menu-section {
  margin-bottom: 24px;
}

.menu-section-title {
  font-size: 12px;
  font-weight: 600;
  color: #666;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  padding: 0 16px 8px;
  margin: 0;
}

.menu-item {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  color: #333;
  text-decoration: none;
  transition: background-color 0.2s;
}

.menu-item:hover {
  background-color: #f8f9fa;
}

.menu-item i:first-child {
  width: 24px;
  margin-right: 12px;
  color: #666;
  font-style: normal;
}

.menu-item span {
  flex: 1;
  font-size: 14px;
}

.menu-item .icon-arrow-right {
  color: #ccc;
  font-size: 12px;
  font-style: normal;
}

.menu-footer {
  padding: 16px;
  border-top: 1px solid #e0e0e0;
}

.logout-btn {
  display: flex;
  align-items: center;
  width: 100%;
  padding: 12px 16px;
  background: none;
  border: none;
  color: #dc3545;
  font-size: 14px;
  cursor: pointer;
  border-radius: 8px;
  transition: background-color 0.2s;
}

.logout-btn:hover {
  background-color: #f8f9fa;
}

.logout-btn i {
  margin-right: 12px;
  font-style: normal;
}

/* 底部导航栏 */
.bottom-navigation {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 1000;
  background: #fff;
  border-top: 1px solid #e0e0e0;
  display: flex;
  padding: 8px 0;
  box-shadow: 0 -2px 10px rgba(0, 0, 0, 0.1);
}

.bottom-nav-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 8px 4px;
  color: #666;
  text-decoration: none;
  position: relative;
  transition: color 0.2s;
}

.bottom-nav-item.active {
  color: #007bff;
}

.bottom-nav-item i {
  font-size: 20px;
  margin-bottom: 4px;
  font-style: normal;
}

.nav-label {
  font-size: 10px;
  line-height: 1;
}

.nav-badge {
  position: absolute;
  top: 4px;
  right: 50%;
  transform: translateX(50%);
  background: #dc3545;
  color: white;
  font-size: 10px;
  padding: 2px 6px;
  border-radius: 10px;
  min-width: 16px;
  text-align: center;
}

/* 动画效果 */
.slide-down-enter-active,
.slide-down-leave-active {
  transition: all 0.3s ease;
}

.slide-down-enter-from,
.slide-down-leave-to {
  transform: translateY(-100%);
  opacity: 0;
}

.slide-right-enter-active,
.slide-right-leave-active {
  transition: all 0.3s ease;
}

.slide-right-enter-from,
.slide-right-leave-to {
  transform: translateX(100%);
}

/* 响应式调整 */
@media (min-width: 768px) {
  .mobile-navigation {
    display: none;
  }
}

@media (max-width: 320px) {
  .mobile-menu {
    width: 100%;
  }
  
  .navbar-container {
    padding: 12px;
  }
}
</style>