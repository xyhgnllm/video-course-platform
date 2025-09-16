<template>
  <div class="categories-page">
    <div class="container">
      <!-- Page Header -->
      <div class="page-header">
        <h1 class="page-title">课程分类</h1>
        <p class="page-subtitle">探索不同领域的精品课程，找到最适合您的学习内容</p>
      </div>

      <!-- Search and Filter -->
      <div class="search-section">
        <div class="search-bar">
          <input 
            type="text" 
            v-model="searchQuery" 
            placeholder="搜索分类..." 
            class="search-input"
            @input="handleSearch"
          />
          <button class="search-btn">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <path d="m21 21-4.35-4.35"></path>
            </svg>
          </button>
        </div>
        <div class="filter-options">
          <button 
            :class="['filter-btn', { active: sortBy === 'name' }]"
            @click="setSortBy('name')"
          >
            按名称排序
          </button>
          <button 
            :class="['filter-btn', { active: sortBy === 'courses' }]"
            @click="setSortBy('courses')"
          >
            按课程数量排序
          </button>
        </div>
      </div>
      
      <!-- Loading State -->
      <div v-if="loading" class="loading-state">
        <div class="loading-spinner"></div>
        <p>正在加载分类...</p>
      </div>
      
      <!-- Categories Grid -->
      <div v-else-if="filteredCategories.length > 0" class="categories-grid">
        <router-link 
          v-for="category in filteredCategories" 
          :key="category.id"
          :to="`/categories/${category.id}`"
          class="category-card"
        >
          <div class="category-header">
            <div class="category-icon">{{ getCategoryIcon(category.name) }}</div>
            <div class="category-badge">{{ category.courseCount }} 门课程</div>
          </div>
          <div class="category-content">
            <h3 class="category-name">{{ category.name }}</h3>
            <p class="category-description">{{ category.description || '暂无描述' }}</p>
          </div>
          <div class="category-footer">
            <div class="subcategories" v-if="category.course_categories && category.course_categories.length > 0">
              <span class="subcategory-label">子分类：</span>
              <div class="subcategory-tags">
                <span 
                  v-for="subcat in category.course_categories.slice(0, 3)" 
                  :key="subcat.id"
                  class="subcategory-tag"
                >
                  {{ subcat.name }}
                </span>
                <span v-if="category.course_categories.length > 3" class="more-tag">
                  +{{ category.course_categories.length - 3 }}
                </span>
              </div>
            </div>
            <div class="category-stats">
              <div class="stat-item">
                <span class="stat-icon">📚</span>
                <span>{{ category.courseCount }} 课程</span>
              </div>
              <div class="stat-item">
                <span class="stat-icon">🏷️</span>
                <span>{{ category.course_categories?.length || 0 }} 子分类</span>
              </div>
            </div>
          </div>
        </router-link>
      </div>

      <!-- Empty State -->
      <div v-else class="empty-state">
        <div class="empty-icon">🔍</div>
        <h3 class="empty-title">未找到相关分类</h3>
        <p class="empty-description">
          {{ searchQuery ? '尝试使用其他关键词搜索' : '暂时没有可用的分类' }}
        </p>
        <button v-if="searchQuery" @click="clearSearch" class="btn btn-primary">
          清除搜索
        </button>
      </div>

      <!-- Popular Categories Section -->
      <div v-if="!searchQuery && popularCategories.length > 0" class="popular-section">
        <h2 class="section-title">热门分类</h2>
        <div class="popular-grid">
          <router-link 
            v-for="category in popularCategories" 
            :key="category.id"
            :to="`/categories/${category.id}`"
            class="popular-card"
          >
            <div class="popular-icon">{{ getCategoryIcon(category.name) }}</div>
            <div class="popular-info">
              <h4 class="popular-name">{{ category.name }}</h4>
              <span class="popular-count">{{ category.courseCount }} 门课程</span>
            </div>
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import api from '../api/client'

export default {
  name: 'Categories',
  setup() {
    const categories = ref([])
    const loading = ref(true)
    const searchQuery = ref('')
    const sortBy = ref('name')
    
    const fetchCategories = async () => {
      try {
        const response = await api.get('/categories')
        const categoriesData = response.data.data || response.data.categories || []
        
        // 为每个分类添加模拟的课程数量
        categories.value = categoriesData.map(category => ({
          ...category,
          courseCount: Math.floor(Math.random() * 50) + 5
        }))
      } catch (error) {
        console.error('Failed to fetch categories:', error)
        categories.value = []
      } finally {
        loading.value = false
      }
    }
    
    const filteredCategories = computed(() => {
      let filtered = categories.value
      
      // 搜索过滤
      if (searchQuery.value) {
        const query = searchQuery.value.toLowerCase()
        filtered = filtered.filter(category => 
          category.name.toLowerCase().includes(query) ||
          (category.description && category.description.toLowerCase().includes(query))
        )
      }
      
      // 排序
      filtered = [...filtered].sort((a, b) => {
        if (sortBy.value === 'name') {
          return a.name.localeCompare(b.name)
        } else if (sortBy.value === 'courses') {
          return b.courseCount - a.courseCount
        }
        return 0
      })
      
      return filtered
    })
    
    const popularCategories = computed(() => {
      return categories.value
        .filter(cat => cat.courseCount > 20)
        .sort((a, b) => b.courseCount - a.courseCount)
        .slice(0, 6)
    })
    
    const getCategoryIcon = (categoryName) => {
      const iconMap = {
        '编程': '💻',
        '设计': '🎨',
        '商业': '📊',
        '语言': '🌐',
        '技术': '🔧',
        '艺术': '🎭',
        '音乐': '🎵',
        '体育': '⚽',
        '健康': '🏥',
        '科学': '🔬',
        '数学': '📐',
        '文学': '📚'
      }
      
      // 尝试匹配关键词
      for (const [key, icon] of Object.entries(iconMap)) {
        if (categoryName.includes(key)) {
          return icon
        }
      }
      
      return '📚' // 默认图标
    }
    
    const handleSearch = () => {
      // 搜索逻辑已在 computed 中处理
    }
    
    const setSortBy = (sort) => {
      sortBy.value = sort
    }
    
    const clearSearch = () => {
      searchQuery.value = ''
    }
    
    onMounted(() => {
      fetchCategories()
    })
    
    return {
      categories,
      loading,
      searchQuery,
      sortBy,
      filteredCategories,
      popularCategories,
      getCategoryIcon,
      handleSearch,
      setSortBy,
      clearSearch
    }
  }
}
</script>

<style scoped>
.categories-page {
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

/* Search Section */
.search-section {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 3rem;
  gap: 2rem;
}

.search-bar {
  display: flex;
  align-items: center;
  background: white;
  border: 2px solid #e9ecef;
  border-radius: 12px;
  padding: 0.5rem;
  flex: 1;
  max-width: 400px;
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

.filter-options {
  display: flex;
  gap: 0.5rem;
}

.filter-btn {
  padding: 0.75rem 1.5rem;
  border: 2px solid #e9ecef;
  background: white;
  border-radius: 8px;
  cursor: pointer;
  font-weight: 500;
  transition: all 0.3s ease;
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

/* Categories Grid */
.categories-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
  gap: 2rem;
  margin-bottom: 4rem;
}

.category-card {
  background: white;
  border-radius: 16px;
  padding: 2rem;
  text-decoration: none;
  color: inherit;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  border: 2px solid transparent;
  position: relative;
  overflow: hidden;
}

.category-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  transform: scaleX(0);
  transition: transform 0.3s ease;
}

.category-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
  border-color: #667eea;
}

.category-card:hover::before {
  transform: scaleX(1);
}

.category-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1.5rem;
}

.category-icon {
  font-size: 3rem;
  line-height: 1;
}

.category-badge {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 0.5rem 1rem;
  border-radius: 20px;
  font-size: 0.8rem;
  font-weight: 600;
}

.category-content {
  margin-bottom: 1.5rem;
}

.category-name {
  font-size: 1.5rem;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 0.75rem;
}

.category-description {
  color: #7f8c8d;
  line-height: 1.6;
}

.category-footer {
  border-top: 1px solid #ecf0f1;
  padding-top: 1.5rem;
}

.subcategories {
  margin-bottom: 1rem;
}

.subcategory-label {
  font-size: 0.9rem;
  color: #7f8c8d;
  font-weight: 500;
  display: block;
  margin-bottom: 0.5rem;
}

.subcategory-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.subcategory-tag {
  background: #f8f9fa;
  color: #495057;
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.8rem;
  font-weight: 500;
}

.more-tag {
  background: #e9ecef;
  color: #6c757d;
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.8rem;
  font-weight: 500;
}

.category-stats {
  display: flex;
  justify-content: space-between;
}

.stat-item {
  display: flex;
  align-items: center;
  font-size: 0.9rem;
  color: #7f8c8d;
}

.stat-icon {
  margin-right: 0.5rem;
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

/* Popular Section */
.popular-section {
  margin-top: 4rem;
  padding-top: 3rem;
  border-top: 1px solid #ecf0f1;
}

.section-title {
  font-size: 2rem;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 2rem;
  text-align: center;
}

.popular-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.popular-card {
  background: white;
  border: 2px solid #f8f9fa;
  border-radius: 12px;
  padding: 1.5rem;
  text-decoration: none;
  color: inherit;
  transition: all 0.3s ease;
  display: flex;
  align-items: center;
  gap: 1rem;
}

.popular-card:hover {
  border-color: #667eea;
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.1);
}

.popular-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.popular-info {
  flex: 1;
}

.popular-name {
  font-size: 1rem;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 0.25rem;
}

.popular-count {
  font-size: 0.8rem;
  color: #7f8c8d;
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
@media (max-width: 768px) {
  .search-section {
    flex-direction: column;
    align-items: stretch;
  }
  
  .search-bar {
    max-width: none;
  }
  
  .filter-options {
    justify-content: center;
  }
  
  .categories-grid {
    grid-template-columns: 1fr;
  }
  
  .category-stats {
    flex-direction: column;
    gap: 0.5rem;
  }
  
  .popular-grid {
    grid-template-columns: 1fr;
  }
  
  .page-title {
    font-size: 2rem;
  }
}

@media (max-width: 480px) {
  .categories-page {
    padding: 1rem 0;
  }
  
  .category-card {
    padding: 1.5rem;
  }
  
  .filter-options {
    flex-direction: column;
  }
  
  .filter-btn {
    text-align: center;
  }
}
</style>