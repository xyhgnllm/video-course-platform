<template>
  <div class="ai-assistant" :class="{ 'expanded': isExpanded, 'minimized': isMinimized }">
    <!-- AI助手触发按钮 -->
    <div 
      v-if="isMinimized" 
      class="ai-trigger-btn"
      @click="toggleAssistant"
      :title="'AI助手'"
    >
      <i class="fas fa-robot"></i>
      <span v-if="hasUnreadMessages" class="unread-indicator"></span>
    </div>

    <!-- AI助手主界面 -->
    <div v-else class="ai-container">
      <!-- 头部 -->
      <div class="ai-header">
        <div class="ai-title">
          <i class="fas fa-robot"></i>
          <span>AI学习助手</span>
          <span v-if="connectionStatus" class="status-indicator online" title="已连接"></span>
          <span v-else class="status-indicator offline" title="连接中..."></span>
        </div>
        <div class="ai-controls">
          <button 
            class="control-btn" 
            @click="showQuickActionsPanel"
            title="快捷操作"
          >
            <i class="fas fa-bolt"></i>
          </button>
          <button 
            class="control-btn" 
            @click="showSessionManager"
            title="会话管理"
          >
            <i class="fas fa-history"></i>
          </button>
          <button 
            class="control-btn" 
            @click="showSettings"
            title="设置"
          >
            <i class="fas fa-cog"></i>
          </button>
          <button 
            class="control-btn" 
            @click="toggleExpanded"
            :title="isExpanded ? '收起' : '展开'"
          >
            <i :class="isExpanded ? 'fas fa-compress' : 'fas fa-expand'"></i>
          </button>
          <button 
            class="control-btn" 
            @click="toggleAssistant"
            title="最小化"
          >
            <i class="fas fa-minus"></i>
          </button>
        </div>
      </div>

      <!-- 快捷功能按钮 -->
      <div v-if="showQuickActions" class="quick-actions">
        <button 
          v-for="action in quickActions" 
          :key="action.key"
          class="quick-action-btn"
          @click="handleQuickAction(action)"
          :disabled="isLoading"
        >
          <i :class="action.icon"></i>
          <span>{{ action.label }}</span>
        </button>
      </div>

      <!-- 消息区域 -->
      <div class="ai-messages" ref="messagesContainer">
        <div v-if="messages.length === 0" class="welcome-message">
          <div class="welcome-content">
            <i class="fas fa-robot welcome-icon"></i>
            <h3>你好！我是你的AI学习助手</h3>
            <p>我可以帮助你：</p>
            <ul>
              <li>回答课程相关问题</li>
              <li>生成学习计划和建议</li>
              <li>解释复杂概念</li>
              <li>推荐相关课程</li>
            </ul>
            <div class="suggestion-chips">
              <button 
                v-for="suggestion in welcomeSuggestions" 
                :key="suggestion"
                class="suggestion-chip"
                @click="sendMessage(suggestion)"
              >
                {{ suggestion }}
              </button>
            </div>
          </div>
        </div>

        <div 
          v-for="(message, index) in messages" 
          :key="index"
          class="message"
          :class="{ 'user-message': message.role === 'user', 'assistant-message': message.role === 'assistant' }"
        >
          <div class="message-avatar">
            <i v-if="message.role === 'user'" class="fas fa-user"></i>
            <i v-else class="fas fa-robot"></i>
          </div>
          <div class="message-content">
            <div class="message-text" v-html="formatMessage(message.content)"></div>
            <div v-if="message.suggestions && message.suggestions.length > 0" class="message-suggestions">
              <button 
                v-for="suggestion in message.suggestions" 
                :key="suggestion"
                class="suggestion-btn"
                @click="sendMessage(suggestion)"
                :disabled="isLoading"
              >
                {{ suggestion }}
              </button>
            </div>
            <div v-if="message.actions && message.actions.length > 0" class="message-actions">
              <button 
                v-for="action in message.actions" 
                :key="action.label"
                class="action-btn"
                @click="handleAIAction(action)"
                :disabled="isLoading"
              >
                <i v-if="action.type === 'navigate'" class="fas fa-external-link-alt"></i>
                <i v-else-if="action.type === 'search'" class="fas fa-search"></i>
                <i v-else class="fas fa-star"></i>
                {{ action.label }}
              </button>
            </div>
            <div class="message-time">
              {{ formatTime(message.timestamp) }}
            </div>
          </div>
        </div>

        <!-- 加载指示器 -->
        <div v-if="isLoading" class="message assistant-message">
          <div class="message-avatar">
            <i class="fas fa-robot"></i>
          </div>
          <div class="message-content">
            <div class="typing-indicator">
              <span></span>
              <span></span>
              <span></span>
            </div>
          </div>
        </div>
      </div>

      <!-- 输入区域 -->
      <div class="ai-input">
        <div class="input-container">
          <textarea
            v-model="inputMessage"
            ref="messageInput"
            class="message-input"
            placeholder="输入你的问题..."
            rows="1"
            @keydown="handleKeyDown"
            @input="adjustTextareaHeight"
            :disabled="isLoading"
          ></textarea>
          <button 
            class="send-btn"
            @click="sendCurrentMessage"
            :disabled="!inputMessage.trim() || isLoading"
          >
            <i v-if="isLoading" class="fas fa-spinner fa-spin"></i>
            <i v-else class="fas fa-paper-plane"></i>
          </button>
        </div>
        
        <!-- 智能建议 -->
        <div v-if="smartSuggestions.length > 0 && !inputMessage" class="smart-suggestions">
          <button 
            v-for="suggestion in smartSuggestions" 
            :key="suggestion"
            class="smart-suggestion"
            @click="sendMessage(suggestion)"
            :disabled="isLoading"
          >
            {{ suggestion }}
          </button>
        </div>
      </div>

      <!-- 子组件面板 -->
      <AIQuickActions
        :visible="showQuickActions"
        :context="currentContext"
        @close="showQuickActions = false"
        @send-message="sendMessage"
        @action-result="handleActionResult"
      />

      <AISessionManager
        :visible="showSessions"
        :current-session-id="getCurrentSessionId()"
        @close="showSessions = false"
        @session-changed="handleSessionChanged"
      />
    </div>

    <!-- 设置面板 -->
    <AISettings
      :visible="showSettingsPanel"
      @close="showSettingsPanel = false"
      @settings-updated="handleSettingsUpdated"
    />
  </div>
</template>

<script>
import aiAssistantService from '@/services/aiAssistant'
import AIQuickActions from './AIQuickActions.vue'
import AISessionManager from './AISessionManager.vue'
import AISettings from './AISettings.vue'

export default {
  name: 'AIAssistant',
  components: {
    AIQuickActions,
    AISessionManager,
    AISettings
  },
  props: {
    context: {
      type: Object,
      default: () => ({})
    },
    autoStart: {
      type: Boolean,
      default: false
    }
  },
  data() {
    return {
      isMinimized: true,
      isExpanded: false,
      isLoading: false,
      connectionStatus: false,
      inputMessage: '',
      messages: [],
      hasUnreadMessages: false,
      showQuickActions: false,
      showSessions: false,
      showSettingsPanel: false,
      quickActions: [
        { key: 'summary', label: '课程摘要', icon: 'fas fa-file-alt' },
        { key: 'quiz', label: '生成测试', icon: 'fas fa-question-circle' },
        { key: 'plan', label: '学习计划', icon: 'fas fa-calendar-alt' },
        { key: 'recommend', label: '推荐课程', icon: 'fas fa-thumbs-up' }
      ],
      welcomeSuggestions: [
        '这门课程的重点是什么？',
        '帮我制定学习计划',
        '推荐相关课程',
        '我的学习进度如何？'
      ],
      smartSuggestions: []
    }
  },
  computed: {
    currentContext() {
      return {
        courseId: this.context.courseId,
        lessonId: this.context.lessonId,
        pageType: this.context.pageType || 'general',
        userRole: this.context.userRole || 'student'
      }
    }
  },
  mounted() {
    this.initializeAssistant()
    this.updateSmartSuggestions()
    
    if (this.autoStart) {
      this.isMinimized = false
    }
  },
  watch: {
    context: {
      handler() {
        this.updateSmartSuggestions()
      },
      deep: true
    },
    isMinimized(newVal) {
      if (!newVal) {
        this.hasUnreadMessages = false
        this.$nextTick(() => {
          this.scrollToBottom()
          this.focusInput()
        })
      }
    }
  },
  methods: {
    async initializeAssistant() {
      try {
        this.connectionStatus = await aiAssistantService.checkServiceStatus()
        
        // 加载历史消息
        const history = await aiAssistantService.getChatHistory()
        this.messages = history || []
        
        this.$nextTick(() => {
          this.scrollToBottom()
        })
      } catch (error) {
        console.error('初始化AI助手失败:', error)
        this.connectionStatus = false
      }
    },

    toggleAssistant() {
      this.isMinimized = !this.isMinimized
      if (!this.isMinimized) {
        this.hasUnreadMessages = false
      }
    },

    toggleExpanded() {
      this.isExpanded = !this.isExpanded
    },

    async sendMessage(message) {
      if (!message || !message.trim()) return

      this.inputMessage = ''
      this.isLoading = true

      try {
        const response = await aiAssistantService.sendMessage(message, this.currentContext)
        
        // 添加用户消息
        this.messages.push({
          role: 'user',
          content: message,
          timestamp: new Date()
        })

        // 添加AI回复
        this.messages.push({
          role: 'assistant',
          content: response.message,
          suggestions: response.suggestions || [],
          actions: response.actions || [],
          timestamp: new Date()
        })

        this.$nextTick(() => {
          this.scrollToBottom()
        })

        // 如果助手是最小化状态，显示未读消息指示
        if (this.isMinimized) {
          this.hasUnreadMessages = true
        }

      } catch (error) {
        console.error('发送消息失败:', error)
        this.$message.error('发送消息失败，请稍后重试')
      } finally {
        this.isLoading = false
      }
    },

    sendCurrentMessage() {
      if (this.inputMessage.trim()) {
        this.sendMessage(this.inputMessage.trim())
      }
    },

    async clearChat() {
      try {
        await aiAssistantService.clearChatHistory()
        this.messages = []
        this.$message.success('对话已清空')
      } catch (error) {
        console.error('清空对话失败:', error)
        this.$message.error('清空对话失败')
      }
    },

    async handleQuickAction(action) {
      switch (action.key) {
        case 'summary':
          if (this.currentContext.courseId) {
            await this.generateCourseSummary()
          } else {
            this.sendMessage('请为我介绍一下当前页面的内容')
          }
          break
        case 'quiz':
          if (this.currentContext.lessonId) {
            await this.generateQuiz()
          } else {
            this.sendMessage('能为我生成一些测试题目吗？')
          }
          break
        case 'plan':
          this.sendMessage('帮我制定一个学习计划')
          break
        case 'recommend':
          this.sendMessage('推荐一些相关的课程给我')
          break
      }
    },

    async generateCourseSummary() {
      if (!this.currentContext.courseId) return

      this.isLoading = true
      try {
        const summary = await aiAssistantService.generateCourseSummary(this.currentContext.courseId)
        
        this.messages.push({
          role: 'assistant',
          content: this.formatCourseSummary(summary),
          timestamp: new Date()
        })

        this.$nextTick(() => {
          this.scrollToBottom()
        })
      } catch (error) {
        console.error('生成课程摘要失败:', error)
        this.$message.error('生成课程摘要失败')
      } finally {
        this.isLoading = false
      }
    },

    async generateQuiz() {
      if (!this.currentContext.lessonId) return

      this.isLoading = true
      try {
        const quiz = await aiAssistantService.generateQuizQuestions(this.currentContext.lessonId, 5)
        
        this.messages.push({
          role: 'assistant',
          content: this.formatQuizQuestions(quiz),
          timestamp: new Date()
        })

        this.$nextTick(() => {
          this.scrollToBottom()
        })
      } catch (error) {
        console.error('生成测试题目失败:', error)
        this.$message.error('生成测试题目失败')
      } finally {
        this.isLoading = false
      }
    },

    handleAIAction(action) {
      aiAssistantService.handleAIAction(action)
    },

    updateSmartSuggestions() {
      this.smartSuggestions = aiAssistantService.getSmartSuggestions(this.currentContext.pageType)
    },

    handleKeyDown(event) {
      if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault()
        this.sendCurrentMessage()
      }
    },

    adjustTextareaHeight() {
      const textarea = this.$refs.messageInput
      if (textarea) {
        textarea.style.height = 'auto'
        textarea.style.height = Math.min(textarea.scrollHeight, 120) + 'px'
      }
    },

    scrollToBottom() {
      const container = this.$refs.messagesContainer
      if (container) {
        container.scrollTop = container.scrollHeight
      }
    },

    focusInput() {
      const input = this.$refs.messageInput
      if (input) {
        input.focus()
      }
    },

    formatMessage(content) {
      // 简单的markdown格式化
      return content
        .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
        .replace(/\*(.*?)\*/g, '<em>$1</em>')
        .replace(/`(.*?)`/g, '<code>$1</code>')
        .replace(/\n/g, '<br>')
    },

    formatCourseSummary(summary) {
      return `
        <div class="course-summary">
          <h4>📚 课程摘要</h4>
          <p>${summary.summary}</p>
          <h5>🎯 主要知识点：</h5>
          <ul>
            ${summary.key_points.map(point => `<li>${point}</li>`).join('')}
          </ul>
          <p><strong>难度：</strong>${summary.difficulty}</p>
          <p><strong>预估时间：</strong>${summary.estimated_time}</p>
        </div>
      `
    },

    formatQuizQuestions(quiz) {
      return `
        <div class="quiz-questions">
          <h4>📝 测试题目</h4>
          ${quiz.questions.map((q, index) => `
            <div class="quiz-question">
              <p><strong>题目 ${index + 1}：</strong>${q.question}</p>
              <ul class="quiz-options">
                ${q.options.map((option, i) => `
                  <li class="${i === q.correct_answer ? 'correct-answer' : ''}">${option}</li>
                `).join('')}
              </ul>
              <p class="quiz-explanation"><strong>解释：</strong>${q.explanation}</p>
            </div>
          `).join('')}
        </div>
      `
    },

    formatTime(timestamp) {
      const date = new Date(timestamp)
      const now = new Date()
      const diff = now - date

      if (diff < 60000) { // 1分钟内
        return '刚刚'
      } else if (diff < 3600000) { // 1小时内
        return Math.floor(diff / 60000) + '分钟前'
      } else if (diff < 86400000) { // 24小时内
        return Math.floor(diff / 3600000) + '小时前'
      } else {
        return date.toLocaleDateString()
      }
    },

    // 新增方法
    showQuickActionsPanel() {
      this.showQuickActions = true
    },

    showSessionManager() {
      this.showSessions = true
    },

    showSettings() {
      this.showSettingsPanel = true
    },

    getCurrentSessionId() {
      return aiAssistantService.getCurrentSessionId()
    },

    handleSessionChanged(sessionId) {
      // 切换会话后重新加载消息
      this.initializeAssistant()
    },

    handleActionResult(result) {
      // 处理快捷操作的结果
      switch (result.type) {
        case 'course-summary':
          this.messages.push({
            role: 'assistant',
            content: this.formatCourseSummary(result.data),
            timestamp: new Date()
          })
          break
        case 'quiz':
          this.messages.push({
            role: 'assistant',
            content: this.formatQuizQuestions(result.data),
            timestamp: new Date()
          })
          break
        case 'learning-plan':
          this.messages.push({
            role: 'assistant',
            content: this.formatLearningPlan(result.data),
            timestamp: new Date()
          })
          break
        case 'progress-analysis':
          this.messages.push({
            role: 'assistant',
            content: this.formatProgressAnalysis(result.data),
            timestamp: new Date()
          })
          break
        case 'recommendations':
          this.messages.push({
            role: 'assistant',
            content: this.formatRecommendations(result.data),
            timestamp: new Date()
          })
          break
        case 'translation':
          this.messages.push({
            role: 'assistant',
            content: this.formatTranslation(result.data),
            timestamp: new Date()
          })
          break
      }

      this.$nextTick(() => {
        this.scrollToBottom()
      })
    },

    handleSettingsUpdated(settings) {
      // 处理设置更新
      console.log('设置已更新:', settings)
      // 这里可以根据新设置调整AI助手的行为
    },

    formatLearningPlan(plan) {
      return `
        <div class="learning-plan">
          <h4>📅 个性化学习计划</h4>
          <p>${plan.plan}</p>
          <h5>🎯 学习里程碑：</h5>
          <ul>
            ${plan.milestones.map(milestone => `
              <li><strong>第${milestone.week}周：</strong>${milestone.title} - ${milestone.description}</li>
            `).join('')}
          </ul>
          <p><strong>预估完成时间：</strong>${plan.estimated_duration}</p>
        </div>
      `
    },

    formatProgressAnalysis(analysis) {
      return `
        <div class="progress-analysis">
          <h4>📊 学习进度分析</h4>
          <div class="score-display">
            <span class="score">${analysis.overall_score}</span>
            <span class="score-label">综合评分</span>
          </div>
          <h5>💪 学习优势：</h5>
          <ul>
            ${analysis.strengths.map(strength => `<li>${strength}</li>`).join('')}
          </ul>
          <h5>📈 改进建议：</h5>
          <ul>
            ${analysis.recommendations.map(rec => `<li>${rec}</li>`).join('')}
          </ul>
          <h5>🎯 下一步行动：</h5>
          <ul>
            ${analysis.next_steps.map(step => `<li>${step}</li>`).join('')}
          </ul>
        </div>
      `
    },

    formatRecommendations(recommendations) {
      return `
        <div class="recommendations">
          <h4>⭐ 个性化推荐</h4>
          <p><strong>推荐理由：</strong>${recommendations.reason}</p>
          <h5>📚 推荐课程：</h5>
          <div class="course-recommendations">
            ${recommendations.courses.map(course => `
              <div class="course-rec">
                <h6>${course.title}</h6>
                <p>${course.description}</p>
                <span class="score">匹配度: ${(course.score * 100).toFixed(0)}%</span>
              </div>
            `).join('')}
          </div>
          <h5>🏷️ 推荐主题：</h5>
          <div class="topic-tags">
            ${recommendations.topics.map(topic => `<span class="topic-tag">${topic}</span>`).join('')}
          </div>
        </div>
      `
    },

    formatTranslation(translation) {
      return `
        <div class="translation-result">
          <h4>🌐 翻译结果</h4>
          <div class="translation-content">
            <div class="translated-text">${translation.translated_text}</div>
            <div class="translation-meta">
              <span>源语言: ${translation.source_language}</span>
              <span>目标语言: ${translation.target_language}</span>
              <span>置信度: ${(translation.confidence * 100).toFixed(0)}%</span>
            </div>
          </div>
        </div>
      `
    }
  }
}
</script>

<style scoped>
.ai-assistant {
  position: fixed;
  bottom: 20px;
  right: 20px;
  z-index: 1000;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

.ai-assistant.minimized {
  width: auto;
  height: auto;
}

.ai-assistant.expanded {
  width: 450px;
  height: 600px;
}

.ai-assistant:not(.minimized):not(.expanded) {
  width: 350px;
  height: 500px;
}

.ai-trigger-btn {
  width: 60px;
  height: 60px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 24px;
  cursor: pointer;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  transition: all 0.3s ease;
  position: relative;
}

.ai-trigger-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 25px rgba(0, 0, 0, 0.2);
}

.unread-indicator {
  position: absolute;
  top: 8px;
  right: 8px;
  width: 12px;
  height: 12px;
  background: #ff4757;
  border-radius: 50%;
  border: 2px solid white;
}

.ai-container {
  background: white;
  border-radius: 16px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.15);
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
}

.ai-header {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-radius: 16px 16px 0 0;
}

.ai-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

.status-indicator {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-left: 8px;
}

.status-indicator.online {
  background: #2ed573;
}

.status-indicator.offline {
  background: #ffa502;
}

.ai-controls {
  display: flex;
  gap: 8px;
}

.control-btn {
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

.control-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}

.quick-actions {
  padding: 12px;
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  border-bottom: 1px solid #f0f0f0;
}

.quick-action-btn {
  background: #f8f9fa;
  border: 1px solid #e9ecef;
  border-radius: 20px;
  padding: 6px 12px;
  font-size: 12px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 4px;
  transition: all 0.2s;
}

.quick-action-btn:hover {
  background: #e9ecef;
  transform: translateY(-1px);
}

.quick-action-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.ai-messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.welcome-message {
  text-align: center;
  padding: 20px;
  color: #666;
}

.welcome-icon {
  font-size: 48px;
  color: #667eea;
  margin-bottom: 16px;
}

.welcome-content h3 {
  margin: 0 0 12px 0;
  color: #333;
}

.welcome-content ul {
  text-align: left;
  margin: 16px 0;
  padding-left: 20px;
}

.suggestion-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: center;
  margin-top: 16px;
}

.suggestion-chip {
  background: #f0f2ff;
  border: 1px solid #667eea;
  color: #667eea;
  border-radius: 16px;
  padding: 6px 12px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s;
}

.suggestion-chip:hover {
  background: #667eea;
  color: white;
}

.message {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}

.user-message {
  flex-direction: row-reverse;
}

.message-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  flex-shrink: 0;
}

.user-message .message-avatar {
  background: #667eea;
  color: white;
}

.assistant-message .message-avatar {
  background: #f8f9fa;
  color: #667eea;
  border: 2px solid #e9ecef;
}

.message-content {
  flex: 1;
  max-width: 80%;
}

.user-message .message-content {
  text-align: right;
}

.message-text {
  background: #f8f9fa;
  padding: 12px 16px;
  border-radius: 16px;
  line-height: 1.5;
  word-wrap: break-word;
}

.user-message .message-text {
  background: #667eea;
  color: white;
}

.message-suggestions {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.suggestion-btn {
  background: #f0f2ff;
  border: 1px solid #667eea;
  color: #667eea;
  border-radius: 12px;
  padding: 4px 8px;
  font-size: 11px;
  cursor: pointer;
  transition: all 0.2s;
}

.suggestion-btn:hover {
  background: #667eea;
  color: white;
}

.message-actions {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.action-btn {
  background: #fff;
  border: 1px solid #ddd;
  border-radius: 12px;
  padding: 4px 8px;
  font-size: 11px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 4px;
  transition: all 0.2s;
}

.action-btn:hover {
  background: #f8f9fa;
  border-color: #667eea;
}

.message-time {
  font-size: 10px;
  color: #999;
  margin-top: 4px;
}

.typing-indicator {
  display: flex;
  gap: 4px;
  padding: 12px 16px;
}

.typing-indicator span {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #ccc;
  animation: typing 1.4s infinite ease-in-out;
}

.typing-indicator span:nth-child(1) { animation-delay: -0.32s; }
.typing-indicator span:nth-child(2) { animation-delay: -0.16s; }

@keyframes typing {
  0%, 80%, 100% { transform: scale(0.8); opacity: 0.5; }
  40% { transform: scale(1); opacity: 1; }
}

.ai-input {
  border-top: 1px solid #f0f0f0;
  padding: 16px;
}

.input-container {
  display: flex;
  gap: 8px;
  align-items: flex-end;
}

.message-input {
  flex: 1;
  border: 1px solid #e9ecef;
  border-radius: 20px;
  padding: 10px 16px;
  resize: none;
  outline: none;
  font-family: inherit;
  font-size: 14px;
  line-height: 1.4;
  max-height: 120px;
  transition: border-color 0.2s;
}

.message-input:focus {
  border-color: #667eea;
}

.message-input:disabled {
  background: #f8f9fa;
  cursor: not-allowed;
}

.send-btn {
  width: 40px;
  height: 40px;
  background: #667eea;
  border: none;
  border-radius: 50%;
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  flex-shrink: 0;
}

.send-btn:hover:not(:disabled) {
  background: #5a67d8;
  transform: scale(1.05);
}

.send-btn:disabled {
  background: #ccc;
  cursor: not-allowed;
  transform: none;
}

.smart-suggestions {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.smart-suggestion {
  background: #f8f9fa;
  border: 1px solid #e9ecef;
  border-radius: 12px;
  padding: 4px 8px;
  font-size: 11px;
  cursor: pointer;
  transition: all 0.2s;
}

.smart-suggestion:hover {
  background: #e9ecef;
}

/* 课程摘要样式 */
.course-summary {
  background: #f8f9ff;
  border: 1px solid #e0e7ff;
  border-radius: 8px;
  padding: 12px;
  margin: 8px 0;
}

.course-summary h4, .course-summary h5 {
  margin: 0 0 8px 0;
  color: #4c51bf;
}

.course-summary ul {
  margin: 8px 0;
  padding-left: 20px;
}

/* 测试题目样式 */
.quiz-questions {
  background: #f0fff4;
  border: 1px solid #c6f6d5;
  border-radius: 8px;
  padding: 12px;
  margin: 8px 0;
}

.quiz-question {
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid #e2e8f0;
}

.quiz-question:last-child {
  border-bottom: none;
  margin-bottom: 0;
}

.quiz-options {
  list-style: none;
  padding: 0;
  margin: 8px 0;
}

.quiz-options li {
  padding: 4px 8px;
  margin: 4px 0;
  border-radius: 4px;
  background: #f7fafc;
}

.quiz-options li.correct-answer {
  background: #c6f6d5;
  color: #22543d;
  font-weight: 500;
}

.quiz-explanation {
  font-size: 12px;
  color: #666;
  font-style: italic;
}

/* 新增样式 */
.learning-plan {
  background: #f0f8ff;
  border: 1px solid #b3d9ff;
  border-radius: 8px;
  padding: 12px;
  margin: 8px 0;
}

.learning-plan h4, .learning-plan h5 {
  margin: 0 0 8px 0;
  color: #1e40af;
}

.progress-analysis {
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  border-radius: 8px;
  padding: 12px;
  margin: 8px 0;
}

.progress-analysis h4, .progress-analysis h5 {
  margin: 0 0 8px 0;
  color: #166534;
}

.score-display {
  text-align: center;
  margin: 12px 0;
}

.score {
  display: block;
  font-size: 32px;
  font-weight: bold;
  color: #059669;
}

.score-label {
  font-size: 12px;
  color: #6b7280;
}

.recommendations {
  background: #fefce8;
  border: 1px solid #fde047;
  border-radius: 8px;
  padding: 12px;
  margin: 8px 0;
}

.recommendations h4, .recommendations h5 {
  margin: 0 0 8px 0;
  color: #a16207;
}

.course-recommendations {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin: 8px 0;
}

.course-rec {
  background: white;
  border: 1px solid #fbbf24;
  border-radius: 6px;
  padding: 8px;
}

.course-rec h6 {
  margin: 0 0 4px 0;
  color: #92400e;
}

.course-rec p {
  margin: 0 0 4px 0;
  font-size: 12px;
  color: #6b7280;
}

.course-rec .score {
  font-size: 11px;
  color: #059669;
  font-weight: 500;
}

.topic-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin: 8px 0;
}

.topic-tag {
  background: #fbbf24;
  color: #92400e;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 11px;
  font-weight: 500;
}

.translation-result {
  background: #f3e8ff;
  border: 1px solid #c4b5fd;
  border-radius: 8px;
  padding: 12px;
  margin: 8px 0;
}

.translation-result h4 {
  margin: 0 0 8px 0;
  color: #7c3aed;
}

.translated-text {
  background: white;
  border: 1px solid #c4b5fd;
  border-radius: 6px;
  padding: 8px;
  margin: 8px 0;
  font-style: italic;
}

.translation-meta {
  display: flex;
  gap: 12px;
  font-size: 11px;
  color: #6b7280;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .ai-assistant.expanded,
  .ai-assistant:not(.minimized):not(.expanded) {
    width: calc(100vw - 40px);
    height: calc(100vh - 100px);
    bottom: 10px;
    right: 10px;
  }
  
  .quick-actions {
    padding: 8px;
  }
  
  .quick-action-btn {
    font-size: 11px;
    padding: 4px 8px;
  }

  .course-recommendations {
    gap: 6px;
  }

  .translation-meta {
    flex-direction: column;
    gap: 4px;
  }
}
</style>