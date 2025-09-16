<template>
  <div class="favorites">
    <Breadcrumb :items="breadcrumbItems" />
    
    <div class="container">
      <div class="page-header">
        <h1>我的收藏</h1>
        <p>您收藏的所有课程</p>
      </div>
      
      <div class="favorites-filters">
        <div class="filter-group">
          <label>排序：</label>
          <select v-model="sortBy" @change="handleSortChange">
            <option value="created_at">收藏时间</option>
            <option value="title">课程标题</option>
            <option value="view_count">观看次数</option>
            <option value="updated_at">更新时间</option>
          </select>
        </div>
        
        <div class="filter-group">
          <label>分类：</label>
          <select v-model="categoryFilter" @change="handleFilterChange">
            <option value="">全部分类</option>
            <option v-for="category in categories" :key="category.id" :value="category.id">
              {{ category.name }}
            </option>
          </select>
        </div>
        
        <div class="filter-group">
          <label>
            <input type="checkbox" v-model="freeOnly" @change="handleFilterChange" />
            仅显示免费课程
          </label>
        </div>
        
        <div class="actions">
          <button 
            v-if="selectedCourses.length > 0" 
            class="btn btn-danger"
            @click="handleBatchRemove"
          >
            批量移除 ({{ selectedCourses.length }})
          </button>
        </div>
      </div>
      
      <div v-if="loading" class="loading-container">
        <Loading text="加载中..." />
      </div>
      
      <div v-else-if="filteredFavorites.length === 0" class="no-favorites">
        <div class="no-favorites-icon">
          <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
            <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"></path>
          </svg>
        </div>
        <h3>暂无收藏的课程</h3>
        <p>浏览课程时点击收藏按钮，您喜欢的课程会出现在这里</p>
        <router-link to="/courses" class="btn btn-primary">浏览课程</router-link>
      </div>
      
      <div v-else class="favorites-content">
        <div class="favorites-header">
          <div class="select-all">
            <label>
              <input 
                type="checkbox" 
                :checked="isAllSelected"
                @change="handleSelectAll"
              />
              全选
            </label>
          </div>
          <div class="favorites-count">
            共 {{ filteredFavorites.length }} 门课程
          </div>
        </div>
        
        <div class="favorites-grid">
          <div 
            v-for="favorite in filteredFavorites" 
            :key="favorite.id" 
            class="favorite-item"
            :class="{ selected: selectedCourses.includes(favorite.course.id) }"
          >
            <div class="favorite-checkbox">
              <input 
                type="checkbox" 
                :value="favorite.course.id"
                v-model="selectedCourses"
              />
            </div>
            
            <CourseCard 
              :course="favorite.course"
              :show-quick-actions="true"
              @favorite-toggle="handleFavoriteToggle"
              @add-to-playlist="handleAddToPlaylist"
            />
            
            <div class="favorite-meta">
              <span class="favorite-date">
                收藏于 {{ formatDate(favorite.created_at) }}
              </span>
              <button 
                class="remove-btn"
                @click="handleRemoveFavorite(favorite.course.id)"
                title="移除收藏"
              >
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <line x1="18" y1="6" x2="6" y2="18"></line>
                  <line x1="6" y1="6" x2="18" y2="18"></line>
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import Breadcrumb from '../../components/Breadcrumb.vue'
import Loading from '../../components/Loading.vue'
import CourseCard from '../../components/CourseCard.vue'
import api from '../../api/client'

export default {
  name: 'Favorites',
  components: {
    Breadcrumb,
    Loading,
    CourseCard
  },
  setup() {
    const favorites = ref([])
    const categories = ref([])
    const loading = ref(true)
    const selectedCourses = ref([])
    
    // Filters
    const sortBy = ref('created_at')
    const categoryFilter = ref('')
    const freeOnly = ref(false)
    
    const breadcrumbItems = computed(() => [
      { text: '我的收藏', to: null }
    ])
    
    const filteredFavorites = computed(() => {
      let filtered = [...favorites.value]
      
      // Filter by category
      if (categoryFilter.value) {
        filtered = filtered.filter(favorite => 
          favorite.course.category_id === categoryFilter.value
        )
      }
      
      // Filter by free only
      if (freeOnly.value) {
        filtered = filtered.filter(favorite => favorite.course.is_free)
      }
      
      // Sort favorites
      filtered.sort((a, b) => {
        switch (sortBy.value) {
          case 'title':
            return a.course.title.localeCompare(b.course.title)
          case 'view_count':
            return (b.course.view_count || 0) - (a.course.view_count || 0)
          case 'updated_at':
            return new Date(b.course.updated_at) - new Date(a.course.updated_at)
          case 'created_at':
          default:
            return new Date(b.created_at) - new Date(a.created_at)
        }
      })
      
      return filtered
    })
    
    const isAllSelected = computed(() => {
      return filteredFavorites.value.length > 0 && 
             selectedCourses.value.length === filteredFavorites.value.length
    })
    
    const fetchFavorites = async () => {
      loading.value = true
      
      try {
        const response = await api.get('/user/favorites')
        favorites.value = response.data.favorites || []
        
      } catch (error) {
        console.error('Failed to fetch favorites:', error)
        
        // Mock data for demonstration
        favorites.value = [
          {
            id: 1,
            created_at: '2024-01-15T10:30:00Z',
            course: {
              id: 1,
              title: 'Vue.js 完整教程',
              description: '从零开始学习 Vue.js 框架',
              instructor: '张老师',
              cover_url: '/placeholder-course.jpg',
              total_duration: 7200,
              lesson_count: 24,
              is_free: false,
              view_count: 1250,
              category_id: 1,
              tags: ['Vue.js', '前端', 'JavaScript'],
              updated_at: '2024-01-10T15:20:00Z'
            }
          },
          {
            id: 2,
            created_at: '2024-01-12T14:15:00Z',
            course: {
              id: 2,
              title: 'React 实战项目',
              description: '通过实际项目学习 React',
              instructor: '李老师',
              cover_url: '/placeholder-course.jpg',
              total_duration: 9600,
              lesson_count: 32,
              is_free: true,
              view_count: 890,
              category_id: 1,
              tags: ['React', '前端', 'JavaScript'],
              updated_at: '2024-01-08T09:45:00Z'
            }
          }
        ]
      } finally {
        loading.value = false
      }
    }
    
    const fetchCategories = async () => {
      try {
        const response = await api.get('/categories')
        categories.value = response.data.categories || []
      } catch (error) {
        console.error('Failed to fetch categories:', error)
      }
    }
    
    const formatDate = (dateString) => {
      const date = new Date(dateString)
      return date.toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: 'long',
        day: 'numeric'
      })
    }
    
    const handleSortChange = () => {
      // Sorting is handled by computed property
    }
    
    const handleFilterChange = () => {
      // Filtering is handled by computed property
    }
    
    const handleSelectAll = (event) => {
      if (event.target.checked) {
        selectedCourses.value = filteredFavorites.value.map(favorite => favorite.course.id)
      } else {
        selectedCourses.value = []
      }
    }
    
    const handleFavoriteToggle = async (data) => {
      try {
        if (!data.isFavorite) {
          // Remove from favorites list
          favorites.value = favorites.value.filter(favorite => 
            favorite.course.id !== data.courseId
          )
          // Remove from selected courses
          selectedCourses.value = selectedCourses.value.filter(id => 
            id !== data.courseId
          )
        }
      } catch (error) {
        console.error('Failed to toggle favorite:', error)
      }
    }
    
    const handleRemoveFavorite = async (courseId) => {
      try {
        await api.delete(`/courses/${courseId}/favorite`)
        favorites.value = favorites.value.filter(favorite => 
          favorite.course.id !== courseId
        )
        selectedCourses.value = selectedCourses.value.filter(id => id !== courseId)
      } catch (error) {
        console.error('Failed to remove favorite:', error)
      }
    }
    
    const handleBatchRemove = async () => {
      if (selectedCourses.value.length === 0) return
      
      try {
        // Remove selected favorites
        await Promise.all(
          selectedCourses.value.map(courseId => 
            api.delete(`/courses/${courseId}/favorite`)
          )
        )
        
        // Update local state
        favorites.value = favorites.value.filter(favorite => 
          !selectedCourses.value.includes(favorite.course.id)
        )
        selectedCourses.value = []
        
      } catch (error) {
        console.error('Failed to batch remove favorites:', error)
      }
    }
    
    const handleAddToPlaylist = (courseId) => {
      // TODO: Implement add to playlist functionality
      console.log('Add to playlist:', courseId)
    }
    
    onMounted(() => {
      fetchFavorites()
      fetchCategories()
    })
    
    return {
      favorites,
      categories,
      loading,
      selectedCourses,
      sortBy,
      categoryFilter,
      freeOnly,
      breadcrumbItems,
      filteredFavorites,
      isAllSelected,
      formatDate,
      handleSortChange,
      handleFilterChange,
      handleSelectAll,
      handleFavoriteToggle,
      handleRemoveFavorite,
      handleBatchRemove,
      handleAddToPlaylist
    }
  }
}
</script>

<style scoped>
.favorites {
  min-height: 100vh;
}

.page-header {
  margin-bottom: 2rem;
}

.page-header h1 {
  font-size: 2.5rem;
  margin-bottom: 0.5rem;
}

.page-header p {
  color: #666;
  font-size: 1.1rem;
}

.favorites-filters {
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

.actions {
  margin-left: auto;
}

.btn-danger {
  background: #e74c3c;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.btn-danger:hover {
  background: #c0392b;
}

.loading-container {
  text-align: center;
  padding: 4rem 0;
}

.no-favorites {
  text-align: center;
  padding: 4rem 2rem;
}

.no-favorites-icon {
  color: #ccc;
  margin-bottom: 1rem;
}

.no-favorites h3 {
  color: #666;
  margin-bottom: 0.5rem;
}

.no-favorites p {
  color: #999;
  margin-bottom: 2rem;
}

.favorites-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
  padding: 1rem;
  background: #f8f9fa;
  border-radius: 8px;
}

.select-all label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.favorites-count {
  color: #666;
  font-size: 0.9rem;
}

.favorites-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1.5rem;
}

.favorite-item {
  position: relative;
  border-radius: 8px;
  transition: all 0.3s ease;
}

.favorite-item.selected {
  transform: scale(0.98);
  box-shadow: 0 0 0 2px #3498db;
}

.favorite-checkbox {
  position: absolute;
  top: 1rem;
  left: 1rem;
  z-index: 10;
  background: white;
  border-radius: 4px;
  padding: 0.25rem;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.favorite-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem;
  background: white;
  border-top: 1px solid #eee;
  border-radius: 0 0 8px 8px;
}

.favorite-date {
  color: #666;
  font-size: 0.85rem;
}

.remove-btn {
  background: none;
  border: none;
  color: #e74c3c;
  cursor: pointer;
  padding: 0.25rem;
  border-radius: 4px;
  transition: all 0.3s ease;
}

.remove-btn:hover {
  background: #fdf2f2;
  transform: scale(1.1);
}

@media (max-width: 768px) {
  .page-header h1 {
    font-size: 2rem;
  }
  
  .favorites-filters {
    flex-direction: column;
    align-items: stretch;
  }
  
  .filter-group {
    justify-content: space-between;
  }
  
  .actions {
    margin-left: 0;
  }
  
  .favorites-header {
    flex-direction: column;
    gap: 1rem;
  }
  
  .favorites-grid {
    grid-template-columns: 1fr;
  }
}
</style>