<template>
  <div class="course-card" :class="{ 'course-card-horizontal': horizontal }">
    <div class="course-image">
      <img 
        :src="course.cover_image_url || course.cover_url || '/placeholder-course.jpg'" 
        :alt="course.title"
        @error="handleImageError"
      />
      <div class="course-overlay">
        <button 
          class="favorite-btn" 
          :class="{ 'favorite-active': isFavorite }"
          @click="toggleFavorite"
          :disabled="!isAuthenticated"
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"></path>
          </svg>
        </button>
        <div class="course-duration">
          {{ formatDuration(course.total_duration) }}
        </div>
      </div>
    </div>
    
    <div class="course-content">
      <div class="course-header">
        <h3 class="course-title">
          <router-link :to="`/courses/${course.id}`">
            {{ course.title }}
          </router-link>
        </h3>
        <div class="course-price" v-if="showPrice">
          <span v-if="course.is_free" class="price-free">免费</span>
          <span v-else class="price-paid">¥{{ course.price || '待定' }}</span>
        </div>
      </div>
      
      <p class="course-description">{{ truncateText(course.description, 100) }}</p>
      
      <div class="course-meta">
        <div class="course-instructor">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
            <circle cx="12" cy="7" r="4"></circle>
          </svg>
          {{ course.instructor }}
        </div>
        <div class="course-stats">
          <span class="stat-item">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path>
              <circle cx="12" cy="12" r="3"></circle>
            </svg>
            {{ course.view_count || 0 }}
          </span>
          <span class="stat-item">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"></path>
            </svg>
            {{ course.favorite_count || 0 }}
          </span>
        </div>
      </div>
      
      <div class="course-tags" v-if="course.tags && course.tags.length">
        <span v-for="tag in course.tags.slice(0, 3)" :key="tag" class="tag">
          {{ tag }}
        </span>
        <span v-if="course.tags.length > 3" class="tag-more">
          +{{ course.tags.length - 3 }}
        </span>
      </div>
      
      <div class="course-progress" v-if="showProgress && progress">
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: `${progress.percentage}%` }"></div>
        </div>
        <span class="progress-text">{{ Math.round(progress.percentage) }}% 完成</span>
      </div>
      
      <div class="course-actions">
        <router-link 
          :to="`/courses/${course.id}`" 
          :class="['btn', actionText === '升级解锁' ? 'btn-upgrade' : 'btn-primary']"
        >
          {{ actionText }}
        </router-link>
        <button 
          v-if="showQuickActions && isAuthenticated" 
          class="btn btn-secondary"
          @click="addToPlaylist"
          :disabled="!canAddToPlaylist"
        >
          {{ course.isInPlaylist ? '已添加' : '加入学习计划' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed } from 'vue'
import { useAuthStore } from '../stores/auth'

export default {
  name: 'CourseCard',
  props: {
    course: {
      type: Object,
      required: true
    },
    horizontal: {
      type: Boolean,
      default: false
    },
    showPrice: {
      type: Boolean,
      default: true
    },
    showProgress: {
      type: Boolean,
      default: false
    },
    showQuickActions: {
      type: Boolean,
      default: false
    },
    progress: {
      type: Object,
      default: null
    }
  },
  emits: ['favorite-toggle', 'add-to-playlist'],
  setup(props, { emit }) {
    const authStore = useAuthStore()
    const isFavorite = ref(false)
    
    const isAuthenticated = computed(() => authStore.isAuthenticated)
    
    const canAddToPlaylist = computed(() => {
      return isAuthenticated.value && !props.course.isInPlaylist
    })
    
    const actionText = computed(() => {
      if (props.showProgress && props.progress) {
        return props.progress.percentage > 0 ? '继续学习' : '开始学习'
      }
      
      // 根据用户权限和课程要求显示不同的按钮文本
      const userRole = authStore.user?.role || 'guest'
      const courseMinRole = props.course.min_role || 'guest'
      
      if (props.course.is_free) {
        return '免费学习'
      }
      
      // 权限检查
      const roleHierarchy = {
        'guest': 0,
        'registered': 1,
        'vip': 2,
        'private_tutor': 3
      }
      
      const userLevel = roleHierarchy[userRole] || 0
      const requiredLevel = roleHierarchy[courseMinRole] || 0
      
      if (userLevel >= requiredLevel) {
        return '立即学习'
      } else {
        return '升级解锁'
      }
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
    
    const truncateText = (text, maxLength) => {
      if (!text) return ''
      if (text.length <= maxLength) return text
      return text.substring(0, maxLength) + '...'
    }
    
    const handleImageError = (event) => {
      event.target.src = '/placeholder-course.jpg'
    }
    
    const toggleFavorite = () => {
      if (!isAuthenticated.value) return
      
      isFavorite.value = !isFavorite.value
      emit('favorite-toggle', {
        courseId: props.course.id,
        isFavorite: isFavorite.value
      })
    }
    
    const addToPlaylist = () => {
      emit('add-to-playlist', props.course.id)
    }
    
    return {
      isAuthenticated,
      isFavorite,
      actionText,
      canAddToPlaylist,
      formatDuration,
      truncateText,
      handleImageError,
      toggleFavorite,
      addToPlaylist
    }
  }
}
</script>

<style scoped>
.course-card {
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  overflow: hidden;
  transition: all 0.3s ease;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.course-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.15);
}

.course-card-horizontal {
  flex-direction: row;
  height: auto;
}

.course-image {
  position: relative;
  height: 200px;
  overflow: hidden;
}

.course-card-horizontal .course-image {
  width: 300px;
  height: 180px;
  flex-shrink: 0;
}

.course-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.course-card:hover .course-image img {
  transform: scale(1.05);
}

.course-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(to bottom, rgba(0,0,0,0.1), transparent, rgba(0,0,0,0.3));
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 1rem;
  opacity: 0;
  transition: opacity 0.3s ease;
}

.course-card:hover .course-overlay {
  opacity: 1;
}

.favorite-btn {
  background: rgba(255, 255, 255, 0.9);
  border: none;
  border-radius: 50%;
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s ease;
  color: #666;
}

.favorite-btn:hover {
  background: white;
  transform: scale(1.1);
}

.favorite-active {
  color: #e74c3c;
  background: white;
}

.course-duration {
  background: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.8rem;
  align-self: flex-end;
}

.course-content {
  padding: 1.5rem;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.course-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 0.5rem;
}

.course-title {
  margin: 0;
  font-size: 1.1rem;
  font-weight: 600;
  line-height: 1.4;
}

.course-title a {
  color: #333;
  text-decoration: none;
  transition: color 0.3s ease;
}

.course-title a:hover {
  color: #3498db;
}

.course-price {
  font-weight: 600;
  white-space: nowrap;
  margin-left: 1rem;
}

.price-free {
  color: #27ae60;
}

.price-paid {
  color: #e74c3c;
}

.course-description {
  color: #666;
  font-size: 0.9rem;
  line-height: 1.5;
  margin-bottom: 1rem;
  flex: 1;
}

.course-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
  font-size: 0.85rem;
  color: #666;
}

.course-instructor {
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

.course-stats {
  display: flex;
  gap: 1rem;
}

.stat-item {
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

.course-tags {
  margin-bottom: 1rem;
}

.tag {
  display: inline-block;
  background-color: #f1f3f4;
  color: #5f6368;
  padding: 0.25rem 0.5rem;
  border-radius: 12px;
  font-size: 0.75rem;
  margin-right: 0.5rem;
  margin-bottom: 0.25rem;
}

.tag-more {
  display: inline-block;
  color: #666;
  font-size: 0.75rem;
  margin-left: 0.25rem;
}

.course-progress {
  margin-bottom: 1rem;
}

.progress-bar {
  width: 100%;
  height: 4px;
  background-color: #e9ecef;
  border-radius: 2px;
  overflow: hidden;
  margin-bottom: 0.5rem;
}

.progress-fill {
  height: 100%;
  background-color: #3498db;
  transition: width 0.3s ease;
}

.progress-text {
  font-size: 0.8rem;
  color: #666;
}

.course-actions {
  display: flex;
  gap: 0.5rem;
  margin-top: auto;
}

.course-actions .btn {
  flex: 1;
  text-align: center;
  padding: 0.75rem 1rem;
  font-size: 0.9rem;
  border: none;
  border-radius: 8px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: all 0.3s ease;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.btn-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(102, 126, 234, 0.3);
}

.btn-upgrade {
  background: linear-gradient(135deg, #f39c12 0%, #e67e22 100%);
  color: white;
}

.btn-upgrade:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(243, 156, 18, 0.3);
}

.btn-secondary {
  background: white;
  border: 2px solid #e9ecef;
  color: #2c3e50;
}

.btn-secondary:hover:not(:disabled) {
  border-color: #667eea;
  color: #667eea;
}

.btn-secondary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  background: #f8f9fa;
  color: #6c757d;
}

@media (max-width: 768px) {
  .course-card-horizontal {
    flex-direction: column;
  }
  
  .course-card-horizontal .course-image {
    width: 100%;
    height: 200px;
  }
  
  .course-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.5rem;
  }
  
  .course-price {
    margin-left: 0;
  }
  
  .course-meta {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.5rem;
  }
  
  .course-actions {
    flex-direction: column;
  }
}
</style>