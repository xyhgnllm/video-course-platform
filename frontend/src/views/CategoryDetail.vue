<template>
  <div class="category-detail">
    <Breadcrumb :items="breadcrumbItems" />
    
    <div class="container">
      <div v-if="loading" class="loading-container">
        <Loading text="加载中..." />
      </div>
      
      <div v-else-if="category" class="category-content">
        <div class="category-header">
          <h1>{{ category.name }}</h1>
          <p v-if="category.description" class="category-description">
            {{ category.description }}
          </p>
          <div class="category-stats">
            <span class="stat-item">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"></path>
                <path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"></path>
              </svg>
              {{ courses.length }} 门课程
            </span>
            <span class="stat-item">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"></path>
                <circle cx="9" cy="7" r="4"></circle>
                <path d="M22 21v-2a4 4 0 0 0-3-3.87"></path>
                <path d="M16 3.13a4 4 0 0 1 0 7.75"></path>
              </svg>
              {{ totalStudents }} 名学员
            </span>
          </div>
        </div>
        
        <div class="category-filters">
          <div class="filter-group">
            <label>排序：</label>
            <select v-model="sortBy" @change="handleSortChange">
              <option value="created_at">最新发布</option>
              <option value="view_count">最多观看</option>
              <option value="favorite_count">最多收藏</option>
              <option value="title">按标题</option>
            </select>
          </div>
          
          <div class="filter-group">
            <label>难度：</label>
            <select v-model="difficultyFilter" @change="handleFilterChange">
              <option value="">全部难度</option>
              <option value="beginner">初级</option>
              <option value="intermediate">中级</option>
              <option value="advanced">高级</option>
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
              class="view-btn" 
              :class="{ active: viewMode === 'grid' }"
              @click="viewMode = 'grid'"
            >
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="3" y="3" width="7" height="7"></rect>
                <rect x="14" y="3" width="7" height="7"></rect>
                <rect x="14" y="14" width="7" height="7"></rect>
                <rect x="3" y="14" width="7" height="7"></rect>
              </svg>
            </button>
            <button 
              class="view-btn" 
              :class="{ active: viewMode === 'list' }"
              @click="viewMode = 'list'"
            >
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="8" y1="6" x2="21" y2="6"></line>
                <line x1="8" y1="12" x2="21" y2="12"></line>
                <line x1="8" y1="18" x2="21" y2="18"></line>
                <line x1="3" y1="6" x2="3.01" y2="6"></line>
                <line x1="3" y1="12" x2="3.01" y2="12"></line>
                <line x1="3" y1="18" x2="3.01" y2="18"></line>
              </svg>
            </button>
          </div>
        </div>
        
        <div v-if="filteredCourses.length === 0" class="no-courses">
          <div class="no-courses-icon">
            <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
              <path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"></path>
              <path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"></path>
            </svg>
          </div>
          <h3>暂无课程</h3>
          <p>该分类下暂时没有符合条件的课程</p>
          <router-link to="/courses" class="btn btn-primary">浏览其他课程</router-link>
        </div>
        
        <div v-else class="courses-grid" :class="{ 'courses-list': viewMode === 'list' }">
          <CourseCard 
            v-for="course in filteredCourses" 
            :key="course.id" 
            :course="course"
            :horizontal="viewMode === 'list'"
            @favorite-toggle="handleFavoriteToggle"
          />
        </div>
      </div>
      
      <div v-else class="error">
        <h2>分类未找到</h2>
        <p>抱歉，您访问的分类不存在或已被删除。</p>
        <router-link to="/categories" class="btn btn-primary">返回分类列表</router-link>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import Breadcrumb from '../components/Breadcrumb.vue'
import Loading from '../components/Loading.vue'
import CourseCard from '../components/CourseCard.vue'
import api from '../api/client'

export default {
  name: 'CategoryDetail',
  components: {
    Breadcrumb,
    Loading,
    CourseCard
  },
  setup() {
    const route = useRoute()
    
    const category = ref(null)
    const courses = ref([])
    const loading = ref(true)
    
    // Filters
    const sortBy = ref('created_at')
    const difficultyFilter = ref('')
    const freeOnly = ref(false)
    const viewMode = ref('grid')
    
    const breadcrumbItems = computed(() => {
      const items = [
        { text: '分类', to: '/categories' }
      ]
      
      if (category.value) {
        items.push({ text: category.value.name, to: null })
      }
      
      return items
    })
    
    const totalStudents = computed(() => {
      return courses.value.reduce((total, course) => {
        return total + (course.student_count || 0)
      }, 0)
    })
    
    const filteredCourses = computed(() => {
      let filtered = [...courses.value]
      
      // Filter by difficulty
      if (difficultyFilter.value) {
        filtered = filtered.filter(course => 
          course.difficulty === difficultyFilter.value
        )
      }
      
      // Filter by free only
      if (freeOnly.value) {
        filtered = filtered.filter(course => course.is_free)
      }
      
      // Sort courses
      filtered.sort((a, b) => {
        switch (sortBy.value) {
          case 'title':
            return a.title.localeCompare(b.title)
          case 'view_count':
            return (b.view_count || 0) - (a.view_count || 0)
          case 'favorite_count':
            return (b.favorite_count || 0) - (a.favorite_count || 0)
          case 'created_at':
          default:
            return new Date(b.created_at) - new Date(a.created_at)
        }
      })
      
      return filtered
    })
    
    const fetchCategoryAndCourses = async () => {
      loading.value = true
      
      try {
        // Fetch category details
        const categoryResponse = await api.get(`/categories/${route.params.id}`)
        category.value = categoryResponse.data.category || categoryResponse.data
        
        // Fetch courses in this category
        const coursesResponse = await api.get(`/courses/category/${route.params.id}`)
        courses.value = coursesResponse.data.courses || coursesResponse.data || []
        
      } catch (error) {
        console.error('Failed to fetch category or courses:', error)
        category.value = null
        courses.value = []
      } finally {
        loading.value = false
      }
    }
    
    const handleSortChange = () => {
      // Sorting is handled by computed property
    }
    
    const handleFilterChange = () => {
      // Filtering is handled by computed property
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
    
    // Watch for route changes
    watch(() => route.params.id, () => {
      if (route.params.id) {
        fetchCategoryAndCourses()
      }
    }, { immediate: true })
    
    return {
      category,
      courses,
      loading,
      sortBy,
      difficultyFilter,
      freeOnly,
      viewMode,
      breadcrumbItems,
      totalStudents,
      filteredCourses,
      handleSortChange,
      handleFilterChange,
      handleFavoriteToggle
    }
  }
}
</script>

<style scoped>
.category-detail {
  min-height: 100vh;
}

.loading-container {
  text-align: center;
  padding: 4rem 0;
}

.category-header {
  margin-bottom: 2rem;
  padding: 2rem;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 12px;
}

.category-header h1 {
  font-size: 2.5rem;
  margin-bottom: 1rem;
}

.category-description {
  font-size: 1.1rem;
  margin-bottom: 1.5rem;
  opacity: 0.9;
}

.category-stats {
  display: flex;
  gap: 2rem;
}

.stat-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 1rem;
}

.category-filters {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
  padding: 1rem;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  flex-wrap: wrap;
  gap: 1rem;
}

.filter-group {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.filter-group label {
  font-weight: 500;
  white-space: nowrap;
}

.filter-group select {
  padding: 0.5rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  background: white;
}

.view-toggle {
  display: flex;
  gap: 0.25rem;
}

.view-btn {
  padding: 0.5rem;
  border: 1px solid #ddd;
  background: white;
  cursor: pointer;
  transition: all 0.3s ease;
}

.view-btn:first-child {
  border-radius: 4px 0 0 4px;
}

.view-btn:last-child {
  border-radius: 0 4px 4px 0;
}

.view-btn.active {
  background: #3498db;
  color: white;
  border-color: #3498db;
}

.no-courses {
  text-align: center;
  padding: 4rem 2rem;
}

.no-courses-icon {
  color: #ccc;
  margin-bottom: 1rem;
}

.no-courses h3 {
  color: #666;
  margin-bottom: 0.5rem;
}

.no-courses p {
  color: #999;
  margin-bottom: 2rem;
}

.courses-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1.5rem;
}

.courses-list {
  grid-template-columns: 1fr;
  gap: 1rem;
}

.error {
  text-align: center;
  padding: 4rem 2rem;
}

.error h2 {
  color: #666;
  margin-bottom: 1rem;
}

.error p {
  color: #999;
  margin-bottom: 2rem;
}

@media (max-width: 768px) {
  .category-header {
    padding: 1.5rem;
  }
  
  .category-header h1 {
    font-size: 2rem;
  }
  
  .category-stats {
    flex-direction: column;
    gap: 1rem;
  }
  
  .category-filters {
    flex-direction: column;
    align-items: stretch;
  }
  
  .filter-group {
    justify-content: space-between;
  }
  
  .view-toggle {
    align-self: center;
  }
  
  .courses-grid {
    grid-template-columns: 1fr;
  }
}
</style>