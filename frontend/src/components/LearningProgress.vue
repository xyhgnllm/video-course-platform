<template>
  <div class="learning-progress">
    <div class="progress-header">
      <h3 class="progress-title">学习进度</h3>
      <div class="progress-actions">
        <button @click="refreshProgress" class="refresh-btn" :disabled="loading">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="23 4 23 10 17 10"></polyline>
            <polyline points="1 20 1 14 7 14"></polyline>
            <path d="m3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
          </svg>
        </button>
      </div>
    </div>

    <div v-if="loading" class="loading-state">
      <div class="loading-spinner"></div>
      <p>加载学习进度...</p>
    </div>

    <div v-else-if="error" class="error-state">
      <div class="error-icon">⚠️</div>
      <p>{{ error }}</p>
      <button @click="refreshProgress" class="retry-btn">重试</button>
    </div>

    <div v-else class="progress-content">
      <!-- 总体进度 -->
      <div class="overall-progress">
        <div class="progress-circle">
          <svg class="progress-ring" width="120" height="120">
            <circle
              class="progress-ring-circle-bg"
              stroke="#e9ecef"
              stroke-width="8"
              fill="transparent"
              r="52"
              cx="60"
              cy="60"
            />
            <circle
              class="progress-ring-circle"
              stroke="#667eea"
              stroke-width="8"
              fill="transparent"
              r="52"
              cx="60"
              cy="60"
              :stroke-dasharray="circumference"
              :stroke-dashoffset="progressOffset"
            />
          </svg>
          <div class="progress-text">
            <span class="progress-percentage">{{ Math.round(overallProgress) }}%</span>
            <span class="progress-label">总进度</span>
          </div>
        </div>
        
        <div class="progress-stats">
          <div class="stat-item">
            <span class="stat-value">{{ stats?.completed_lessons || 0 }}</span>
            <span class="stat-label">已完成课时</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ formatTime(stats?.total_watch_time || 0) }}</span>
            <span class="stat-label">总学习时间</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ stats?.current_streak || 0 }}</span>
            <span class="stat-label">连续学习天数</span>
          </div>
        </div>
      </div>

      <!-- 最近学习 -->
      <div class="recent-progress">
        <h4 class="section-title">最近学习</h4>
        <div v-if="recentProgress.length > 0" class="recent-list">
          <div 
            v-for="progress in recentProgress" 
            :key="progress.id"
            class="recent-item"
          >
            <div class="lesson-info">
              <h5 class="lesson-title">{{ progress.lesson?.title || '未知课时' }}</h5>
              <p class="course-title">{{ progress.course?.title || '未知课程' }}</p>
            </div>
            <div class="progress-info">
              <div class="progress-bar">
                <div 
                  class="progress-fill" 
                  :style="{ width: `${progress.progress_percent}%` }"
                ></div>
              </div>
              <span class="progress-time">{{ formatTime(progress.progress_seconds) }}</span>
            </div>
            <div class="lesson-status">
              <span v-if="progress.is_completed" class="status-completed">✓</span>
              <span v-else class="status-progress">{{ Math.round(progress.progress_percent) }}%</span>
            </div>
          </div>
        </div>
        <div v-else class="empty-recent">
          <p>暂无学习记录</p>
        </div>
      </div>

      <!-- 学习目标 -->
      <div class="learning-goals">
        <h4 class="section-title">学习目标</h4>
        <div v-if="goals.length > 0" class="goals-list">
          <div 
            v-for="goal in goals" 
            :key="goal.id"
            class="goal-item"
          >
            <div class="goal-info">
              <h5 class="goal-title">{{ getGoalTitle(goal) }}</h5>
              <p class="goal-period">{{ formatGoalPeriod(goal) }}</p>
            </div>
            <div class="goal-progress">
              <div class="goal-progress-bar">
                <div 
                  class="goal-progress-fill" 
                  :style="{ width: `${getGoalProgress(goal)}%` }"
                ></div>
              </div>
              <span class="goal-progress-text">
                {{ goal.current_value }} / {{ goal.target_value }} 分钟
              </span>
            </div>
            <div class="goal-status">
              <span v-if="goal.is_achieved" class="status-achieved">🎉</span>
              <span v-else class="status-pending">{{ Math.round(getGoalProgress(goal)) }}%</span>
            </div>
          </div>
        </div>
        <div v-else class="empty-goals">
          <p>暂无学习目标</p>
          <button @click="showCreateGoalDialog" class="create-goal-btn">
            设置目标
          </button>
        </div>
      </div>

      <!-- 学习统计 -->
      <div class="learning-stats">
        <h4 class="section-title">学习统计</h4>
        <div class="stats-grid">
          <div class="stat-card">
            <div class="stat-icon">📚</div>
            <div class="stat-content">
              <span class="stat-number">{{ stats?.total_courses || 0 }}</span>
              <span class="stat-description">学习课程</span>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">⏱️</div>
            <div class="stat-content">
              <span class="stat-number">{{ formatTime(stats?.weekly_watch_time || 0) }}</span>
              <span class="stat-description">本周学习</span>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">🔥</div>
            <div class="stat-content">
              <span class="stat-number">{{ stats?.longest_streak || 0 }}</span>
              <span class="stat-description">最长连续</span>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">📈</div>
            <div class="stat-content">
              <span class="stat-number">{{ Math.round(stats?.completion_rate || 0) }}%</span>
              <span class="stat-description">完成率</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 创建目标对话框 -->
    <div v-if="showGoalDialog" class="goal-dialog-overlay" @click="closeGoalDialog">
      <div class="goal-dialog" @click.stop>
        <div class="dialog-header">
          <h3>设置学习目标</h3>
          <button @click="closeGoalDialog" class="close-btn">×</button>
        </div>
        <div class="dialog-content">
          <form @submit.prevent="createGoal">
            <div class="form-group">
              <label>目标类型</label>
              <select v-model="newGoal.type" required>
                <option value="daily">每日目标</option>
                <option value="weekly">每周目标</option>
                <option value="monthly">每月目标</option>
              </select>
            </div>
            <div class="form-group">
              <label>目标时长（分钟）</label>
              <input 
                type="number" 
                v-model="newGoal.target" 
                min="1" 
                max="1440" 
                required 
              />
            </div>
            <div class="form-actions">
              <button type="button" @click="closeGoalDialog" class="cancel-btn">
                取消
              </button>
              <button type="submit" class="create-btn" :disabled="creatingGoal">
                {{ creatingGoal ? '创建中...' : '创建目标' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import learningProgressService from '../services/learningProgress'

export default {
  name: 'LearningProgress',
  props: {
    userId: {
      type: Number,
      default: null
    },
    autoRefresh: {
      type: Boolean,
      default: true
    },
    refreshInterval: {
      type: Number,
      default: 5 * 60 * 1000 // 5分钟
    }
  },
  emits: ['progress-updated'],
  setup(props, { emit }) {
    const loading = ref(true)
    const error = ref(null)
    const stats = ref(null)
    const recentProgress = ref([])
    const goals = ref([])
    const showGoalDialog = ref(false)
    const creatingGoal = ref(false)
    const refreshTimer = ref(null)
    
    const newGoal = ref({
      type: 'daily',
      target: 30
    })

    // 计算属性
    const overallProgress = computed(() => {
      return stats.value?.completion_rate || 0
    })

    const circumference = computed(() => {
      return 2 * Math.PI * 52 // 半径52
    })

    const progressOffset = computed(() => {
      const progress = overallProgress.value / 100
      return circumference.value * (1 - progress)
    })

    // 方法
    const loadProgressData = async () => {
      try {
        loading.value = true
        error.value = null

        // 并行加载数据
        const [statsData, progressData, goalsData] = await Promise.all([
          learningProgressService.getLearningStats(),
          learningProgressService.getUserAllProgress({ pageSize: 5 }),
          learningProgressService.getUserGoals()
        ])

        stats.value = statsData
        recentProgress.value = progressData.progresses || []
        goals.value = goalsData || []

        emit('progress-updated', {
          stats: statsData,
          recentProgress: progressData.progresses,
          goals: goalsData
        })
      } catch (err) {
        console.error('加载学习进度失败:', err)
        error.value = '加载学习进度失败，请稍后重试'
      } finally {
        loading.value = false
      }
    }

    const refreshProgress = () => {
      loadProgressData()
    }

    const formatTime = (seconds) => {
      if (!seconds || isNaN(seconds)) return '0分钟'
      
      const minutes = Math.floor(seconds / 60)
      const hours = Math.floor(minutes / 60)
      
      if (hours > 0) {
        return `${hours}小时${minutes % 60}分钟`
      }
      return `${minutes}分钟`
    }

    const getGoalTitle = (goal) => {
      const typeLabels = {
        daily: '每日学习目标',
        weekly: '每周学习目标',
        monthly: '每月学习目标'
      }
      return typeLabels[goal.goal_type] || '学习目标'
    }

    const formatGoalPeriod = (goal) => {
      const startDate = new Date(goal.start_date).toLocaleDateString()
      const endDate = new Date(goal.end_date).toLocaleDateString()
      return `${startDate} - ${endDate}`
    }

    const getGoalProgress = (goal) => {
      if (goal.target_value === 0) return 0
      return Math.min(100, (goal.current_value / goal.target_value) * 100)
    }

    const showCreateGoalDialog = () => {
      showGoalDialog.value = true
    }

    const closeGoalDialog = () => {
      showGoalDialog.value = false
      newGoal.value = {
        type: 'daily',
        target: 30
      }
    }

    const createGoal = async () => {
      try {
        creatingGoal.value = true

        const now = new Date()
        let startDate = new Date(now)
        let endDate = new Date(now)

        switch (newGoal.value.type) {
          case 'daily':
            startDate.setHours(0, 0, 0, 0)
            endDate.setHours(23, 59, 59, 999)
            break
          case 'weekly':
            const dayOfWeek = now.getDay()
            startDate.setDate(now.getDate() - dayOfWeek + 1) // 周一
            startDate.setHours(0, 0, 0, 0)
            endDate.setDate(startDate.getDate() + 6) // 周日
            endDate.setHours(23, 59, 59, 999)
            break
          case 'monthly':
            startDate = new Date(now.getFullYear(), now.getMonth(), 1)
            endDate = new Date(now.getFullYear(), now.getMonth() + 1, 0, 23, 59, 59, 999)
            break
        }

        const goalData = {
          goal_type: newGoal.value.type,
          target_value: newGoal.value.target,
          start_date: startDate.toISOString(),
          end_date: endDate.toISOString()
        }

        await learningProgressService.createLearningGoal(goalData)
        
        // 重新加载目标列表
        const updatedGoals = await learningProgressService.getUserGoals()
        goals.value = updatedGoals || []

        closeGoalDialog()
      } catch (err) {
        console.error('创建学习目标失败:', err)
        alert('创建学习目标失败，请稍后重试')
      } finally {
        creatingGoal.value = false
      }
    }

    const startAutoRefresh = () => {
      if (props.autoRefresh && props.refreshInterval > 0) {
        refreshTimer.value = setInterval(() => {
          loadProgressData()
        }, props.refreshInterval)
      }
    }

    const stopAutoRefresh = () => {
      if (refreshTimer.value) {
        clearInterval(refreshTimer.value)
        refreshTimer.value = null
      }
    }

    onMounted(() => {
      loadProgressData()
      startAutoRefresh()
    })

    onBeforeUnmount(() => {
      stopAutoRefresh()
    })

    return {
      loading,
      error,
      stats,
      recentProgress,
      goals,
      showGoalDialog,
      creatingGoal,
      newGoal,
      overallProgress,
      circumference,
      progressOffset,
      refreshProgress,
      formatTime,
      getGoalTitle,
      formatGoalPeriod,
      getGoalProgress,
      showCreateGoalDialog,
      closeGoalDialog,
      createGoal
    }
  }
}
</script>

<style scoped>
.learning-progress {
  background: white;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.progress-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.progress-title {
  font-size: 1.2rem;
  font-weight: 600;
  color: #2c3e50;
  margin: 0;
}

.progress-actions {
  display: flex;
  gap: 0.5rem;
}

.refresh-btn {
  background: none;
  border: 1px solid #e9ecef;
  border-radius: 6px;
  padding: 0.5rem;
  cursor: pointer;
  color: #6c757d;
  transition: all 0.3s ease;
}

.refresh-btn:hover:not(:disabled) {
  border-color: #667eea;
  color: #667eea;
}

.refresh-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 加载和错误状态 */
.loading-state,
.error-state {
  text-align: center;
  padding: 3rem 1rem;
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

.error-icon {
  font-size: 3rem;
  margin-bottom: 1rem;
}

.retry-btn {
  background: #667eea;
  color: white;
  border: none;
  border-radius: 6px;
  padding: 0.5rem 1rem;
  cursor: pointer;
  margin-top: 1rem;
}

/* 总体进度 */
.overall-progress {
  display: flex;
  align-items: center;
  gap: 2rem;
  margin-bottom: 2rem;
  padding: 1.5rem;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 12px;
  color: white;
}

.progress-circle {
  position: relative;
  flex-shrink: 0;
}

.progress-ring {
  transform: rotate(-90deg);
}

.progress-ring-circle {
  transition: stroke-dashoffset 0.5s ease;
}

.progress-text {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
}

.progress-percentage {
  display: block;
  font-size: 1.5rem;
  font-weight: 700;
}

.progress-label {
  font-size: 0.8rem;
  opacity: 0.9;
}

.progress-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 1.5rem;
  flex: 1;
}

.stat-item {
  text-align: center;
}

.stat-value {
  display: block;
  font-size: 1.5rem;
  font-weight: 700;
  margin-bottom: 0.25rem;
}

.stat-label {
  font-size: 0.9rem;
  opacity: 0.9;
}

/* 最近学习 */
.recent-progress,
.learning-goals,
.learning-stats {
  margin-bottom: 2rem;
}

.section-title {
  font-size: 1rem;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 1rem;
}

.recent-list,
.goals-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.recent-item,
.goal-item {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1rem;
  background: #f8f9fa;
  border-radius: 8px;
  transition: background-color 0.3s ease;
}

.recent-item:hover,
.goal-item:hover {
  background: #e9ecef;
}

.lesson-info,
.goal-info {
  flex: 1;
  min-width: 0;
}

.lesson-title,
.goal-title {
  font-size: 0.9rem;
  font-weight: 600;
  color: #2c3e50;
  margin: 0 0 0.25rem 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.course-title,
.goal-period {
  font-size: 0.8rem;
  color: #6c757d;
  margin: 0;
}

.progress-info,
.goal-progress {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.25rem;
  min-width: 80px;
}

.progress-bar,
.goal-progress-bar {
  width: 80px;
  height: 4px;
  background: #e9ecef;
  border-radius: 2px;
  overflow: hidden;
}

.progress-fill,
.goal-progress-fill {
  height: 100%;
  background: #667eea;
  transition: width 0.3s ease;
}

.progress-time,
.goal-progress-text {
  font-size: 0.8rem;
  color: #6c757d;
}

.lesson-status,
.goal-status {
  flex-shrink: 0;
  width: 40px;
  text-align: center;
}

.status-completed,
.status-achieved {
  color: #28a745;
  font-size: 1.2rem;
}

.status-progress,
.status-pending {
  font-size: 0.8rem;
  font-weight: 600;
  color: #667eea;
}

/* 空状态 */
.empty-recent,
.empty-goals {
  text-align: center;
  padding: 2rem;
  color: #6c757d;
}

.create-goal-btn {
  background: #667eea;
  color: white;
  border: none;
  border-radius: 6px;
  padding: 0.5rem 1rem;
  cursor: pointer;
  margin-top: 1rem;
  transition: background-color 0.3s ease;
}

.create-goal-btn:hover {
  background: #5a6fd8;
}

/* 学习统计 */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 1rem;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1rem;
  background: #f8f9fa;
  border-radius: 8px;
}

.stat-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.stat-content {
  flex: 1;
}

.stat-number {
  display: block;
  font-size: 1.2rem;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 0.25rem;
}

.stat-description {
  font-size: 0.8rem;
  color: #6c757d;
}

/* 目标对话框 */
.goal-dialog-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.goal-dialog {
  background: white;
  border-radius: 12px;
  width: 90%;
  max-width: 400px;
  max-height: 90vh;
  overflow: hidden;
}

.dialog-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #e9ecef;
}

.dialog-header h3 {
  margin: 0;
  font-size: 1.1rem;
  font-weight: 600;
  color: #2c3e50;
}

.close-btn {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #6c757d;
  padding: 0;
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.dialog-content {
  padding: 1.5rem;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 0.5rem;
  font-size: 0.9rem;
}

.form-group select,
.form-group input {
  width: 100%;
  padding: 0.75rem;
  border: 2px solid #e9ecef;
  border-radius: 6px;
  font-size: 0.9rem;
  transition: border-color 0.3s ease;
}

.form-group select:focus,
.form-group input:focus {
  outline: none;
  border-color: #667eea;
}

.form-actions {
  display: flex;
  gap: 1rem;
  margin-top: 1.5rem;
}

.cancel-btn,
.create-btn {
  flex: 1;
  padding: 0.75rem;
  border: none;
  border-radius: 6px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
}

.cancel-btn {
  background: #f8f9fa;
  color: #6c757d;
  border: 1px solid #e9ecef;
}

.cancel-btn:hover {
  background: #e9ecef;
}

.create-btn {
  background: #667eea;
  color: white;
}

.create-btn:hover:not(:disabled) {
  background: #5a6fd8;
}

.create-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .learning-progress {
    padding: 1rem;
  }

  .overall-progress {
    flex-direction: column;
    text-align: center;
    gap: 1rem;
  }

  .progress-stats {
    grid-template-columns: repeat(3, 1fr);
    gap: 1rem;
  }

  .recent-item,
  .goal-item {
    flex-direction: column;
    align-items: stretch;
    gap: 0.5rem;
  }

  .progress-info,
  .goal-progress {
    align-items: stretch;
  }

  .progress-bar,
  .goal-progress-bar {
    width: 100%;
  }

  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .stat-card {
    flex-direction: column;
    text-align: center;
  }
}

@media (max-width: 480px) {
  .progress-stats {
    grid-template-columns: 1fr;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }
}
</style>