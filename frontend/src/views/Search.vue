<template>
  <div class="search-page">
    <Breadcrumb :items="breadcrumbItems" />
    
    <div class="container">
      <div class="search-header">
        <h1>搜索结果</h1>
        <p v-if="searchQuery" class="search-query">
          关键词：<strong>{{ searchQuery }}</strong>
          <span v-if="!loading" class="search-count">（共找到 {{ totalResults }} 个结果）</span>
        </p>
      </div>
      
      <div class="search-content">
        <!-- Search Filters -->
        <div class="search-filters">
          <div class="filter-group">
            <label>分类：</label>
            <select v-model="selectedCategory" @change="handleFilterChange">
              <option value="">全部分类</option>
              <option v-for="category in categories" :key="category.id" :value="category.id">
                {{ category.name }}
              </option>
            </select>
          </div>
          
          <div class="filter-group">
            <label>排序：</label>
            <select v-model="sortBy" @change="handleFilterChange">
              <option value="relevance">相关度</option>
              <option value="created_at">最新发布</option>
              <option value="view_count">最多观看</option>
              <option value="favorite_count">最多收藏</option>
            </select>
          </div>
          
          <div class="filter-group">
            <label>
              <input type="checkbox" v-model="freeOnly" @change="handleFilterChange" />
              仅显示免费课程
            </label>
          </div>
          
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
      </div>
      
      <div v-if="loading" class="loading-container">
        <Loading text="搜索中..." />
      </div>
      
      <div v-else-if="courses.length === 0" class="no-results">
        <div class="no-results-icon">
          <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
            <circle cx="11" cy="11" r="8"></circle>
            <path d="m21 21-4.35-4.35"></path>
          </svg>
        </div>
        <h3>未找到相关课程</h3>
        <p>尝试使用其他关键词或调整筛选条件</p>
        <router-link to="/courses" class="btn btn-primary">浏览所有课程</router-link>
      </div>
      
      <div v-else class="search-results">
        <div :class="['results-container', viewMode]">
          <CourseCard 
            v-for="course in courses" 
            :key="course.id" 
            :course="course"
            :horizontal="viewMode === 'list'"
            :show-quick-actions="true"
            @favorite-toggle="handleFavoriteToggle"
            @add-to-playlist="handleAddToPlaylist"
          />
        </div>
        
        <div v-if="hasMoreResults" class="load-more">
          <button 
            class="btn btn-secondary" 
            @click="loadMore"
            :disabled="loadingMore"
          >
            {{ loadingMore ? '加载中...' : '加载更多' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Breadcrumb from '../components/Breadcrumb.vue'
import Loading from '../components/Loading.vue'
import CourseCard from '../components/CourseCard.vue'
import api from '../api/client'

export default {
  name: 'Search',
  components: {
    Breadcrumb,
    Loading,
    CourseCard
  },
  setup() {
    const route = useRoute()
    const router = useRouter()
    
    const courses = ref([])
    const categories = ref([])
    const loading = ref(false)
    const loadingMore = ref(false)
    const currentPage = ref(1)
    const totalResults = ref(0)
    const hasMoreResults = ref(false)
    
    // Filters
    const searchQuery = ref('')
    const selectedCategory = ref('')
    const sortBy = ref('relevance')
    const freeOnly = ref(false)
    const viewMode = ref('grid')
    
    const breadcrumbItems = computed(() => [
      { text: '搜索结果', to: null }
    ])
    
    const searchCourses = async (reset = true) => {
      if (reset) {
        loading.value = true
        currentPage.value = 1
        courses.value = []
      } else {
        loadingMore.value = true
      }
      
      try {
        const params = {
          query: searchQuery.value,
          page: currentPage.value,
          page_size: 12,
          order_by: sortBy.value === 'relevance' ? 'created_at' : sortBy.value,
          order: 'DESC'
        }
        
        if (selectedCategory.value) {
          params.category_id = selectedCategory.value
        }
        
        if (freeOnly.value) {
          params.is_free = true
        }
        
        const response = await api.get('/courses/search', { params })
        const newCourses = response.data.data || response.data.courses || []
        
        if (reset) {
          courses.value = newCourses
        } else {
          courses.value.push(...newCourses)
        }
        
        totalResults.value = response.data.total || newCourses.length
        hasMoreResults.value = newCourses.length === params.page_size
        
      } catch (error) {
        console.error('Search failed:', error)
        courses.value = []
        totalResults.value = 0
        hasMoreResults.value = false
      } finally {
        loading.value = false
        loadingMore.value = false
      }
    }
    
    const loadCategories = async () => {
      try {
        const response = await api.get('/categories')
        categories.value = response.data.data || response.data.categories || []
      } catch (error) {
        console.error('Failed to load categories:', error)
      }
    }
    
    const handleFilterChange = () => {
      searchCourses(true)
    }
    
    const loadMore = () => {
      currentPage.value++
      searchCourses(false)
    }
    
    const handleFavoriteToggle = async (data) => {
      try {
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
        await api.post(`/courses/${courseId}/study-plan`)
        // 可以添加成功提示
      } catch (error) {
        console.error('Failed to add to playlist:', error)
      }
    }
    
    const setViewMode = (mode) => {
      viewMode.value = mode
    }
    
    // Watch for route changes
    watch(() => route.query, (newQuery) => {
      searchQuery.value = newQuery.search || newQuery.q || ''
      selectedCategory.value = newQuery.category || ''
      sortBy.value = newQuery.sort || 'relevance'
      freeOnly.value = newQuery.free === 'true'
      
      if (searchQuery.value) {
        searchCourses(true)
      }
    }, { immediate: true })
    
    onMounted(() => {
      loadCategories()
    })
    
    return {
      courses,
      categories,
      loading,
      loadingMore,
      totalResults,
      hasMoreResults,
      searchQuery,
      selectedCategory,
      sortBy,
      freeOnly,
      viewMode,
      breadcrumbItems,
      handleFilterChange,
      loadMore,
      handleFavoriteToggle,
      handleAddToPlaylist,
      setViewMode
    }
  }
}
</script>

<style scoped>
.search-page {
  min-height: 100vh;
}

.search-header {
  margin-bottom: 2rem;
}

.search-header h1 {
  margin-bottom: 0.5rem;
}

.search-query {
  color: #666;
  font-size: 1rem;
}

.search-count {
  color: #999;
  font-weight: normal;
}

.search-content {
  margin-bottom: 2rem;
}

.search-filters {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 2rem;
  margin-bottom: 2rem;
  padding: 1.5rem;
  background: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  flex-wrap: wrap;
}

.filter-group {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.filter-group label {
  font-weight: 600;
  white-space: nowrap;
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

.loading-container {
  text-align: center;
  padding: 4rem 0;
}

.no-results {
  text-align: center;
  padding: 4rem 2rem;
}

.no-results-icon {
  color: #ccc;
  margin-bottom: 1rem;
}

.no-results h3 {
  color: #666;
  margin-bottom: 0.5rem;
}

.no-results p {
  color: #999;
  margin-bottom: 2rem;
}

.results-container {
  margin-bottom: 2rem;
}

.results-container.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 1.5rem;
}

.results-container.list {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.load-more {
  text-align: center;
  padding: 2rem 0;
}

@media (max-width: 768px) {
  .search-filters {
    flex-direction: column;
    gap: 1rem;
  }
  
  .filter-group {
    width: 100%;
    justify-content: space-between;
  }
  
  .filter-group select {
    flex: 1;
    max-width: 200px;
  }
  
  .results-container.grid {
    grid-template-columns: 1fr;
  }
}
</style>