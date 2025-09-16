<template>
  <div class="quick-actions-panel" v-if="visible">
    <div class="panel-header">
      <h4>快捷操作</h4>
      <button class="close-btn" @click="close">
        <i class="fas fa-times"></i>
      </button>
    </div>

    <div class="actions-grid">
      <!-- 课程相关操作 -->
      <div v-if="context.courseId" class="action-category">
        <h5>课程操作</h5>
        <div class="action-buttons">
          <button 
            class="action-btn"
            @click="generateCourseSummary"
            :disabled="loading"
          >
            <i class="fas fa-file-alt"></i>
            <span>生成课程摘要</span>
          </button>
          
          <button 
            class="action-btn"
            @click="analyzeCourse"
            :disabled="loading"
          >
            <i class="fas fa-chart-line"></i>
            <span>课程分析</span>
          </button>
          
          <button 
            class="action-btn"
            @click="recommendRelated"
            :disabled="loading"
          >
            <i class="fas fa-thumbs-up"></i>
            <span>推荐相关课程</span>
          </button>
        </div>
      </div>

      <!-- 课时相关操作 -->
      <div v-if="context.lessonId" class="action-category">
        <h5>课时操作</h5>
        <div class="action-buttons">
          <button 
            class="action-btn"
            @click="generateQuiz"
            :disabled="loading"
          >
            <i class="fas fa-question-circle"></i>
            <span>生成测试题</span>
          </button>
          
          <button 
            class="action-btn"
            @click="explainKey"
            :disabled="loading"
          >
            <i class="fas fa-lightbulb"></i>
            <span>解释重点</span>
          </button>
          
          <button 
            class="action-btn"
            @click="generateNotes"
            :disabled="loading"
          >
            <i class="fas fa-sticky-note"></i>
            <span>生成笔记</span>
          </button>
        </div>
      </div>

      <!-- 学习相关操作 -->
      <div class="action-category">
        <h5>学习助手</h5>
        <div class="action-buttons">
          <button 
            class="action-btn"
            @click="createLearningPlan"
            :disabled="loading"
          >
            <i class="fas fa-calendar-alt"></i>
            <span>制定学习计划</span>
          </button>
          
          <button 
            class="action-btn"
            @click="analyzeProgress"
            :disabled="loading"
          >
            <i class="fas fa-chart-pie"></i>
            <span>分析学习进度</span>
          </button>
          
          <button 
            class="action-btn"
            @click="getRecommendations"
            :disabled="loading"
          >
            <i class="fas fa-star"></i>
            <span>个性化推荐</span>
          </button>
        </div>
      </div>

      <!-- 工具操作 -->
      <div class="action-category">
        <h5>实用工具</h5>
        <div class="action-buttons">
          <button 
            class="action-btn"
            @click="translateContent"
            :disabled="loading"
          >
            <i class="fas fa-language"></i>
            <span>内容翻译</span>
          </button>
          
          <button 
            class="action-btn"
            @click="summarizeText"
            :disabled="loading"
          >
            <i class="fas fa-compress-alt"></i>
            <span>文本摘要</span>
          </button>
          
          <button 
            class="action-btn"
            @click="askQuestion"
            :disabled="loading"
          >
            <i class="fas fa-question"></i>
            <span>提问助手</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 自定义操作 -->
    <div class="custom-actions">
      <h5>自定义操作</h5>
      <div class="custom-input">
        <input 
          v-model="customPrompt"
          type="text"
          placeholder="输入自定义指令..."
          @keyup.enter="executeCustomAction"
          :disabled="loading"
        >
        <button 
          class="execute-btn"
          @click="executeCustomAction"
          :disabled="!customPrompt.trim() || loading"
        >
          <i v-if="loading" class="fas fa-spinner fa-spin"></i>
          <i v-else class="fas fa-play"></i>
        </button>
      </div>
    </div>

    <!-- 最近使用的操作 -->
    <div v-if="recentActions.length > 0" class="recent-actions">
      <h5>最近使用</h5>
      <div class="recent-list">
        <button 
          v-for="action in recentActions" 
          :key="action.id"
          class="recent-action"
          @click="executeRecentAction(action)"
          :disabled="loading"
        >
          <i :class="action.icon"></i>
          <span>{{ action.label }}</span>
          <small>{{ formatTime(action.timestamp) }}</small>
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import aiAssistantService from '@/services/aiAssistant'

export default {
  name: 'AIQuickActions',
  props: {
    visible: {
      type: Boolean,
      default: false
    },
    context: {
      type: Object,
      default: () => ({})
    }
  },
  data() {
    return {
      loading: false,
      customPrompt: '',
      recentActions: []
    }
  },
  mounted() {
    this.loadRecentActions()
  },
  methods: {
    async generateCourseSummary() {
      if (!this.context.courseId) return
      
      this.loading = true
      try {
        const summary = await aiAssistantService.generateCourseSummary(this.context.courseId)
        this.addRecentAction('generateCourseSummary', '生成课程摘要', 'fas fa-file-alt')
        this.$emit('action-result', {
          type: 'course-summary',
          data: summary
        })
        this.close()
      } catch (error) {
        console.error('生成课程摘要失败:', error)
        this.$message.error('生成课程摘要失败')
      } finally {
        this.loading = false
      }
    },

    async generateQuiz() {
      if (!this.context.lessonId) return
      
      this.loading = true
      try {
        const quiz = await aiAssistantService.generateQuizQuestions(this.context.lessonId, 5)
        this.addRecentAction('generateQuiz', '生成测试题', 'fas fa-question-circle')
        this.$emit('action-result', {
          type: 'quiz',
          data: quiz
        })
        this.close()
      } catch (error) {
        console.error('生成测试题失败:', error)
        this.$message.error('生成测试题失败')
      } finally {
        this.loading = false
      }
    },

    async createLearningPlan() {
      this.loading = true
      try {
        const preferences = {
          learning_style: 'visual',
          difficulty_level: 'intermediate',
          topics: ['JavaScript', 'React'],
          time_available: 60,
          goals: ['掌握前端开发', '提升编程能力']
        }
        
        const plan = await aiAssistantService.generateLearningPlan(preferences)
        this.addRecentAction('createLearningPlan', '制定学习计划', 'fas fa-calendar-alt')
        this.$emit('action-result', {
          type: 'learning-plan',
          data: plan
        })
        this.close()
      } catch (error) {
        console.error('制定学习计划失败:', error)
        this.$message.error('制定学习计划失败')
      } finally {
        this.loading = false
      }
    },

    async analyzeProgress() {
      this.loading = true
      try {
        const analysis = await aiAssistantService.analyzeLearningProgress()
        this.addRecentAction('analyzeProgress', '分析学习进度', 'fas fa-chart-pie')
        this.$emit('action-result', {
          type: 'progress-analysis',
          data: analysis
        })
        this.close()
      } catch (error) {
        console.error('分析学习进度失败:', error)
        this.$message.error('分析学习进度失败')
      } finally {
        this.loading = false
      }
    },

    async getRecommendations() {
      this.loading = true
      try {
        const recommendations = await aiAssistantService.getPersonalizedRecommendations()
        this.addRecentAction('getRecommendations', '个性化推荐', 'fas fa-star')
        this.$emit('action-result', {
          type: 'recommendations',
          data: recommendations
        })
        this.close()
      } catch (error) {
        console.error('获取推荐失败:', error)
        this.$message.error('获取推荐失败')
      } finally {
        this.loading = false
      }
    },

    async translateContent() {
      const content = await this.getSelectedText() || '请选择要翻译的文本'
      
      this.loading = true
      try {
        const translation = await aiAssistantService.translateContent(content, 'en-US')
        this.addRecentAction('translateContent', '内容翻译', 'fas fa-language')
        this.$emit('action-result', {
          type: 'translation',
          data: translation
        })
        this.close()
      } catch (error) {
        console.error('翻译内容失败:', error)
        this.$message.error('翻译内容失败')
      } finally {
        this.loading = false
      }
    },

    async analyzeCourse() {
      this.$emit('send-message', '请分析一下这门课程的特点和学习要点')
      this.addRecentAction('analyzeCourse', '课程分析', 'fas fa-chart-line')
      this.close()
    },

    async recommendRelated() {
      this.$emit('send-message', '推荐一些与当前课程相关的学习资源')
      this.addRecentAction('recommendRelated', '推荐相关课程', 'fas fa-thumbs-up')
      this.close()
    },

    async explainKey() {
      this.$emit('send-message', '请解释这节课的重点概念')
      this.addRecentAction('explainKey', '解释重点', 'fas fa-lightbulb')
      this.close()
    },

    async generateNotes() {
      this.$emit('send-message', '帮我生成这节课的学习笔记')
      this.addRecentAction('generateNotes', '生成笔记', 'fas fa-sticky-note')
      this.close()
    },

    async summarizeText() {
      const text = await this.getSelectedText() || '请选择要摘要的文本'
      this.$emit('send-message', `请帮我总结以下内容：${text}`)
      this.addRecentAction('summarizeText', '文本摘要', 'fas fa-compress-alt')
      this.close()
    },

    async askQuestion() {
      this.$emit('send-message', '我有一个问题想请教')
      this.addRecentAction('askQuestion', '提问助手', 'fas fa-question')
      this.close()
    },

    async executeCustomAction() {
      if (!this.customPrompt.trim()) return
      
      this.$emit('send-message', this.customPrompt.trim())
      this.addRecentAction('custom', this.customPrompt.trim(), 'fas fa-play')
      this.customPrompt = ''
      this.close()
    },

    async executeRecentAction(action) {
      if (action.type === 'custom') {
        this.$emit('send-message', action.label)
      } else {
        // 重新执行对应的方法
        if (this[action.id]) {
          await this[action.id]()
        }
      }
    },

    addRecentAction(id, label, icon) {
      const action = {
        id,
        label,
        icon,
        timestamp: new Date(),
        type: id === 'custom' ? 'custom' : 'function'
      }
      
      // 移除重复的操作
      this.recentActions = this.recentActions.filter(a => a.id !== id || a.label !== label)
      
      // 添加到开头
      this.recentActions.unshift(action)
      
      // 只保留最近10个
      this.recentActions = this.recentActions.slice(0, 10)
      
      // 保存到本地存储
      this.saveRecentActions()
    },

    loadRecentActions() {
      try {
        const saved = localStorage.getItem('ai-recent-actions')
        if (saved) {
          this.recentActions = JSON.parse(saved).map(action => ({
            ...action,
            timestamp: new Date(action.timestamp)
          }))
        }
      } catch (error) {
        console.error('加载最近操作失败:', error)
      }
    },

    saveRecentActions() {
      try {
        localStorage.setItem('ai-recent-actions', JSON.stringify(this.recentActions))
      } catch (error) {
        console.error('保存最近操作失败:', error)
      }
    },

    async getSelectedText() {
      try {
        const selection = window.getSelection()
        return selection.toString().trim()
      } catch (error) {
        return ''
      }
    },

    formatTime(timestamp) {
      const date = new Date(timestamp)
      const now = new Date()
      const diff = now - date

      if (diff < 60000) {
        return '刚刚'
      } else if (diff < 3600000) {
        return Math.floor(diff / 60000) + '分钟前'
      } else if (diff < 86400000) {
        return Math.floor(diff / 3600000) + '小时前'
      } else {
        return date.toLocaleDateString()
      }
    },

    close() {
      this.$emit('close')
    }
  }
}
</script>

<style scoped>
.quick-actions-panel {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: white;
  border-radius: 16px;
  display: flex;
  flex-direction: column;
  z-index: 10;
}

.panel-header {
  padding: 16px;
  border-bottom: 1px solid #f0f0f0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 16px 16px 0 0;
}

.panel-header h4 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}

.close-btn {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  color: white;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.2s;
}

.close-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}

.actions-grid {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
}

.action-category {
  margin-bottom: 24px;
}

.action-category h5 {
  margin: 0 0 12px 0;
  font-size: 14px;
  font-weight: 600;
  color: #333;
  border-bottom: 2px solid #f0f0f0;
  padding-bottom: 6px;
}

.action-buttons {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 8px;
}

.action-btn {
  background: #f8f9fa;
  border: 1px solid #e9ecef;
  border-radius: 8px;
  padding: 12px 8px;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  transition: all 0.2s;
  text-align: center;
}

.action-btn:hover:not(:disabled) {
  background: #e9ecef;
  border-color: #667eea;
  transform: translateY(-1px);
}

.action-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  transform: none;
}

.action-btn i {
  font-size: 18px;
  color: #667eea;
}

.action-btn span {
  font-size: 12px;
  color: #333;
  font-weight: 500;
}

.custom-actions {
  padding: 16px;
  border-top: 1px solid #f0f0f0;
  background: #f8f9fa;
}

.custom-actions h5 {
  margin: 0 0 12px 0;
  font-size: 14px;
  font-weight: 600;
  color: #333;
}

.custom-input {
  display: flex;
  gap: 8px;
}

.custom-input input {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
}

.custom-input input:focus {
  outline: none;
  border-color: #667eea;
}

.execute-btn {
  width: 36px;
  height: 36px;
  background: #667eea;
  border: none;
  color: white;
  border-radius: 6px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.2s;
}

.execute-btn:hover:not(:disabled) {
  background: #5a67d8;
}

.execute-btn:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.recent-actions {
  padding: 16px;
  border-top: 1px solid #f0f0f0;
  background: #f8f9fa;
  border-radius: 0 0 16px 16px;
}

.recent-actions h5 {
  margin: 0 0 12px 0;
  font-size: 14px;
  font-weight: 600;
  color: #333;
}

.recent-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.recent-action {
  background: white;
  border: 1px solid #e9ecef;
  border-radius: 6px;
  padding: 8px 12px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  transition: all 0.2s;
  text-align: left;
}

.recent-action:hover:not(:disabled) {
  background: #f5f5f5;
  border-color: #667eea;
}

.recent-action:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.recent-action i {
  font-size: 14px;
  color: #667eea;
  width: 16px;
}

.recent-action span {
  flex: 1;
  font-size: 13px;
  color: #333;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.recent-action small {
  font-size: 11px;
  color: #888;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .action-buttons {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .action-btn {
    padding: 10px 6px;
  }
  
  .action-btn i {
    font-size: 16px;
  }
  
  .action-btn span {
    font-size: 11px;
  }
}
</style>