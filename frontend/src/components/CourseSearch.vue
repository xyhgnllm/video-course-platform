<template>
  <div class="course-search">
    <div class="search-container">
      <div class="search-input-wrapper">
        <input
          ref="searchInput"
          v-model="searchQuery"
          type="text"
          class="search-input"
          :placeholder="placeholder"
          @input="handleInput"
          @keyup.enter="handleSearch"
          @focus="showSuggestions = true"
          @blur="handleBlur"
        />
        <button class="search-button" @click="handleSearch" :disabled="loading">
          <svg v-if="!loading" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="11" cy="11" r="8"></circle>
            <path d="m21 21-4.35-4.35"></path>
          </svg>
          <div v-else class="loading-spinner"></div>
        </button>
      </div>
      
      <!-- Search Suggestions -->
      <div v-if="showSuggestions && suggestions.length > 0" class="suggestions-dropdown">
        <div class="suggestions-header">
          <span class="suggestions-title">搜索建议</span>
          <button @click="clearSuggestions" class="clear-suggestions">清除</button>
        </div>
        <div class="suggestions-list">
          <button
            v-for="(suggestion, index) in suggestions"
            :key="index"
            class="suggestion-item"
            @mousedown="selectSuggestion(suggestion)"
          >
            <svg class="suggestion-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <path d="m21 21-4.35-4.35"></path>
            </svg>
            <span class="suggestion-text">{{ suggestion }}</span>
          </button>
        </div>
      </div>
      
      <!-- Recent Searches -->
      <div v-if="showSuggestions && recentSearches.length > 0 && !searchQuery" class="suggestions-dropdown">
        <div class="suggestions-header">
          <span class="suggestions-title">最近搜索</span>
          <button @click="clearRecentSearches" class="clear-suggestions">清除</button>
        </div>
        <div class="suggestions-list">
          <button
            v-for="(search, index) in recentSearches"
            :key="index"
            class="suggestion-item recent-search"
            @mousedown="selectSuggestion(search)"
          >
            <svg class="suggestion-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="3"></circle>
              <path d="M12 1v6m0 6v6m11-7h-6m-6 0H1"></path>
            </svg>
            <span class="suggestion-text">{{ search }}</span>
            <button @click.stop="removeRecentSearch(index)" class="remove-recent">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </button>
        </div>
      </div>
    </div>
    
    <!-- Quick Filters -->
    <div v-if="showQuickFilters" class="quick-filters">
      <span class="filter-label">快速筛选：</span>
      <div class="filter-buttons">
        <button
          v-for="filter in quickFilters"
          :key="filter.key"
          :class="['filter-btn', { active: activeFilters.includes(filter.key) }]"
          @click="toggleFilter(filter.key)"
        >
          {{ filter.label }}
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { debounce } from '../utils/debounce'

export default {
  name: 'CourseSearch',
  props: {
    placeholder: {
      type: String,
      default: '搜索课程、讲师或关键词...'
    },
    showQuickFilters: {
      type: Boolean,
      default: true
    },
    initialQuery: {
      type: String,
      default: ''
    }
  },
  emits: ['search', 'filter-change'],
  setup(props, { emit }) {
    const router = useRouter()
    const searchInput = ref(null)
    const searchQuery = ref(props.initialQuery)
    const showSuggestions = ref(false)
    const loading = ref(false)
    const suggestions = ref([])
    const recentSearches = ref([])
    const activeFilters = ref([])
    
    const quickFilters = [
      { key: 'free', label: '免费课程' },
      { key: 'new', label: '最新发布' },
      { key: 'popular', label: '热门课程' },
      { key: 'beginner', label: '入门级' },
      { key: 'advanced', label: '进阶级' }
    ]
    
    // 加载本地存储的搜索历史
    const loadRecentSearches = () => {
      try {
        const stored = localStorage.getItem('recentSearches')
        if (stored) {
          recentSearches.value = JSON.parse(stored).slice(0, 5)
        }
      } catch (error) {
        console.error('Failed to load recent searches:', error)
      }
    }
    
    // 保存搜索历史
    const saveRecentSearch = (query) => {
      if (!query.trim()) return
      
      const searches = recentSearches.value.filter(s => s !== query)
      searches.unshift(query)
      recentSearches.value = searches.slice(0, 5)
      
      try {
        localStorage.setItem('recentSearches', JSON.stringify(recentSearches.value))
      } catch (error) {
        console.error('Failed to save recent search:', error)
      }
    }
    
    // 获取搜索建议
    const fetchSuggestions = debounce(async (query) => {
      if (!query.trim() || query.length < 2) {
        suggestions.value = []
        return
      }
      
      try {
        // 这里可以调用API获取搜索建议
        // const response = await api.get('/search/suggestions', { params: { q: query } })
        // suggestions.value = response.data.suggestions || []
        
        // 临时使用模拟数据
        const mockSuggestions = [
          'JavaScript基础教程',
          'Vue.js实战开发',
          'React入门指南',
          'Node.js后端开发',
          'Python数据分析',
          'Go语言编程'
        ].filter(s => s.toLowerCase().includes(query.toLowerCase()))
        
        suggestions.value = mockSuggestions.slice(0, 5)
      } catch (error) {
        console.error('Failed to fetch suggestions:', error)
        suggestions.value = []
      }
    }, 300)
    
    const handleInput = () => {
      fetchSuggestions(searchQuery.value)
    }
    
    const handleSearch = () => {
      const query = searchQuery.value.trim()
      if (!query) return
      
      loading.value = true
      saveRecentSearch(query)
      showSuggestions.value = false
      
      // 发送搜索事件
      emit('search', {
        query,
        filters: activeFilters.value
      })
      
      // 导航到搜索页面
      router.push({
        path: '/search',
        query: { 
          search: query,
          ...getFilterParams()
        }
      })
      
      setTimeout(() => {
        loading.value = false
      }, 500)
    }
    
    const handleBlur = () => {
      // 延迟隐藏建议，以便点击建议项
      setTimeout(() => {
        showSuggestions.value = false
      }, 200)
    }
    
    const selectSuggestion = (suggestion) => {
      searchQuery.value = suggestion
      showSuggestions.value = false
      nextTick(() => {
        handleSearch()
      })
    }
    
    const clearSuggestions = () => {
      suggestions.value = []
      showSuggestions.value = false
    }
    
    const clearRecentSearches = () => {
      recentSearches.value = []
      localStorage.removeItem('recentSearches')
    }
    
    const removeRecentSearch = (index) => {
      recentSearches.value.splice(index, 1)
      try {
        localStorage.setItem('recentSearches', JSON.stringify(recentSearches.value))
      } catch (error) {
        console.error('Failed to update recent searches:', error)
      }
    }
    
    const toggleFilter = (filterKey) => {
      const index = activeFilters.value.indexOf(filterKey)
      if (index > -1) {
        activeFilters.value.splice(index, 1)
      } else {
        activeFilters.value.push(filterKey)
      }
      
      emit('filter-change', {
        filters: activeFilters.value,
        query: searchQuery.value
      })
    }
    
    const getFilterParams = () => {
      const params = {}
      activeFilters.value.forEach(filter => {
        switch (filter) {
          case 'free':
            params.is_free = 'true'
            break
          case 'new':
            params.sort = 'created_at'
            break
          case 'popular':
            params.sort = 'view_count'
            break
          case 'beginner':
            params.level = 'registered'
            break
          case 'advanced':
            params.level = 'vip'
            break
        }
      })
      return params
    }
    
    // 监听搜索查询变化
    watch(() => props.initialQuery, (newQuery) => {
      searchQuery.value = newQuery
    })
    
    onMounted(() => {
      loadRecentSearches()
    })
    
    return {
      searchInput,
      searchQuery,
      showSuggestions,
      loading,
      suggestions,
      recentSearches,
      activeFilters,
      quickFilters,
      handleInput,
      handleSearch,
      handleBlur,
      selectSuggestion,
      clearSuggestions,
      clearRecentSearches,
      removeRecentSearch,
      toggleFilter
    }
  }
}
</script>

<style scoped>
.course-search {
  position: relative;
}

.search-container {
  position: relative;
}

.search-input-wrapper {
  display: flex;
  align-items: center;
  background: white;
  border: 2px solid #e9ecef;
  border-radius: 12px;
  padding: 0.5rem;
  transition: all 0.3s ease;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.search-input-wrapper:focus-within {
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
  color: #2c3e50;
}

.search-input::placeholder {
  color: #7f8c8d;
}

.search-button {
  background: #667eea;
  border: none;
  border-radius: 8px;
  padding: 0.75rem;
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.3s ease;
  min-width: 44px;
  min-height: 44px;
}

.search-button:hover:not(:disabled) {
  background: #5a6fd8;
  transform: translateY(-1px);
}

.search-button:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.loading-spinner {
  width: 20px;
  height: 20px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top: 2px solid white;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* Suggestions Dropdown */
.suggestions-dropdown {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  background: white;
  border: 1px solid #e9ecef;
  border-radius: 12px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  z-index: 1000;
  margin-top: 0.5rem;
  overflow: hidden;
}

.suggestions-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem 1rem;
  background: #f8f9fa;
  border-bottom: 1px solid #e9ecef;
}

.suggestions-title {
  font-size: 0.8rem;
  font-weight: 600;
  color: #6c757d;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.clear-suggestions {
  background: none;
  border: none;
  color: #667eea;
  font-size: 0.8rem;
  cursor: pointer;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  transition: background-color 0.3s ease;
}

.clear-suggestions:hover {
  background: rgba(102, 126, 234, 0.1);
}

.suggestions-list {
  max-height: 200px;
  overflow-y: auto;
}

.suggestion-item {
  width: 100%;
  display: flex;
  align-items: center;
  padding: 0.75rem 1rem;
  border: none;
  background: none;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.3s ease;
  gap: 0.75rem;
}

.suggestion-item:hover {
  background: #f8f9fa;
}

.suggestion-item.recent-search {
  justify-content: space-between;
}

.suggestion-icon {
  color: #7f8c8d;
  flex-shrink: 0;
}

.suggestion-text {
  flex: 1;
  color: #2c3e50;
  font-size: 0.9rem;
}

.remove-recent {
  background: none;
  border: none;
  color: #7f8c8d;
  cursor: pointer;
  padding: 0.25rem;
  border-radius: 4px;
  transition: all 0.3s ease;
  opacity: 0;
}

.suggestion-item:hover .remove-recent {
  opacity: 1;
}

.remove-recent:hover {
  background: #e74c3c;
  color: white;
}

/* Quick Filters */
.quick-filters {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-top: 1rem;
  flex-wrap: wrap;
}

.filter-label {
  font-size: 0.9rem;
  font-weight: 600;
  color: #2c3e50;
  white-space: nowrap;
}

.filter-buttons {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.filter-btn {
  background: white;
  border: 2px solid #e9ecef;
  border-radius: 20px;
  padding: 0.5rem 1rem;
  font-size: 0.8rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
  color: #2c3e50;
  white-space: nowrap;
}

.filter-btn:hover {
  border-color: #667eea;
  color: #667eea;
}

.filter-btn.active {
  background: #667eea;
  border-color: #667eea;
  color: white;
}

/* Responsive Design */
@media (max-width: 768px) {
  .quick-filters {
    flex-direction: column;
    align-items: stretch;
  }
  
  .filter-buttons {
    justify-content: center;
  }
  
  .suggestions-dropdown {
    margin-top: 0.25rem;
  }
}

@media (max-width: 480px) {
  .search-input-wrapper {
    padding: 0.25rem;
  }
  
  .search-input {
    padding: 0.5rem 0.75rem;
    font-size: 0.9rem;
  }
  
  .search-button {
    padding: 0.5rem;
    min-width: 40px;
    min-height: 40px;
  }
  
  .filter-buttons {
    gap: 0.25rem;
  }
  
  .filter-btn {
    padding: 0.4rem 0.8rem;
    font-size: 0.75rem;
  }
}
</style>