<template>
  <div class="courses-page">
    <div class="container">
      <!-- Page Header -->
      <div class="page-header">
        <h1 class="page-title">课程中心</h1>
        <p class="page-subtitle">发现适合您的优质课程，开启学习之旅</p>
      </div>

      <!-- Search and Filters -->
      <div class="search-filters-section">
        <CourseSearch 
          :initial-query="searchQuery"
          @search="handleSearchEvent"
          @filter-change="handleFilterChange"
        />

        <div class="filters-row">
          <div class="filter-group">
            <label>分类</label>
            <select v-model="filters.category" @change="applyFilters">
              <option value="">全部分类</option>
              <option v-for="category in categories" :key="category.id" :value="category.id">
                {{ category.name }}
              </option>
            </select>
          </div>

          <div class="filter-group">
            <label>难度</label>
            <select v-model="filters.level" @change="applyFilters">
              <option value="">全部难度</option>
              <option value="guest">入门</option>
              <option value="registered">基础</option>
              <option value="vip">进阶</option>
              <option value="private_tutor">高级</option>
            </select>
          </div>

          <div class="filter-group">
            <label>价格</label>
            <select v-model="filters.price" @change="applyFilters">
              <option value="">全部价格</option>
              <option value="free">免费</option>
              <option value="paid">付费</option>
            </select>
          </div>

          <div class="filter-group">
            <label>排序</label>
            <select v-model="sortBy" @change="applySorting">
              <option value="created_at">最新发布</option>
              <option value="view_count">最多观看</option>
              <option value="favorite_count">最多收藏</option>
              <option value="title">按标题</option>
            </select>
          </div>
        </div>

        <div class="active-filters" v-if="hasActiveFilters">
          <span class="filter-label">当前筛选：</span>
          <div class="filter-tags">
            <span v-if="searchQuery" class="filter-tag">
              搜索: {{ searchQuery }}
              <button @click="clearSearch" class="remove-filter">×</button>
            </span>
            <span v-if="filters.category" class="filter-tag">
              分类: {{ getCategoryName(filters.category) }}
              <button @click="clearFilter('category')" class="remove-filter">×</button>
            </span>
            <span v-if="filters.level" class="filter-tag">
              难度: {{ getLevelLabel(filters.level) }}
              <button @click="clearFilter('level')" class="remove-filter">×</button>
            </span>
            <span v-if="filters.price" class="filter-tag">
              价格: {{ filters.price === 'free' ? '免费' : '付费' }}
              <button @click="clearFilter('price')" class="remove-filter">×</button>
            </span>
            <button @click="clearAllFilters" class="clear-all-btn">清除全部</button>
          </div>
        </div>
      </div>

      <!-- Results Summary -->
      <div class="results-summary">
        <span class="results-count">
          {{ loading ? '搜索中...' : `找到 ${totalCourses} 门课程` }}
        </span>
        <div class="view-toggle">
          <button 
            :class="['view-btn', { active: viewMode === 'grid' }]"
            @click="setViewMode('grid')"
            title="网格视图"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
              <rect x="3" y="3" width="7" height="7"/>
              <rect x="14" y="3" width="7" height="7"/>
              <rect x="3" y="14" width="7" height="7"/>
              <rect x="14" y="14" width="7" height="7"/>
            </svg>
          </button>
          <button 
            :class="['view-btn', { active: viewMode === 'list' }]"
            @click="setViewMode('list')"
            title="列表视图"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="8" y1="6" x2="21" y2="6"/>
              <line x1="8" y1="12" x2="21" y2="12"/>
              <line x1="8" y1="18" x2="21" y2="18"/>
              <line x1="3" y1="6" x2="3.01" y2="6"/>
              <line x1="3" y1="12" x2="3.01" y2="12"/>
              <line x1="3" y1="18" x2="3.01" y2="18"/>
            </svg>
          </button>
        </div>
      </div>
      
      <!-- Loading State -->
      <div v-if="loading" class="loading-state">
        <div class="loading-spinner"></div>
        <p>正在加载课程...</p>
      </div>
      
      <!-- Main Content Area -->
      <div v-else-if="displayedCourses.length > 0" class="main-content">
        <!-- Sidebar Filters -->
        <aside class="filters-sidebar">
          <CourseFilters 
            :filters="filters"
            :categories="categories"
            @filter-change="handleFiltersChange"
          />
        </aside>
        
        <!-- Courses Grid/List -->
        <div :class="['courses-container', viewMode]">
          <CourseCard 
            v-for="course in displayedCourses" 
            :key="course.id" 
            :course="course"
            :horizontal="viewMode === 'list'"
            :show-progress="false"
            :show-quick-actions="true"
            @favorite-toggle="handleFavoriteToggle"
            @add-to-playlist="handleAddToPlaylist"
          />
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="empty-state">
        <div class="empty-icon">🔍</div>
        <h3 class="empty-title">未找到相关课程</h3>
        <p class="empty-description">
          {{ searchQuery || hasActiveFilters ? '尝试调整搜索条件或筛选器' : '暂时没有可用的课程' }}
        </p>
        <button v-if="hasActiveFilters" @click="clearAllFilters" class="btn btn-primary">
          清除所有筛选
        </button>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="pagination">
        <button 
          @click="changePage(currentPage - 1)" 
          :disabled="currentPage <= 1"
          class="page-btn"
        >
          上一页
        </button>
        
        <div class="page-numbers">
          <button 
            v-for="page in visiblePages" 
            :key="page"
            @click="changePage(page)"
            :class="['page-number', { active: page === currentPage }]"
          >
            {{ page }}
          </button>
        </div>
        
        <button 
          @click="changePage(currentPage + 1)" 
          :disabled="currentPage >= totalPages"
          class="page-btn"
        >
          下一页
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import CourseCard from '../components/CourseCard.vue'
import CourseSearch from '../components/CourseSearch.vue'
import CourseFilters from '../components/CourseFilters.vue'
import api from '../api/client'

export default {
  name: 'Courses',
  components: {
    CourseCard,
    CourseSearch,
    CourseFilters
  },
  setup() {
    const route = useRoute()
    const router = useRouter()
    
    const courses = ref([])
    const categories = ref([])
    const loading = ref(true)
    const searchQuery = ref(route.query.search || '')
    const viewMode = ref('grid')
    const currentPage = ref(1)
    const totalPages = ref(1)
    const totalCourses = ref(0)
    const pageSize = 12
    
    const filters = ref({
      category: route.query.category || '',
      level: route.query.level || '',
      price: route.query.price || ''
    })
    
    const sortBy = ref(route.query.sort || 'created_at')
    
    const fetchCourses = async () => {
      loading.value = true
      try {
        const params = {
          page: currentPage.value,
          page_size: pageSize,
          order_by: sortBy.value,
          order: 'DESC'
        }
        
        if (searchQuery.value) {
          params.search = searchQuery.value
        }
        
        if (filters.value.category) {
          params.category_id = filters.value.category
        }
        
        if (filters.value.level) {
          params.min_role = filters.value.level
        }
        
        if (filters.value.price === 'free') {
          params.is_free = true
        } else if (filters.value.price === 'paid') {
          params.is_free = false
        }
        
        const response = await api.get('/courses', { params })
        const data = response.data.data || response.data.courses || []
        
        // 添加一些模拟数据
        courses.value = data.map(course => ({
          ...course,
          rating: Math.floor(Math.random() * 2) + 4, // 4-5星评分
          isFavorited: Math.random() > 0.7, // 随机收藏状态
          category_name: course.category_name || '编程开发'
        }))
        
        totalCourses.value = response.data.total || courses.value.length
        totalPages.value = response.data.total_pages || Math.ceil(totalCourses.value / pageSize)
      } catch (error) {
        console.error('Failed to fetch courses:', error)
        courses.value = []
      } finally {
        loading.value = false
      }
    }
    
    const fetchCategories = async () => {
      try {
        const response = await api.get('/categories')
        categories.value = response.data.data || response.data.categories || []
      } catch (error) {
        console.error('Failed to fetch categories:', error)
      }
    }
    
    const displayedCourses = computed(() => courses.value)
    
    const hasActiveFilters = computed(() => {
      return searchQuery.value || 
             filters.value.category || 
             filters.value.level || 
             filters.value.price
    })
    
    const visiblePages = computed(() => {
      const pages = []
      const start = Math.max(1, currentPage.value - 2)
      const end = Math.min(totalPages.value, currentPage.value + 2)
      
      for (let i = start; i <= end; i++) {
        pages.push(i)
      }
      
      return pages
    })
    
    const formatDuration = (seconds) => {
      if (!seconds) return '0分钟'
      const hours = Math.floor(seconds / 3600)
      const minutes = Math.floor((seconds % 3600) / 60)
      
      if (hours > 0) {
        return `${hours}小时${minutes}分钟`
      }
      return `${minutes}分钟`
    }
    
    const getLevelLabel = (minRole) => {
      const levels = {
        'guest': '入门',
        'registered': '基础',
        'vip': '进阶',
        'private_tutor': '高级'
      }
      return levels[minRole] || '基础'
    }
    
    const getCategoryName = (categoryId) => {
      const category = categories.value.find(cat => cat.id == categoryId)
      return category ? category.name : '未知分类'
    }
    
    const truncateText = (text, maxLength) => {
      if (!text) return ''
      if (text.length <= maxLength) return text
      return text.substring(0, maxLength) + '...'
    }
    
    const handleSearch = () => {
      currentPage.value = 1
      updateURL()
      fetchCourses()
    }
    
    const handleSearchEvent = (data) => {
      searchQuery.value = data.query
      // 处理快速筛选器
      if (data.filters.includes('free')) {
        filters.value.price = 'free'
      }
      if (data.filters.includes('new')) {
        sortBy.value = 'created_at'
      }
      if (data.filters.includes('popular')) {
        sortBy.value = 'view_count'
      }
      if (data.filters.includes('beginner')) {
        filters.value.level = 'registered'
      }
      if (data.filters.includes('advanced')) {
        filters.value.level = 'vip'
      }
      
      handleSearch()
    }
    
    const handleFilterChange = (data) => {
      // 处理筛选器变化，但不立即搜索
      searchQuery.value = data.query
    }
    
    const handleFiltersChange = (newFilters) => {
      // 更新筛选器并重新获取数据
      Object.assign(filters.value, newFilters)
      currentPage.value = 1
      updateURL()
      fetchCourses()
    }
    
    const applyFilters = () => {
      currentPage.value = 1
      updateURL()
      fetchCourses()
    }
    
    const applySorting = () => {
      currentPage.value = 1
      updateURL()
      fetchCourses()
    }
    
    const clearSearch = () => {
      searchQuery.value = ''
      handleSearch()
    }
    
    const clearFilter = (filterKey) => {
      filters.value[filterKey] = ''
      applyFilters()
    }
    
    const clearAllFilters = () => {
      searchQuery.value = ''
      filters.value = {
        category: '',
        level: '',
        price: ''
      }
      sortBy.value = 'created_at'
      applyFilters()
    }
    
    const setViewMode = (mode) => {
      viewMode.value = mode
    }
    
    const changePage = (page) => {
      if (page >= 1 && page <= totalPages.value) {
        currentPage.value = page
        updateURL()
        fetchCourses()
        window.scrollTo({ top: 0, behavior: 'smooth' })
      }
    }
    
    const handleFavoriteToggle = async (data) => {
      try {
        const authStore = useAuthStore()
        if (!authStore.isAuthenticated) {
          router.push('/login')
          return
        }
        
        if (data.isFavorite) {
          await api.post(`/courses/${data.courseId}/favorite`)
        } else {
          await api.delete(`/courses/${data.courseId}/favorite`)
        }
      } catch (error) {
        console.error('Failed to toggle favorite:', error)
      }
    }
    
    const handleAddToPlaylist = async (courseId) => {
      try {
        const authStore = useAuthStore()
        if (!authStore.isAuthenticated) {
          router.push('/login')
          return
        }
        
        await api.post(`/courses/${courseId}/study-plan`)
        // 可以添加成功提示
      } catch (error) {
        console.error('Failed to add to playlist:', error)
      }
    }
    
    const updateURL = () => {
      const query = {}
      
      if (searchQuery.value) query.search = searchQuery.value
      if (filters.value.category) query.category = filters.value.category
      if (filters.value.level) query.level = filters.value.level
      if (filters.value.price) query.price = filters.value.price
      if (sortBy.value !== 'created_at') query.sort = sortBy.value
      if (currentPage.value > 1) query.page = currentPage.value
      
      router.replace({ query })
    }
    
    // 监听路由变化
    watch(() => route.query, (newQuery) => {
      searchQuery.value = newQuery.search || ''
      filters.value.category = newQuery.category || ''
      filters.value.level = newQuery.level || ''
      filters.value.price = newQuery.price || ''
      sortBy.value = newQuery.sort || 'created_at'
      currentPage.value = parseInt(newQuery.page) || 1
      
      fetchCourses()
    }, { immediate: false })
    
    onMounted(() => {
      fetchCategories()
      fetchCourses()
    })
    
    return {
      courses,
      categories,
      loading,
      searchQuery,
      viewMode,
      currentPage,
      totalPages,
      totalCourses,
      filters,
      sortBy,
      displayedCourses,
      hasActiveFilters,
      visiblePages,
      formatDuration,
      getLevelLabel,
      getCategoryName,
      truncateText,
      handleSearch,
      applyFilters,
      applySorting,
      clearSearch,
      clearFilter,
      clearAllFilters,
      setViewMode,
      changePage,
      handleFavoriteToggle,
      handleAddToPlaylist,
      handleSearchEvent,
      handleFilterChange,
      handleFiltersChange
    }
  }
}
</script>

<style scoped>
.courses-page {
  padding: 2rem 0;
  min-height: 70vh;
}

/* Page Header */
.page-header {
  text-align: center;
  margin-bottom: 3rem;
}

.page-title {
  font-size: 2.5rem;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 1rem;
}

.page-subtitle {
  font-size: 1.1rem;
  color: #7f8c8d;
  max-width: 600px;
  margin: 0 auto;
}

/* Search and Filters */
.search-filters-section {
  background: white;
  border-radius: 16px;
  padding: 2rem;
  margin-bottom: 3rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.search-bar {
  display: flex;
  align-items: center;
  background: #f8f9fa;
  border: 2px solid #e9ecef;
  border-radius: 12px;
  padding: 0.5rem;
  margin-bottom: 2rem;
  transition: border-color 0.3s ease;
}

.search-bar:focus-within {
  border-color: #667eea;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.search-input {
  flex: 1;
  border: none;
  outline: none;
  padding: 0.75rem 1rem;
  font-size: 1rem;
  background: transparent;
}

.search-btn {
  background: #667eea;
  border: none;
  border-radius: 8px;
  padding: 0.75rem;
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.3s ease;
}

.search-btn:hover {
  background: #5a6fd8;
}

.filters-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1.5rem;
  margin-bottom: 1.5rem;
}

.filter-group {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.filter-group label {
  font-weight: 600;
  color: #2c3e50;
  font-size: 0.9rem;
}

.filter-group select {
  padding: 0.75rem;
  border: 2px solid #e9ecef;
  border-radius: 8px;
  background: white;
  font-size: 0.9rem;
  transition: border-color 0.3s ease;
}

.filter-group select:focus {
  outline: none;
  border-color: #667eea;
}

.active-filters {
  padding-top: 1.5rem;
  border-top: 1px solid #e9ecef;
}

.filter-label {
  font-weight: 600;
  color: #2c3e50;
  margin-right: 1rem;
}

.filter-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}

.filter-tag {
  background: #667eea;
  color: white;
  padding: 0.5rem 1rem;
  border-radius: 20px;
  font-size: 0.8rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.remove-filter {
  background: none;
  border: none;
  color: white;
  cursor: pointer;
  font-size: 1.2rem;
  line-height: 1;
  padding: 0;
  margin-left: 0.25rem;
}

.clear-all-btn {
  background: #e74c3c;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 20px;
  font-size: 0.8rem;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.clear-all-btn:hover {
  background: #c0392b;
}

/* Results Summary */
.results-summary {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
  padding: 1rem 0;
}

.results-count {
  font-size: 1.1rem;
  font-weight: 600;
  color: #2c3e50;
}

.view-toggle {
  display: flex;
  gap: 0.5rem;
}

.view-btn {
  background: white;
  border: 2px solid #e9ecef;
  border-radius: 8px;
  padding: 0.75rem;
  cursor: pointer;
  color: #7f8c8d;
  transition: all 0.3s ease;
  display: flex;
  align-items: center;
  justify-content: center;
}

.view-btn:hover {
  border-color: #667eea;
  color: #667eea;
}

.view-btn.active {
  background: #667eea;
  border-color: #667eea;
  color: white;
}

/* Loading State */
.loading-state {
  text-align: center;
  padding: 4rem 2rem;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #667eea;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 1rem;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* Main Content Area */
.main-content {
  display: grid;
  grid-template-columns: 300px 1fr;
  gap: 2rem;
  align-items: start;
}

.filters-sidebar {
  position: sticky;
  top: 2rem;
}

/* Courses Container */
.courses-container {
  margin-bottom: 3rem;
}

.courses-container.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 1.5rem;
}

.courses-container.list {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

/* Empty State */
.empty-state {
  text-align: center;
  padding: 4rem 2rem;
}

.empty-icon {
  font-size: 4rem;
  margin-bottom: 1rem;
}

.empty-title {
  font-size: 1.5rem;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 1rem;
}

.empty-description {
  color: #7f8c8d;
  margin-bottom: 2rem;
  max-width: 400px;
  margin-left: auto;
  margin-right: auto;
}

/* Pagination */
.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 1rem;
  margin-top: 3rem;
}

.page-btn {
  background: white;
  border: 2px solid #e9ecef;
  border-radius: 8px;
  padding: 0.75rem 1.5rem;
  cursor: pointer;
  font-weight: 600;
  transition: all 0.3s ease;
  color: #2c3e50;
}

.page-btn:hover:not(:disabled) {
  border-color: #667eea;
  color: #667eea;
}

.page-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.page-numbers {
  display: flex;
  gap: 0.5rem;
}

.page-number {
  background: white;
  border: 2px solid #e9ecef;
  border-radius: 8px;
  padding: 0.75rem 1rem;
  cursor: pointer;
  font-weight: 600;
  transition: all 0.3s ease;
  color: #2c3e50;
  min-width: 44px;
  text-align: center;
}

.page-number:hover {
  border-color: #667eea;
  color: #667eea;
}

.page-number.active {
  background: #667eea;
  border-color: #667eea;
  color: white;
}

/* Button Styles */
.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 8px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: all 0.3s ease;
  font-size: 0.9rem;
}

.btn-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(102, 126, 234, 0.3);
}

/* Responsive Design */
@media (max-width: 1024px) {
  .main-content {
    grid-template-columns: 250px 1fr;
    gap: 1.5rem;
  }
  
  .courses-container.grid {
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  }
}

@media (max-width: 768px) {
  .courses-page {
    padding: 1rem 0;
  }
  
  .page-title {
    font-size: 2rem;
  }
  
  .search-filters-section {
    padding: 1.5rem;
  }
  
  .filters-row {
    grid-template-columns: 1fr;
  }
  
  .results-summary {
    flex-direction: column;
    gap: 1rem;
    align-items: stretch;
  }
  
  .main-content {
    grid-template-columns: 1fr;
    gap: 1rem;
  }
  
  .filters-sidebar {
    position: static;
    order: -1;
  }
  
  .courses-container.grid {
    grid-template-columns: 1fr;
  }
  
  .pagination {
    flex-wrap: wrap;
  }
  
  .page-numbers {
    order: -1;
    justify-content: center;
    width: 100%;
  }
}

@media (max-width: 480px) {
  .search-filters-section {
    padding: 1rem;
  }
  
  .filter-tags {
    flex-direction: column;
    align-items: stretch;
  }
  
  .filter-tag {
    justify-content: space-between;
  }
}
</style>