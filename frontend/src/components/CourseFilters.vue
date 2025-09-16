<template>
  <div class="course-filters">
    <div class="filters-header">
      <h3 class="filters-title">筛选条件</h3>
      <button v-if="hasActiveFilters" @click="clearAllFilters" class="clear-all">
        清除全部
      </button>
    </div>
    
    <div class="filters-content">
      <!-- 分类筛选 -->
      <div class="filter-section">
        <h4 class="filter-title">课程分类</h4>
        <div class="filter-options">
          <label class="filter-option">
            <input 
              type="radio" 
              name="category" 
              value="" 
              v-model="localFilters.category"
              @change="emitChange"
            />
            <span class="option-text">全部分类</span>
          </label>
          <label 
            v-for="category in categories" 
            :key="category.id" 
            class="filter-option"
          >
            <input 
              type="radio" 
              name="category" 
              :value="category.id" 
              v-model="localFilters.category"
              @change="emitChange"
            />
            <span class="option-text">{{ category.name }}</span>
            <span class="option-count">({{ category.courseCount || 0 }})</span>
          </label>
        </div>
      </div>
      
      <!-- 难度等级 -->
      <div class="filter-section">
        <h4 class="filter-title">难度等级</h4>
        <div class="filter-options">
          <label class="filter-option">
            <input 
              type="radio" 
              name="level" 
              value="" 
              v-model="localFilters.level"
              @change="emitChange"
            />
            <span class="option-text">全部难度</span>
          </label>
          <label 
            v-for="level in levels" 
            :key="level.value" 
            class="filter-option"
          >
            <input 
              type="radio" 
              name="level" 
              :value="level.value" 
              v-model="localFilters.level"
              @change="emitChange"
            />
            <span class="option-text">{{ level.label }}</span>
          </label>
        </div>
      </div>
      
      <!-- 价格类型 -->
      <div class="filter-section">
        <h4 class="filter-title">价格类型</h4>
        <div class="filter-options">
          <label class="filter-option">
            <input 
              type="radio" 
              name="price" 
              value="" 
              v-model="localFilters.price"
              @change="emitChange"
            />
            <span class="option-text">全部价格</span>
          </label>
          <label class="filter-option">
            <input 
              type="radio" 
              name="price" 
              value="free" 
              v-model="localFilters.price"
              @change="emitChange"
            />
            <span class="option-text">免费课程</span>
          </label>
          <label class="filter-option">
            <input 
              type="radio" 
              name="price" 
              value="paid" 
              v-model="localFilters.price"
              @change="emitChange"
            />
            <span class="option-text">付费课程</span>
          </label>
        </div>
      </div>
      
      <!-- 课程时长 -->
      <div class="filter-section">
        <h4 class="filter-title">课程时长</h4>
        <div class="filter-options">
          <label class="filter-option">
            <input 
              type="checkbox" 
              value="short" 
              v-model="localFilters.duration"
              @change="emitChange"
            />
            <span class="option-text">短课程 (< 2小时)</span>
          </label>
          <label class="filter-option">
            <input 
              type="checkbox" 
              value="medium" 
              v-model="localFilters.duration"
              @change="emitChange"
            />
            <span class="option-text">中等课程 (2-10小时)</span>
          </label>
          <label class="filter-option">
            <input 
              type="checkbox" 
              value="long" 
              v-model="localFilters.duration"
              @change="emitChange"
            />
            <span class="option-text">长课程 (> 10小时)</span>
          </label>
        </div>
      </div>
      
      <!-- 讲师筛选 */
      <div class="filter-section">
        <h4 class="filter-title">热门讲师</h4>
        <div class="filter-options">
          <label 
            v-for="instructor in popularInstructors" 
            :key="instructor.name" 
            class="filter-option"
          >
            <input 
              type="checkbox" 
              :value="instructor.name" 
              v-model="localFilters.instructors"
              @change="emitChange"
            />
            <span class="option-text">{{ instructor.name }}</span>
            <span class="option-count">({{ instructor.courseCount }})</span>
          </label>
        </div>
      </div>
      
      <!-- 标签筛选 -->
      <div class="filter-section">
        <h4 class="filter-title">热门标签</h4>
        <div class="tag-filters">
          <button
            v-for="tag in popularTags"
            :key="tag.name"
            :class="['tag-filter', { active: localFilters.tags.includes(tag.name) }]"
            @click="toggleTag(tag.name)"
          >
            {{ tag.name }}
            <span class="tag-count">{{ tag.count }}</span>
          </button>
        </div>
      </div>
      
      <!-- 评分筛选 -->
      <div class="filter-section">
        <h4 class="filter-title">用户评分</h4>
        <div class="filter-options">
          <label 
            v-for="rating in ratings" 
            :key="rating.value" 
            class="filter-option rating-option"
          >
            <input 
              type="radio" 
              name="rating" 
              :value="rating.value" 
              v-model="localFilters.rating"
              @change="emitChange"
            />
            <div class="rating-display">
              <div class="stars">
                <span v-for="i in 5" :key="i" :class="['star', { filled: i <= rating.value }]">★</span>
              </div>
              <span class="rating-text">{{ rating.label }}</span>
            </div>
          </label>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, watch, onMounted } from 'vue'

export default {
  name: 'CourseFilters',
  props: {
    filters: {
      type: Object,
      default: () => ({})
    },
    categories: {
      type: Array,
      default: () => []
    }
  },
  emits: ['filter-change'],
  setup(props, { emit }) {
    const localFilters = ref({
      category: '',
      level: '',
      price: '',
      duration: [],
      instructors: [],
      tags: [],
      rating: ''
    })
    
    const levels = [
      { value: 'guest', label: '入门级' },
      { value: 'registered', label: '基础级' },
      { value: 'vip', label: '进阶级' },
      { value: 'private_tutor', label: '高级' }
    ]
    
    const ratings = [
      { value: 5, label: '5星' },
      { value: 4, label: '4星及以上' },
      { value: 3, label: '3星及以上' },
      { value: 2, label: '2星及以上' }
    ]
    
    const popularInstructors = ref([
      { name: '张老师', courseCount: 12 },
      { name: '李老师', courseCount: 8 },
      { name: '王老师', courseCount: 15 },
      { name: '刘老师', courseCount: 6 }
    ])
    
    const popularTags = ref([
      { name: 'JavaScript', count: 25 },
      { name: 'Vue.js', count: 18 },
      { name: 'React', count: 22 },
      { name: 'Node.js', count: 15 },
      { name: 'Python', count: 30 },
      { name: 'Java', count: 28 },
      { name: '前端开发', count: 35 },
      { name: '后端开发', count: 20 }
    ])
    
    const hasActiveFilters = computed(() => {
      return localFilters.value.category ||
             localFilters.value.level ||
             localFilters.value.price ||
             localFilters.value.duration.length > 0 ||
             localFilters.value.instructors.length > 0 ||
             localFilters.value.tags.length > 0 ||
             localFilters.value.rating
    })
    
    const emitChange = () => {
      emit('filter-change', { ...localFilters.value })
    }
    
    const toggleTag = (tagName) => {
      const index = localFilters.value.tags.indexOf(tagName)
      if (index > -1) {
        localFilters.value.tags.splice(index, 1)
      } else {
        localFilters.value.tags.push(tagName)
      }
      emitChange()
    }
    
    const clearAllFilters = () => {
      localFilters.value = {
        category: '',
        level: '',
        price: '',
        duration: [],
        instructors: [],
        tags: [],
        rating: ''
      }
      emitChange()
    }
    
    // 监听外部筛选器变化
    watch(() => props.filters, (newFilters) => {
      Object.assign(localFilters.value, newFilters)
    }, { immediate: true, deep: true })
    
    return {
      localFilters,
      levels,
      ratings,
      popularInstructors,
      popularTags,
      hasActiveFilters,
      emitChange,
      toggleTag,
      clearAllFilters
    }
  }
}
</script>

<style scoped>
.course-filters {
  background: white;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  height: fit-content;
  position: sticky;
  top: 2rem;
}

.filters-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #e9ecef;
}

.filters-title {
  font-size: 1.2rem;
  font-weight: 600;
  color: #2c3e50;
  margin: 0;
}

.clear-all {
  background: none;
  border: none;
  color: #e74c3c;
  font-size: 0.9rem;
  cursor: pointer;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  transition: background-color 0.3s ease;
}

.clear-all:hover {
  background: rgba(231, 76, 60, 0.1);
}

.filters-content {
  max-height: 70vh;
  overflow-y: auto;
}

.filter-section {
  margin-bottom: 2rem;
}

.filter-section:last-child {
  margin-bottom: 0;
}

.filter-title {
  font-size: 1rem;
  font-weight: 600;
  color: #2c3e50;
  margin: 0 0 1rem 0;
}

.filter-options {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.filter-option {
  display: flex;
  align-items: center;
  cursor: pointer;
  padding: 0.5rem;
  border-radius: 6px;
  transition: background-color 0.3s ease;
}

.filter-option:hover {
  background: #f8f9fa;
}

.filter-option input[type="radio"],
.filter-option input[type="checkbox"] {
  margin-right: 0.75rem;
  cursor: pointer;
}

.option-text {
  flex: 1;
  color: #2c3e50;
  font-size: 0.9rem;
}

.option-count {
  color: #7f8c8d;
  font-size: 0.8rem;
  margin-left: 0.5rem;
}

/* 标签筛选 */
.tag-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.tag-filter {
  background: #f8f9fa;
  border: 1px solid #e9ecef;
  border-radius: 20px;
  padding: 0.5rem 1rem;
  font-size: 0.8rem;
  cursor: pointer;
  transition: all 0.3s ease;
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

.tag-filter:hover {
  border-color: #667eea;
  color: #667eea;
}

.tag-filter.active {
  background: #667eea;
  border-color: #667eea;
  color: white;
}

.tag-count {
  background: rgba(0, 0, 0, 0.1);
  border-radius: 10px;
  padding: 0.1rem 0.4rem;
  font-size: 0.7rem;
}

.tag-filter.active .tag-count {
  background: rgba(255, 255, 255, 0.2);
}

/* 评分筛选 */
.rating-option {
  align-items: flex-start;
}

.rating-display {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.stars {
  display: flex;
  gap: 0.1rem;
}

.star {
  color: #ddd;
  font-size: 1rem;
  transition: color 0.3s ease;
}

.star.filled {
  color: #ffc107;
}

.rating-text {
  font-size: 0.8rem;
  color: #7f8c8d;
}

/* 滚动条样式 */
.filters-content::-webkit-scrollbar {
  width: 6px;
}

.filters-content::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.filters-content::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.filters-content::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .course-filters {
    position: static;
    margin-bottom: 2rem;
  }
  
  .filters-content {
    max-height: none;
  }
  
  .tag-filters {
    gap: 0.25rem;
  }
  
  .tag-filter {
    padding: 0.4rem 0.8rem;
    font-size: 0.75rem;
  }
}
</style>