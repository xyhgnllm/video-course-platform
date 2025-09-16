import api from './api'

/**
 * AI助手服务
 */
class AIAssistantService {
  constructor() {
    this.currentSessionId = null
    this.messageHistory = new Map() // 按会话ID存储消息历史
    this.isConnected = false
  }

  /**
   * 发送聊天消息
   * @param {string} message - 用户消息
   * @param {Object} context - 聊天上下文
   * @returns {Promise<Object>} 响应数据
   */
  async sendMessage(message, context = {}) {
    try {
      // 如果没有当前会话，创建新会话
      if (!this.currentSessionId) {
        this.currentSessionId = this.generateSessionId()
      }

      const requestData = {
        message,
        session_id: this.currentSessionId,
        context: {
          course_id: context.courseId,
          lesson_id: context.lessonId,
          page_type: context.pageType || 'general',
          user_role: context.userRole || 'student'
        }
      }

      const response = await api.post('/ai/chat', requestData)
      
      // 更新本地消息历史
      this.addMessageToHistory(this.currentSessionId, {
        role: 'user',
        content: message,
        timestamp: new Date()
      })
      
      this.addMessageToHistory(this.currentSessionId, {
        role: 'assistant',
        content: response.data.message,
        message_id: response.data.message_id,
        timestamp: new Date(),
        suggestions: response.data.suggestions,
        actions: response.data.actions
      })

      return response.data
    } catch (error) {
      console.error('发送消息失败:', error)
      throw new Error('发送消息失败，请稍后重试')
    }
  }

  /**
   * 获取聊天历史
   * @param {string} sessionId - 会话ID
   * @returns {Promise<Array>} 消息列表
   */
  async getChatHistory(sessionId = null) {
    try {
      const targetSessionId = sessionId || this.currentSessionId
      if (!targetSessionId) {
        return []
      }

      const response = await api.get(`/ai/chat/history/${targetSessionId}`)
      
      // 更新本地缓存
      this.messageHistory.set(targetSessionId, response.data)
      
      return response.data
    } catch (error) {
      console.error('获取聊天历史失败:', error)
      return []
    }
  }

  /**
   * 清空聊天历史
   * @param {string} sessionId - 会话ID
   * @returns {Promise<boolean>} 是否成功
   */
  async clearChatHistory(sessionId = null) {
    try {
      const targetSessionId = sessionId || this.currentSessionId
      if (!targetSessionId) {
        return true
      }

      await api.delete(`/ai/chat/history/${targetSessionId}`)
      
      // 清空本地缓存
      this.messageHistory.delete(targetSessionId)
      
      // 如果清空的是当前会话，重置会话ID
      if (targetSessionId === this.currentSessionId) {
        this.currentSessionId = null
      }
      
      return true
    } catch (error) {
      console.error('清空聊天历史失败:', error)
      return false
    }
  }

  /**
   * 生成课程摘要
   * @param {number} courseId - 课程ID
   * @returns {Promise<Object>} 课程摘要
   */
  async generateCourseSummary(courseId) {
    try {
      const response = await api.post(`/ai/course/${courseId}/summary`)
      return response.data
    } catch (error) {
      console.error('生成课程摘要失败:', error)
      throw new Error('生成课程摘要失败，请稍后重试')
    }
  }

  /**
   * 生成测试题目
   * @param {number} lessonId - 课时ID
   * @param {number} questionCount - 题目数量
   * @returns {Promise<Object>} 测试题目
   */
  async generateQuizQuestions(lessonId, questionCount = 5) {
    try {
      const response = await api.post(`/ai/lesson/${lessonId}/quiz`, {
        question_count: questionCount
      })
      return response.data
    } catch (error) {
      console.error('生成测试题目失败:', error)
      throw new Error('生成测试题目失败，请稍后重试')
    }
  }

  /**
   * 解释概念
   * @param {string} concept - 概念名称
   * @param {string} context - 上下文
   * @returns {Promise<Object>} 概念解释
   */
  async explainConcept(concept, context = '') {
    try {
      const response = await api.post('/ai/concept/explain', {
        concept,
        context
      })
      return response.data
    } catch (error) {
      console.error('解释概念失败:', error)
      throw new Error('解释概念失败，请稍后重试')
    }
  }

  /**
   * 生成学习计划
   * @param {Object} preferences - 学习偏好
   * @returns {Promise<Object>} 学习计划
   */
  async generateLearningPlan(preferences) {
    try {
      const response = await api.post('/ai/learning-plan', preferences)
      return response.data
    } catch (error) {
      console.error('生成学习计划失败:', error)
      throw new Error('生成学习计划失败，请稍后重试')
    }
  }

  /**
   * 获取个性化推荐
   * @returns {Promise<Object>} 推荐内容
   */
  async getPersonalizedRecommendations() {
    try {
      const response = await api.get('/ai/recommendations')
      return response.data
    } catch (error) {
      console.error('获取个性化推荐失败:', error)
      throw new Error('获取个性化推荐失败，请稍后重试')
    }
  }

  /**
   * 分析学习进度
   * @returns {Promise<Object>} 进度分析
   */
  async analyzeLearningProgress() {
    try {
      const response = await api.get('/ai/progress/analysis')
      return response.data
    } catch (error) {
      console.error('分析学习进度失败:', error)
      throw new Error('分析学习进度失败，请稍后重试')
    }
  }

  /**
   * 翻译内容
   * @param {string} content - 要翻译的内容
   * @param {string} targetLanguage - 目标语言
   * @returns {Promise<Object>} 翻译结果
   */
  async translateContent(content, targetLanguage) {
    try {
      const response = await api.post('/ai/translate', {
        content,
        target_language: targetLanguage
      })
      return response.data
    } catch (error) {
      console.error('翻译内容失败:', error)
      throw new Error('翻译内容失败，请稍后重试')
    }
  }

  /**
   * 生成视频转录
   * @param {string} videoUrl - 视频URL
   * @returns {Promise<Object>} 转录结果
   */
  async generateTranscript(videoUrl) {
    try {
      const response = await api.post('/ai/transcript', {
        video_url: videoUrl
      })
      return response.data
    } catch (error) {
      console.error('生成转录失败:', error)
      throw new Error('生成转录失败，请稍后重试')
    }
  }

  /**
   * 生成字幕
   * @param {string} videoUrl - 视频URL
   * @param {string} language - 语言
   * @returns {Promise<Object>} 字幕结果
   */
  async generateSubtitles(videoUrl, language = 'zh-CN') {
    try {
      const response = await api.post('/ai/subtitles', {
        video_url: videoUrl,
        language
      })
      return response.data
    } catch (error) {
      console.error('生成字幕失败:', error)
      throw new Error('生成字幕失败，请稍后重试')
    }
  }

  /**
   * 开始新会话
   * @returns {string} 新的会话ID
   */
  startNewSession() {
    this.currentSessionId = this.generateSessionId()
    return this.currentSessionId
  }

  /**
   * 切换到指定会话
   * @param {string} sessionId - 会话ID
   */
  switchToSession(sessionId) {
    this.currentSessionId = sessionId
  }

  /**
   * 获取当前会话ID
   * @returns {string|null} 当前会话ID
   */
  getCurrentSessionId() {
    return this.currentSessionId
  }

  /**
   * 获取本地消息历史
   * @param {string} sessionId - 会话ID
   * @returns {Array} 消息列表
   */
  getLocalMessageHistory(sessionId = null) {
    const targetSessionId = sessionId || this.currentSessionId
    return this.messageHistory.get(targetSessionId) || []
  }

  /**
   * 添加消息到本地历史
   * @param {string} sessionId - 会话ID
   * @param {Object} message - 消息对象
   */
  addMessageToHistory(sessionId, message) {
    if (!this.messageHistory.has(sessionId)) {
      this.messageHistory.set(sessionId, [])
    }
    this.messageHistory.get(sessionId).push(message)
  }

  /**
   * 生成会话ID
   * @returns {string} 会话ID
   */
  generateSessionId() {
    return 'session_' + Date.now() + '_' + Math.random().toString(36).substr(2, 9)
  }

  /**
   * 获取智能建议
   * @param {string} currentContext - 当前上下文
   * @returns {Array} 建议列表
   */
  getSmartSuggestions(currentContext = 'general') {
    const suggestions = {
      general: [
        '我想了解这门课程的重点内容',
        '能帮我制定一个学习计划吗？',
        '推荐一些相关的课程给我',
        '我的学习进度怎么样？'
      ],
      course: [
        '这门课程的难度如何？',
        '学完这门课程需要多长时间？',
        '有什么前置知识要求吗？',
        '能生成一些练习题吗？'
      ],
      lesson: [
        '这节课的重点是什么？',
        '能解释一下这个概念吗？',
        '有相关的例子吗？',
        '生成一些测试题目'
      ],
      dashboard: [
        '分析我的学习情况',
        '推荐下一步学习内容',
        '我的学习目标完成情况如何？',
        '制定新的学习计划'
      ]
    }

    return suggestions[currentContext] || suggestions.general
  }

  /**
   * 处理AI操作
   * @param {Object} action - 操作对象
   */
  handleAIAction(action) {
    switch (action.type) {
      case 'navigate':
        // 导航到指定页面
        if (action.data && action.data.path) {
          window.location.href = action.data.path
        }
        break
      case 'search':
        // 执行搜索
        if (action.data && action.data.type) {
          // 触发搜索事件
          window.dispatchEvent(new CustomEvent('ai-search', {
            detail: action.data
          }))
        }
        break
      case 'recommend':
        // 显示推荐内容
        if (action.data) {
          window.dispatchEvent(new CustomEvent('ai-recommend', {
            detail: action.data
          }))
        }
        break
      default:
        console.log('未知的AI操作类型:', action.type)
    }
  }

  /**
   * 检查AI服务状态
   * @returns {Promise<boolean>} 服务是否可用
   */
  async checkServiceStatus() {
    try {
      // 发送一个简单的测试消息
      await this.sendMessage('测试连接', { pageType: 'test' })
      this.isConnected = true
      return true
    } catch (error) {
      this.isConnected = false
      return false
    }
  }

  /**
   * 获取服务连接状态
   * @returns {boolean} 是否已连接
   */
  getConnectionStatus() {
    return this.isConnected
  }
}

// 创建单例实例
const aiAssistantService = new AIAssistantService()

export default aiAssistantService