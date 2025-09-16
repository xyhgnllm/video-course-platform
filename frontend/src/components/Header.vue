<template>
  <header class="header">
    <nav class="navbar">
      <div class="nav-container">
        <router-link to="/" class="nav-brand">
          <span class="brand-text">视频课程平台</span>
        </router-link>
        
        <div class="nav-menu" :class="{ 'nav-menu-open': mobileMenuOpen }">
          <router-link to="/" class="nav-link" @click="closeMobileMenu">首页</router-link>
          <router-link to="/categories" class="nav-link" @click="closeMobileMenu">分类</router-link>
          <router-link to="/courses" class="nav-link" @click="closeMobileMenu">课程</router-link>
          
          <!-- Search Bar -->
          <div class="nav-search">
            <input 
              type="text" 
              placeholder="搜索课程..." 
              class="search-input"
              v-model="searchQuery"
              @keyup.enter="handleSearch"
            />
            <button class="search-btn" @click="handleSearch">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="11" cy="11" r="8"></circle>
                <path d="m21 21-4.35-4.35"></path>
              </svg>
            </button>
          </div>
          
          <!-- User Menu -->
          <div v-if="!user" class="nav-auth">
            <router-link to="/login" class="nav-link" @click="closeMobileMenu">登录</router-link>
            <router-link to="/register" class="nav-link nav-button" @click="closeMobileMenu">注册</router-link>
          </div>
          
          <div v-else class="nav-user">
            <div class="user-dropdown" @click="toggleUserMenu">
              <div class="user-avatar">
                {{ (user.username || user.phone || 'U').charAt(0).toUpperCase() }}
              </div>
              <span class="user-name">{{ user.username || user.phone }}</span>
              <svg class="dropdown-arrow" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <polyline points="6,9 12,15 18,9"></polyline>
              </svg>
            </div>
            
            <div v-if="userMenuOpen" class="user-menu">
              <router-link to="/profile" class="user-menu-item" @click="closeUserMenu">个人资料</router-link>
              <router-link to="/my-courses" class="user-menu-item" @click="closeUserMenu">我的课程</router-link>
              <router-link to="/favorites" class="user-menu-item" @click="closeUserMenu">收藏夹</router-link>
              <hr class="user-menu-divider" />
              <button @click="logout" class="user-menu-item logout-btn">退出登录</button>
            </div>
          </div>
        </div>
        
        <!-- Mobile Menu Toggle -->
        <button class="mobile-menu-toggle" @click="toggleMobileMenu">
          <span class="hamburger-line"></span>
          <span class="hamburger-line"></span>
          <span class="hamburger-line"></span>
        </button>
      </div>
    </nav>
  </header>
</template>

<script>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

export default {
  name: 'Header',
  setup() {
    const router = useRouter()
    const authStore = useAuthStore()
    
    const searchQuery = ref('')
    const mobileMenuOpen = ref(false)
    const userMenuOpen = ref(false)
    
    const user = computed(() => authStore.user)
    
    const handleSearch = () => {
      if (searchQuery.value.trim()) {
        router.push({
          name: 'Courses',
          query: { search: searchQuery.value.trim() }
        })
        searchQuery.value = ''
        closeMobileMenu()
      }
    }
    
    const toggleMobileMenu = () => {
      mobileMenuOpen.value = !mobileMenuOpen.value
    }
    
    const closeMobileMenu = () => {
      mobileMenuOpen.value = false
    }
    
    const toggleUserMenu = () => {
      userMenuOpen.value = !userMenuOpen.value
    }
    
    const closeUserMenu = () => {
      userMenuOpen.value = false
    }
    
    const logout = () => {
      authStore.logout()
      closeUserMenu()
      router.push('/')
    }
    
    // Close menus when clicking outside
    const handleClickOutside = (event) => {
      if (!event.target.closest('.nav-user')) {
        userMenuOpen.value = false
      }
      if (!event.target.closest('.nav-menu') && !event.target.closest('.mobile-menu-toggle')) {
        mobileMenuOpen.value = false
      }
    }
    
    onMounted(() => {
      document.addEventListener('click', handleClickOutside)
    })
    
    onUnmounted(() => {
      document.removeEventListener('click', handleClickOutside)
    })
    
    return {
      searchQuery,
      mobileMenuOpen,
      userMenuOpen,
      user,
      handleSearch,
      toggleMobileMenu,
      closeMobileMenu,
      toggleUserMenu,
      closeUserMenu,
      logout
    }
  }
}
</script>

<style scoped>
.header {
  background-color: #2c3e50;
  color: white;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  position: sticky;
  top: 0;
  z-index: 1000;
}

.navbar {
  padding: 1rem 0;
}

.nav-container {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 1rem;
  position: relative;
}

.nav-brand {
  display: flex;
  align-items: center;
  color: white;
  text-decoration: none;
  font-size: 1.5rem;
  font-weight: bold;
}

.logo {
  height: 32px;
  margin-right: 0.5rem;
}

.nav-menu {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.nav-link {
  color: white;
  text-decoration: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  transition: background-color 0.3s;
  white-space: nowrap;
}

.nav-link:hover {
  background-color: rgba(255, 255, 255, 0.1);
}

.nav-link.router-link-active {
  background-color: rgba(255, 255, 255, 0.2);
}

.nav-button {
  background-color: #3498db;
  border: none;
  cursor: pointer;
}

.nav-button:hover {
  background-color: #2980b9;
}

.nav-search {
  display: flex;
  align-items: center;
  background-color: rgba(255, 255, 255, 0.1);
  border-radius: 20px;
  padding: 0.25rem;
}

.search-input {
  background: transparent;
  border: none;
  color: white;
  padding: 0.5rem 1rem;
  outline: none;
  width: 200px;
}

.search-input::placeholder {
  color: rgba(255, 255, 255, 0.7);
}

.search-btn {
  background: transparent;
  border: none;
  color: white;
  padding: 0.5rem;
  cursor: pointer;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.search-btn:hover {
  background-color: rgba(255, 255, 255, 0.1);
}

.nav-user {
  position: relative;
}

.user-dropdown {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
  padding: 0.5rem;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.user-dropdown:hover {
  background-color: rgba(255, 255, 255, 0.1);
}

.user-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: #3498db;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  font-size: 0.9rem;
}

.user-name {
  font-size: 0.9rem;
}

.dropdown-arrow {
  transition: transform 0.3s;
}

.user-dropdown:hover .dropdown-arrow {
  transform: rotate(180deg);
}

.user-menu {
  position: absolute;
  top: 100%;
  right: 0;
  background: white;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  min-width: 180px;
  padding: 0.5rem 0;
  margin-top: 0.5rem;
}

.user-menu-item {
  display: block;
  padding: 0.75rem 1rem;
  color: #333;
  text-decoration: none;
  transition: background-color 0.3s;
  border: none;
  background: none;
  width: 100%;
  text-align: left;
  cursor: pointer;
}

.user-menu-item:hover {
  background-color: #f8f9fa;
}

.user-menu-divider {
  border: none;
  border-top: 1px solid #eee;
  margin: 0.5rem 0;
}

.logout-btn {
  color: #e74c3c;
}

.logout-btn:hover {
  background-color: #fdf2f2;
}

.mobile-menu-toggle {
  display: none;
  flex-direction: column;
  background: none;
  border: none;
  cursor: pointer;
  padding: 0.5rem;
}

.hamburger-line {
  width: 24px;
  height: 2px;
  background-color: white;
  margin: 2px 0;
  transition: 0.3s;
}

/* Mobile Styles */
@media (max-width: 768px) {
  .mobile-menu-toggle {
    display: flex;
  }
  
  .nav-menu {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    background-color: #2c3e50;
    flex-direction: column;
    padding: 1rem;
    gap: 0.5rem;
    transform: translateY(-100%);
    opacity: 0;
    visibility: hidden;
    transition: all 0.3s ease;
  }
  
  .nav-menu-open {
    transform: translateY(0);
    opacity: 1;
    visibility: visible;
  }
  
  .nav-search {
    width: 100%;
    margin: 0.5rem 0;
  }
  
  .search-input {
    width: 100%;
  }
  
  .nav-auth {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    width: 100%;
  }
  
  .nav-link {
    width: 100%;
    text-align: center;
  }
  
  .user-menu {
    position: static;
    box-shadow: none;
    background: rgba(255, 255, 255, 0.1);
    margin-top: 0.5rem;
  }
  
  .user-menu-item {
    color: white;
  }
  
  .user-menu-item:hover {
    background-color: rgba(255, 255, 255, 0.1);
  }
}
</style>