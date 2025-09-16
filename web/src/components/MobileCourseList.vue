<template>
  <div class="mobile-course-list">
    <!-- 筛选栏 -->
    <div class="filter-bar" :class="{ 'filter-sticky': isFilterSticky }">
      <div class="filter-scroll">
        <button 
          v-for="filter in filters" 
          :key="filter.key"
          class="filter-chip"
          :class="{ active: activeFilters.includes(filter.key) }"
          @click="toggleFilter(filter.key)"
        >
          {{ filter.label }}
        </button>
      </div>
      
      <button class="filter-more-btn" @click="showFilterModal = true">
        <i class="icon-filter"></i>
      </button>
    </div>
    
    <!-- 排序栏 -->
    <div class="sort-bar">
      <div class="sort-options">
        <button 
          v-for="sort in sortOptions" 
          :key="sort.key"
          class="sort-btn"
          :class="{ active: currentSort === sort.key }"
          @click="setSort(sort.key)"
        >
          {{ sort.label }}
          <i v-if="currentSort === sort.key" class="icon-check"></i>
        </button>
      </div>
    </div>
    
    <!-- 课程列表 -->
    <div class="course-list-container">
      <div v-if="loading" class="loading-container">
        <div v-for="n in 3" :key="n" class="course-skeleton">
          <div class="skeleton-image"></div>
          <div class="skeleton-content">
            <div class="skeleton-title"></div>
            <div class="skeleton-instructor"></div>
            <div class="skeleton-meta"></div>
          </div>
        </div>
      </div>
      
      <div v-else-if="courses.length === 0" class="empty-state">
        <div class="empty-icon">
          <i class="icon-book-open"></i>
        </div>
        <h3>暂无课程</h3>
        <p>试试调整筛选条件或搜索其他关键词</p>
        <button class="reset-btn" @click="resetFilters">
          重置筛选
        </button>
      </div>
      
      <div v-else class="course-grid">
        <MobileCourseCard
          v-for="course in courses"
          :key="course.id"
          :course="course"
          @click="onCourseClick"
          @continue="onContinueCourse"
          @enroll="onEnrollCourse"
        />
      </div>
      
      <!-- 加载更多 -->
      <div v-if="hasMore && !loading" class="load-more-container">
        <button 
          class="load-more-btn"
          @click="loadMore"
          :disabled="loadingMore"
        >
          <span v-if="loadingMore">加载中...</span>
          <span v-else>加载更多</span>
        </button>
      </div>
    </div>
    
    <!-- 筛选弹窗 -->
    <div v-if="showFilterModal" class="filter-modal-overlay" @click="showFilterModal = false">
      <div class="filter-modal" @click.stop>
        <div class="modal-header">
          <h3>筛选条件</h3>
          <button class="close-btn" @click="showFilterModal = false">
            <i class="icon-close"></i>
          </button>
        </div>
        
        <div class="modal-content">
          <div v-for="category in filterCategories" :key="category.key" class="filter-category">
            <h4>{{ category.label }}</h4>
            <div class="filter-options">
              <label 
                v-for="option in category.options" 
                :key="option.key"
                class="filter-option"
              >
                <input 
                  type="checkbox" 
                  :value="option.key"
                  v-model="selectedFilters[category.key]"
                />
                <span class="checkmark"></span>
                <span class="option-label">{{ option.label }}</span>
                <span v-if="option.count" class="option-count">({{ option.count }})</span>
              </label>
            </div>
          </div>
        </div>
        
        <div class="modal-footer">
          <button class="reset-filters-btn" @click="resetModalFilters">
            重置
          </button>
          <button class="apply-filters-btn" @click="applyFilters">
            应用筛选
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import MobileCourseCard from './MobileCourseCard.vue'

export default {
  name: 'MobileCourseList',
  components: {
    MobileCourseCard
  },
  props: {
    courses: {
      type: Array,
      default: () => []
    },
    loading: {
      type: Boolean,
      default: false
    },
    hasMore: {
      type: Boolean,
      default: false
    },
    loadingMore: {
      type: Boolean,
      default: false
    }
  },
  emits: ['course-click', 'continue-course', 'enroll-course', 'load-more', 'filter-change', 'sort-change'],
  setup(props, { emit }) {
    const showFilterModal = ref(false)
    const isFilterSticky = ref(false)
    const activeFilters = ref([])
    const currentSort = ref('popular')
    const selectedFilters = ref({
      category: [],
      level: [],
      duration: [],
      price: []
    })
    
    // 快速筛选选项
    const filters = ref([
      { key: 'free', label: '免费' },
      { key: 'beginner', label: '入门' },
      { key: 'intermediate', label: '进阶' },
      { key: 'advanced', label: '高级' },
      { key: 'new', label: '最新' },
      { key: 'popular', label: '热门' }
    ])
    
    // 排序选项
    const sortOptions = ref([
      { key: 'popular', label: '最受欢迎' },
      { key: 'newest', label: '最新发布' },
      { key: 'rating', label: '评分最高' },
      { key: 'price_low', label: '价格从低到高' },
      { key: 'price_high', label: '价格从高到低' }
    ])
    
    // 详细筛选分类
    const filterCategories = ref([
      {
        key: 'category',
        label: '课程分类',
        options: [
          { key: 'programming', label: '编程开发', count: 156 },
          { key: 'design', label: '设计创意', count: 89 },
          { key: 'business', label: '商业管理', count: 67 },
          { key: 'marketing', label: '市场营销', count: 45 },
          { key: 'language', label: '语言学习', count: 78 }
        ]
      },
      {
        key: 'level',
        label: '难度等级',
        options: [
          { key: 'beginner', label: '入门级', count: 234 },
          { key: 'intermediate', label: '中级', count: 156 },
          { key: 'advanced', label: '高级', count: 89 }
        ]
      },
      {
        key: 'duration',
        label: '课程时长',
        options: [
          { key: 'short', label: '1-3小时', count: 67 },
          { key: 'medium', label: '3-10小时', count: 123 },
          { key: 'long', label: '10小时以上', count: 89 }
        ]
      },
      {
        key: 'price',
        label: '价格范围',
        options: [
          { key: 'free', label: '免费', count: 45 },
          { key: 'under_100', label: '100元以下', count: 78 },
          { key: 'under_500', label: '500元以下', count: 156 },
          { key: 'over_500', label: '500元以上', count: 67 }
        ]
      }
    ])
    
    // 滚动监听
    const handleScroll = () => {
      const scrollTop = window.pageYOffset || document.documentElement.scrollTop
      isFilterSticky.value = scrollTop > 100
    }
    
    // 切换快速筛选
    const toggleFilter = (filterKey) => {
      const index = activeFilters.value.indexOf(filterKey)
      if (index > -1) {
        activeFilters.value.splice(index, 1)
      } else {
        activeFilters.value.push(filterKey)
      }
      emitFilterChange()
    }
    
    // 设置排序
    const setSort = (sortKey) => {
      currentSort.value = sortKey
      emit('sort-change', sortKey)
    }
    
    // 重置筛选
    const resetFilters = () => {
      activeFilters.value = []
      selectedFilters.value = {
        category: [],
        level: [],
        duration: [],
        price: []
      }
      emitFilterChange()
    }
    
    // 重置弹窗筛选
    const resetModalFilters = () => {
      selectedFilters.value = {
        category: [],
        level: [],
        duration: [],
        price: []
      }
    }
    
    // 应用筛选
    const applyFilters = () => {
      showFilterModal.value = false
      emitFilterChange()
    }
    
    // 发送筛选变化事件
    const emitFilterChange = () => {
      const filters = {
        quick: activeFilters.value,
        detailed: selectedFilters.value
      }
      emit('filter-change', filters)
    }
    
    // 加载更多
    const loadMore = () => {
      emit('load-more')
    }
    
    // 课程点击事件
    const onCourseClick = (course) => {
      emit('course-click', course)
    }
    
    const onContinueCourse = (course) => {
      emit('continue-course', course)
    }
    
    const onEnrollCourse = (course) => {
      emit('enroll-course', course)
    }
    
    onMounted(() => {
      window.addEventListener('scroll', handleScroll)
    })
    
    onUnmounted(() => {
      window.removeEventListener('scroll', handleScroll)
    })
    
    return {
      showFilterModal,
      isFilterSticky,
      activeFilters,
      currentSort,
      selectedFilters,
      filters,
      sortOptions,
      filterCategories,
      toggleFilter,
      setSort,
      resetFilters,
      resetModalFilters,
      applyFilters,
      loadMore,
      onCourseClick,
      onContinueCourse,
      onEnrollCourse
    }
  }
}
</script>

<style scoped>
.mobile-course-list {
  padding-bottom: 80px; /* 为底部导航留空间 */
}

/* 筛选栏 */
.filter-bar {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  background: white;
  border-bottom: 1px solid #e0e0e0;
  transition: all 0.3s ease;
}

.filter-bar.filter-sticky {
  position: fixed;
  top: 56px; /* 导航栏高度 */
  left: 0;
  right: 0;
  z-index: 100;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.filter-scroll {
  flex: 1;
  display: flex;
  gap: 8px;
  overflow-x: auto;
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.filter-scroll::-webkit-scrollbar {
  display: none;
}

.filter-chip {
  flex-shrink: 0;
  padding: 6px 12px;
  background: #f8f9fa;
  border: 1px solid #e0e0e0;
  border-radius: 16px;
  font-size: 14px;
  color: #666;
  cursor: pointer;
  transition: all 0.2s;
}

.filter-chip.active {
  background: #007bff;
  border-color: #007bff;
  color: white;
}

.filter-more-btn {
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  background: #f8f9fa;
  border: 1px solid #e0e0e0;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  margin-left: 8px;
}

/* 排序栏 */
.sort-bar {
  padding: 8px 16px;
  background: #f8f9fa;
  border-bottom: 1px solid #e0e0e0;
}

.sort-options {
  display: flex;
  gap: 16px;
  overflow-x: auto;
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.sort-options::-webkit-scrollbar {
  display: none;
}

.sort-btn {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 4px;
  background: none;
  border: none;
  font-size: 14px;
  color: #666;
  cursor: pointer;
  padding: 4px 0;
}

.sort-btn.active {
  color: #007bff;
  font-weight: 500;
}

/* 课程列表 */
.course-list-container {
  padding: 16px;
}

.course-grid {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* 加载状态 */
.loading-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.course-skeleton {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.skeleton-image {
  width: 100%;
  height: 180px;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: loading 1.5s infinite;
}

.skeleton-content {
  padding: 16px;
}

.skeleton-title,
.skeleton-instructor,
.skeleton-meta {
  height: 16px;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: loading 1.5s infinite;
  border-radius: 4px;
  margin-bottom: 8px;
}

.skeleton-title {
  width: 80%;
  height: 20px;
}

.skeleton-instructor {
  width: 60%;
}

.skeleton-meta {
  width: 40%;
}

@keyframes loading {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}

/* 空状态 */
.empty-state {
  text-align: center;
  padding: 60px 20px;
}

.empty-icon {
  font-size: 48px;
  color: #ccc;
  margin-bottom: 16px;
}

.empty-state h3 {
  font-size: 18px;
  color: #333;
  margin: 0 0 8px 0;
}

.empty-state p {
  font-size: 14px;
  color: #666;
  margin: 0 0 24px 0;
}

.reset-btn {
  padding: 10px 24px;
  background: #007bff;
  color: white;
  border: none;
  border-radius: 20px;
  font-size: 14px;
  cursor: pointer;
}

/* 加载更多 */
.load-more-container {
  text-align: center;
  padding: 24px 0;
}

.load-more-btn {
  padding: 12px 32px;
  background: #f8f9fa;
  border: 1px solid #e0e0e0;
  border-radius: 24px;
  font-size: 14px;
  color: #666;
  cursor: pointer;
  transition: all 0.2s;
}

.load-more-btn:hover {
  background: #e9ecef;
}

.load-more-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* 筛选弹窗 */
.filter-modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1000;
  display: flex;
  align-items: flex-end;
}

.filter-modal {
  width: 100%;
  max-height: 80vh;
  background: white;
  border-radius: 16px 16px 0 0;
  display: flex;
  flex-direction: column;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 16px;
  border-bottom: 1px solid #e0e0e0;
}

.modal-header h3 {
  font-size: 18px;
  font-weight: 600;
  margin: 0;
}

.close-btn {
  width: 32px;
  height: 32px;
  background: none;
  border: none;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.modal-content {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
}

.filter-category {
  margin-bottom: 24px;
}

.filter-category h4 {
  font-size: 16px;
  font-weight: 600;
  margin: 0 0 12px 0;
  color: #333;
}

.filter-options {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.filter-option {
  display: flex;
  align-items: center;
  cursor: pointer;
}

.filter-option input {
  display: none;
}

.checkmark {
  width: 20px;
  height: 20px;
  border: 2px solid #ddd;
  border-radius: 4px;
  margin-right: 12px;
  position: relative;
  transition: all 0.2s;
}

.filter-option input:checked + .checkmark {
  background: #007bff;
  border-color: #007bff;
}

.filter-option input:checked + .checkmark::after {
  content: '';
  position: absolute;
  left: 6px;
  top: 2px;
  width: 6px;
  height: 10px;
  border: solid white;
  border-width: 0 2px 2px 0;
  transform: rotate(45deg);
}

.option-label {
  flex: 1;
  font-size: 14px;
  color: #333;
}

.option-count {
  font-size: 12px;
  color: #666;
}

.modal-footer {
  display: flex;
  gap: 12px;
  padding: 16px;
  border-top: 1px solid #e0e0e0;
}

.reset-filters-btn,
.apply-filters-btn {
  flex: 1;
  padding: 12px;
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
}

.reset-filters-btn {
  background: #f8f9fa;
  color: #666;
}

.apply-filters-btn {
  background: #007bff;
  color: white;
}

/* 响应式调整 */
@media (max-width: 360px) {
  .course-list-container {
    padding: 12px;
  }
  
  .filter-bar {
    padding: 8px 12px;
  }
  
  .sort-bar {
    padding: 6px 12px;
  }
}
</style>