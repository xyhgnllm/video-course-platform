<template>
  <div class="course-detail">
    <div class="container">
      <div v-if="loading" class="loading">
        加载中...
      </div>
      
      <div v-else-if="course" class="course-content">
        <div class="course-header">
          <h1>{{ course.title }}</h1>
          <p class="course-description">{{ course.description }}</p>
          <div class="course-info">
            <span class="instructor">讲师：{{ course.instructor }}</span>
            <span class="duration">时长：{{ formatDuration(course.total_duration) }}</span>
            <span class="lessons">课时：{{ course.lesson_count }}</span>
          </div>
        </div>
        
        <div class="course-body">
          <div class="course-video">
            <VideoPlayer
              v-if="currentLesson"
              :lesson-id="currentLesson.id"
              :course-id="course.id"
              :src="currentLesson.video_url"
              :poster="course.cover_url"
              :type="getVideoType(currentLesson.video_url)"
              :user-role="userRole"
              :min-role="course.min_role"
              :preview-duration="currentLesson.preview_duration || 180"
              :is-free="course.is_free"
              :show-player-info="true"
              @ready="onPlayerReady"
              @progress-update="onProgressUpdate"
              @permission-blocked="onPermissionBlocked"
              @upgrade-required="onUpgradeRequired"
            />
            <div v-else class="no-video">
              <div class="no-video-icon">📹</div>
              <h3>选择课时开始学习</h3>
              <p>请从右侧课程目录中选择要观看的课时</p>
            </div>
          </div>
          
          <div class="course-sidebar">
            <!-- 课程操作 -->
            <div class="card course-actions-card">
              <div class="card-body">
                <div class="course-price">
                  <span v-if="course.is_free" class="price free">免费课程</span>
                  <span v-else class="price paid">
                    {{ hasFullAccess ? '已购买' : '需要权限' }}
                  </span>
                </div>
                <div class="action-buttons">
                  <button 
                    v-if="!hasFullAccess && !course.is_free"
                    class="btn btn-upgrade"
                    @click="handleUpgrade"
                  >
                    升级解锁
                  </button>
                  <button 
                    class="btn btn-secondary"
                    @click="toggleFavorite"
                    :disabled="!isAuthenticated"
                  >
                    {{ isFavorited ? '取消收藏' : '收藏课程' }}
                  </button>
                  <button 
                    class="btn btn-secondary"
                    @click="addToStudyPlan"
                    :disabled="!isAuthenticated"
                  >
                    加入学习计划
                  </button>
                </div>
              </div>
            </div>
            
            <!-- 学习进度 -->
            <div v-if="isAuthenticated" class="card progress-card">
              <div class="card-header">
                <h3>学习进度</h3>
              </div>
              <div class="card-body">
                <div class="overall-progress">
                  <div class="progress-info">
                    <span class="progress-label">总进度</span>
                    <span class="progress-percentage">{{ Math.round(overallProgress) }}%</span>
                  </div>
                  <div class="progress-bar large">
                    <div 
                      class="progress-fill" 
                      :style="{ width: `${overallProgress}%` }"
                    ></div>
                  </div>
                  <div class="progress-stats">
                    <span>已完成 {{ completedLessons }} / {{ totalLessons }} 课时</span>
                  </div>
                </div>
              </div>
            </div>
            
            <div class="card">
              <div class="card-header">
                <h3>课程目录</h3>
                <span class="lesson-count">共 {{ course.lessons?.length || 0 }} 课时</span>
              </div>
              <div class="card-body">
                <div v-if="course.lessons && course.lessons.length" class="lesson-list">
                  <div 
                    v-for="(lesson, index) in course.lessons" 
                    :key="lesson.id" 
                    :class="['lesson-item', { 
                      'active': currentLesson?.id === lesson.id,
                      'completed': isLessonCompleted(lesson.id),
                      'locked': !canAccessLesson(lesson)
                    }]"
                    @click="selectLesson(lesson)"
                  >
                    <div class="lesson-status">
                      <span v-if="isLessonCompleted(lesson.id)" class="status-icon completed">✓</span>
                      <span v-else-if="!canAccessLesson(lesson)" class="status-icon locked">🔒</span>
                      <span v-else class="lesson-number">{{ index + 1 }}</span>
                    </div>
                    <div class="lesson-content">
                      <span class="lesson-title">{{ lesson.title }}</span>
                      <div class="lesson-meta">
                        <span class="lesson-duration">{{ formatDuration(lesson.duration) }}</span>
                        <span v-if="!canAccessLesson(lesson)" class="lesson-lock-info">
                          需要{{ getRoleLabel(course.min_role) }}权限
                        </span>
                        <span v-else-if="lesson.preview_duration > 0 && !hasFullAccess" class="lesson-preview">
                          可试看{{ formatDuration(lesson.preview_duration) }}
                        </span>
                      </div>
                    </div>
                    <div v-if="getLessonProgress(lesson.id)" class="lesson-progress">
                      <div class="progress-bar">
                        <div 
                          class="progress-fill" 
                          :style="{ width: `${getLessonProgress(lesson.id)}%` }"
                        ></div>
                      </div>
                      <span class="progress-text">{{ Math.round(getLessonProgress(lesson.id)) }}%</span>
                    </div>
                  </div>
                </div>
                <div v-else class="no-lessons">
                  暂无课时内容
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <div v-else class="error">
        课程未找到
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import VideoPlayer from '../components/VideoPlayer.vue'
import api from '../api/client'

export default {
  name: 'CourseDetail',
  components: {
    VideoPlayer
  },
  setup() {
    const route = useRoute()
    const router = useRouter()
    const authStore = useAuthStore()
    
    const course = ref(null)
    const loading = ref(true)
    const currentLesson = ref(null)
    const lessonProgress = ref({})
    const isFavorited = ref(false)
    
    // 权限相关
    const roleHierarchy = {
      'guest': 0,
      'registered': 1,
      'vip': 2,
      'private_tutor': 3
    }
    
    const isAuthenticated = computed(() => authStore.isAuthenticated)
    const userRole = computed(() => authStore.user?.role || 'guest')
    
    const hasFullAccess = computed(() => {
      if (!course.value) return false
      if (course.value.is_free) return true
      
      const userLevel = roleHierarchy[userRole.value] || 0
      const requiredLevel = roleHierarchy[course.value.min_role] || 0
      
      return userLevel >= requiredLevel
    })
    
    // 学习进度计算
    const completedLessons = computed(() => {
      if (!course.value?.lessons) return 0
      return course.value.lessons.filter(lesson => 
        isLessonCompleted(lesson.id)
      ).length
    })
    
    const totalLessons = computed(() => course.value?.lessons?.length || 0)
    
    const overallProgress = computed(() => {
      if (totalLessons.value === 0) return 0
      return (completedLessons.value / totalLessons.value) * 100
    })
    
    const fetchCourse = async () => {
      try {
        const response = await api.get(`/courses/${route.params.id}/lessons`)
        course.value = response.data
        
        // 如果有课时，默认选择第一个
        if (course.value.lessons && course.value.lessons.length > 0) {
          currentLesson.value = course.value.lessons[0]
        }
        
        // 获取学习进度
        if (isAuthenticated.value) {
          await fetchLearningProgress()
          await fetchFavoriteStatus()
        }
      } catch (error) {
        console.error('Failed to fetch course:', error)
      } finally {
        loading.value = false
      }
    }
    
    const fetchLearningProgress = async () => {
      try {
        const response = await api.get(`/courses/${route.params.id}/progress`)
        lessonProgress.value = response.data.progress || {}
      } catch (error) {
        console.error('Failed to fetch learning progress:', error)
      }
    }
    
    const fetchFavoriteStatus = async () => {
      try {
        const response = await api.get(`/courses/${route.params.id}/favorite`)
        isFavorited.value = response.data.is_favorited || false
      } catch (error) {
        console.error('Failed to fetch favorite status:', error)
      }
    }
    
    const selectLesson = (lesson) => {
      if (!canAccessLesson(lesson)) {
        // 显示权限提示
        return
      }
      currentLesson.value = lesson
    }
    
    const canAccessLesson = (lesson) => {
      return hasFullAccess.value || course.value.is_free || lesson.preview_duration > 0
    }
    
    const isLessonCompleted = (lessonId) => {
      return lessonProgress.value[lessonId]?.is_completed || false
    }
    
    const getLessonProgress = (lessonId) => {
      return lessonProgress.value[lessonId]?.progress || 0
    }
    
    const getRoleLabel = (role) => {
      const labels = {
        'guest': '游客',
        'registered': '注册用户',
        'vip': 'VIP会员',
        'private_tutor': '私教会员'
      }
      return labels[role] || '未知'
    }
    
    const getVideoType = (url) => {
      if (!url) return 'mp4'
      
      if (url.includes('.m3u8')) {
        return 'hls'
      } else if (url.includes('.mpd')) {
        return 'dash'
      }
      return 'mp4'
    }
    
    const formatDuration = (seconds) => {
      if (!seconds) return '0分钟'
      const hours = Math.floor(seconds / 3600)
      const minutes = Math.floor((seconds % 3600) / 60)
      
      if (hours > 0) {
        return `${hours}小时${minutes}分钟`
      }
      return `${minutes}分钟`
    }
    
    // 播放器事件处理
    const onPlayerReady = (player) => {
      console.log('Player ready:', player)
    }
    
    const onProgressUpdate = async (data) => {
      if (!currentLesson.value || !isAuthenticated.value) return
      
      try {
        await api.post(`/lessons/${currentLesson.value.id}/progress`, {
          current_time: data.currentTime,
          duration: data.duration,
          progress: data.progress
        })
        
        // 更新本地进度
        if (!lessonProgress.value[currentLesson.value.id]) {
          lessonProgress.value[currentLesson.value.id] = {}
        }
        lessonProgress.value[currentLesson.value.id].progress = data.progress
        
        // 如果观看超过90%，标记为完成
        if (data.progress >= 90) {
          lessonProgress.value[currentLesson.value.id].is_completed = true
        }
      } catch (error) {
        console.error('Failed to update progress:', error)
      }
    }
    
    const onPermissionBlocked = (data) => {
      console.log('Permission blocked:', data)
      // 可以显示升级提示
    }
    
    const onUpgradeRequired = (data) => {
      console.log('Upgrade required:', data)
      handleUpgrade()
    }
    
    // 用户操作
    const handleUpgrade = () => {
      router.push('/upgrade')
    }
    
    const toggleFavorite = async () => {
      if (!isAuthenticated.value) {
        router.push('/login')
        return
      }
      
      try {
        if (isFavorited.value) {
          await api.delete(`/courses/${route.params.id}/favorite`)
        } else {
          await api.post(`/courses/${route.params.id}/favorite`)
        }
        isFavorited.value = !isFavorited.value
      } catch (error) {
        console.error('Failed to toggle favorite:', error)
      }
    }
    
    const addToStudyPlan = async () => {
      if (!isAuthenticated.value) {
        router.push('/login')
        return
      }
      
      try {
        await api.post(`/courses/${route.params.id}/study-plan`)
        // 显示成功提示
      } catch (error) {
        console.error('Failed to add to study plan:', error)
      }
    }
    
    // 监听用户登录状态变化
    watch(() => authStore.isAuthenticated, (newValue) => {
      if (newValue && course.value) {
        fetchLearningProgress()
        fetchFavoriteStatus()
      }
    })
    
    onMounted(() => {
      fetchCourse()
    })
    
    return {
      course,
      loading,
      currentLesson,
      lessonProgress,
      isFavorited,
      isAuthenticated,
      userRole,
      hasFullAccess,
      completedLessons,
      totalLessons,
      overallProgress,
      selectLesson,
      canAccessLesson,
      isLessonCompleted,
      getLessonProgress,
      getRoleLabel,
      getVideoType,
      formatDuration,
      onPlayerReady,
      onProgressUpdate,
      onPermissionBlocked,
      onUpgradeRequired,
      handleUpgrade,
      toggleFavorite,
      addToStudyPlan
    }
  }
}
</script>

<style scoped>
.course-detail {
  padding: 2rem 0;
}

.loading, .error {
  text-align: center;
  padding: 2rem;
}

.course-header {
  margin-bottom: 2rem;
}

.course-header h1 {
  font-size: 2.5rem;
  margin-bottom: 1rem;
}

.course-description {
  font-size: 1.1rem;
  color: #666;
  margin-bottom: 1rem;
}

.course-info {
  display: flex;
  gap: 2rem;
  color: #666;
}

.course-body {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 2rem;
}

.no-video {
  background-color: #f8f9fa;
  border: 2px dashed #dee2e6;
  border-radius: 12px;
  padding: 4rem 2rem;
  text-align: center;
  color: #666;
}

.no-video-icon {
  font-size: 4rem;
  margin-bottom: 1rem;
}

.no-video h3 {
  color: #2c3e50;
  margin-bottom: 0.5rem;
}

/* 课程操作卡片 */
.course-actions-card {
  margin-bottom: 1.5rem;
}

.course-price {
  text-align: center;
  margin-bottom: 1.5rem;
}

.price {
  display: inline-block;
  padding: 0.75rem 1.5rem;
  border-radius: 8px;
  font-weight: 600;
  font-size: 1.1rem;
}

.price.free {
  background: #d4edda;
  color: #155724;
}

.price.paid {
  background: #f8d7da;
  color: #721c24;
}

.action-buttons {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

/* 进度卡片 */
.progress-card {
  margin-bottom: 1.5rem;
}

.overall-progress {
  text-align: center;
}

.progress-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.75rem;
}

.progress-label {
  font-weight: 600;
  color: #2c3e50;
}

.progress-percentage {
  font-weight: 600;
  color: #667eea;
  font-size: 1.1rem;
}

.progress-bar {
  width: 100%;
  height: 6px;
  background-color: #e9ecef;
  border-radius: 3px;
  overflow: hidden;
  margin-bottom: 0.5rem;
}

.progress-bar.large {
  height: 8px;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  transition: width 0.3s ease;
}

.progress-stats {
  font-size: 0.9rem;
  color: #6c757d;
}

/* 课程目录 */
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem 1.5rem;
  border-bottom: 1px solid #e9ecef;
  background: #f8f9fa;
}

.card-header h3 {
  margin: 0;
  font-size: 1.1rem;
  font-weight: 600;
  color: #2c3e50;
}

.lesson-count {
  font-size: 0.9rem;
  color: #6c757d;
}

.card-body {
  padding: 0;
}

.lesson-list {
  max-height: 400px;
  overflow-y: auto;
}

.lesson-item {
  display: flex;
  align-items: center;
  padding: 1rem 1.5rem;
  border-bottom: 1px solid #e9ecef;
  cursor: pointer;
  transition: all 0.3s ease;
  position: relative;
}

.lesson-item:hover {
  background-color: #f8f9fa;
}

.lesson-item.active {
  background-color: #667eea;
  color: white;
}

.lesson-item.completed {
  background-color: #d4edda;
}

.lesson-item.locked {
  opacity: 0.6;
  cursor: not-allowed;
}

.lesson-item.locked:hover {
  background-color: transparent;
}

.lesson-status {
  margin-right: 1rem;
  flex-shrink: 0;
}

.lesson-number {
  background-color: #667eea;
  color: white;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.9rem;
  font-weight: 600;
}

.lesson-item.active .lesson-number {
  background-color: white;
  color: #667eea;
}

.status-icon {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1rem;
  font-weight: 600;
}

.status-icon.completed {
  background-color: #28a745;
  color: white;
}

.status-icon.locked {
  background-color: #6c757d;
  color: white;
  font-size: 0.8rem;
}

.lesson-content {
  flex: 1;
  min-width: 0;
}

.lesson-title {
  font-weight: 500;
  margin-bottom: 0.25rem;
  word-wrap: break-word;
}

.lesson-item.active .lesson-title {
  font-weight: 600;
}

.lesson-meta {
  display: flex;
  gap: 1rem;
  font-size: 0.8rem;
  opacity: 0.8;
}

.lesson-duration {
  color: inherit;
}

.lesson-lock-info {
  color: #dc3545;
  font-weight: 500;
}

.lesson-item.active .lesson-lock-info {
  color: #ffcccb;
}

.lesson-preview {
  color: #f39c12;
  font-weight: 500;
}

.lesson-item.active .lesson-preview {
  color: #ffd700;
}

.lesson-progress {
  margin-left: 1rem;
  min-width: 60px;
  text-align: right;
}

.lesson-progress .progress-bar {
  width: 60px;
  height: 4px;
  margin-bottom: 0.25rem;
}

.progress-text {
  font-size: 0.7rem;
  opacity: 0.8;
}

.no-lessons {
  text-align: center;
  color: #666;
  padding: 2rem;
}

/* 按钮样式 */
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
  width: 100%;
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

/* 卡片样式 */
.card {
  background: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  overflow: hidden;
  margin-bottom: 1.5rem;
}

@media (max-width: 768px) {
  .course-body {
    grid-template-columns: 1fr;
  }
  
  .course-info {
    flex-direction: column;
    gap: 0.5rem;
  }
  
  .lesson-item {
    padding: 0.75rem 1rem;
  }
  
  .lesson-meta {
    flex-direction: column;
    gap: 0.25rem;
  }
  
  .lesson-progress {
    margin-left: 0.5rem;
  }
  
  .action-buttons {
    gap: 0.5rem;
  }
  
  .btn {
    padding: 0.6rem 1.2rem;
    font-size: 0.8rem;
  }
}
</style>