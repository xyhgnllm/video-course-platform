import api from '../api/client'

/**
 * 学习进度服务
 */
class LearningProgressService {
  constructor() {
    this.progressCache = new Map() // 进度缓存
    this.sessionCache = new Map() // 会话缓存
    this.syncQueue = [] // 同步队列
    this.isSyncing = false // 是否正在同步
    this.syncInterval = null // 同步定时器
  }

  /**
   * 初始化服务
   */
  init() {
    // 启动定期同步
    this.startPeriodicSync()
    
    // 监听页面关闭事件，确保数据同步
    window.addEventListener('beforeunload', () => {
      this.syncAllProgress()
    })
    
    // 监听页面可见性变化
    document.addEventListener('visibilitychange', () => {
      if (document.hidden) {
        this.syncAllProgress()
      }
    })
  }

  /**
   * 更新课时学习进度
   * @param {number} lessonId 课时ID
   * @param {Object} progressData 进度数据
   * @returns {Promise<Object>} 更新结果
   */
  async updateLessonProgress(lessonId, progressData) {
    try {
      const response = await api.post(`/lessons/${lessonId}/progress`, progressData)
      
      // 更新缓存
      this.progressCache.set(lessonId, {
        ...response.data.progress,
        lastUpdated: Date.now()
      })
      
      return response.data
    } catch (error) {
      console.error('更新课时进度失败:', error)
      
      // 添加到同步队列
      this.addToSyncQueue('updateProgress', lessonId, progressData)
      throw error
    }
  }

  /**
   * 获取课时学习进度
   * @param {number} lessonId 课时ID
   * @param {boolean} useCache 是否使用缓存
   * @returns {Promise<Object>} 学习进度
   */
  async getLessonProgress(lessonId, useCache = true) {
    // 检查缓存
    if (useCache && this.progressCache.has(lessonId)) {
      const cached = this.progressCache.get(lessonId)
      if (Date.now() - cached.lastUpdated < 5 * 60 * 1000) { // 5分钟缓存
        return cached
      }
    }

    try {
      const response = await api.get(`/lessons/${lessonId}/progress`)
      const progress = response.data.progress

      // 更新缓存
      if (progress) {
        this.progressCache.set(lessonId, {
          ...progress,
          lastUpdated: Date.now()
        })
      }

      return progress
    } catch (error) {
      console.error('获取课时进度失败:', error)
      return null
    }
  }

  /**
   * 获取课程学习进度
   * @param {number} courseId 课程ID
   * @returns {Promise<Object>} 课程进度
   */
  async getCourseProgress(courseId) {
    try {
      const response = await api.get(`/courses/${courseId}/progress`)
      return response.data.progress
    } catch (error) {
      console.error('获取课程进度失败:', error)
      return null
    }
  }

  /**
   * 获取用户所有学习进度
   * @param {Object} options 查询选项
   * @returns {Promise<Array>} 学习进度列表
   */
  async getUserAllProgress(options = {}) {
    try {
      const params = {
        page: options.page || 1,
        page_size: options.pageSize || 20
      }

      const response = await api.get('/progress/all', { params })
      return response.data
    } catch (error) {
      console.error('获取用户进度失败:', error)
      return { progresses: [], page: 1, page_size: 20 }
    }
  }

  /**
   * 开始观看会话
   * @param {number} lessonId 课时ID
   * @param {Object} sessionData 会话数据
   * @returns {Promise<Object>} 会话信息
   */
  async startWatchSession(lessonId, sessionData = {}) {
    try {
      const requestData = {
        start_position: sessionData.startPosition || 0,
        quality: sessionData.quality || '480p',
        device_type: this.getDeviceType(),
        ...sessionData
      }

      const response = await api.post(`/lessons/${lessonId}/session/start`, requestData)
      const session = response.data.session

      // 缓存会话信息
      this.sessionCache.set(lessonId, {
        ...session,
        lastUpdated: Date.now()
      })

      return session
    } catch (error) {
      console.error('开始观看会话失败:', error)
      throw error
    }
  }

  /**
   * 更新观看会话
   * @param {string} sessionId 会话ID
   * @param {Object} sessionData 会话数据
   * @returns {Promise<Object>} 更新结果
   */
  async updateWatchSession(sessionId, sessionData) {
    try {
      const response = await api.put(`/sessions/${sessionId}`, sessionData)
      return response.data
    } catch (error) {
      console.error('更新观看会话失败:', error)
      
      // 添加到同步队列
      this.addToSyncQueue('updateSession', sessionId, sessionData)
      throw error
    }
  }

  /**
   * 结束观看会话
   * @param {string} sessionId 会话ID
   * @param {number} endPosition 结束位置
   * @returns {Promise<Object>} 结束结果
   */
  async endWatchSession(sessionId, endPosition) {
    try {
      const response = await api.post(`/sessions/${sessionId}/end`, {
        end_position: endPosition
      })
      
      // 清除缓存
      for (const [lessonId, session] of this.sessionCache.entries()) {
        if (session.session_id === sessionId) {
          this.sessionCache.delete(lessonId)
          break
        }
      }
      
      return response.data
    } catch (error) {
      console.error('结束观看会话失败:', error)
      
      // 添加到同步队列
      this.addToSyncQueue('endSession', sessionId, { end_position: endPosition })
      throw error
    }
  }

  /**
   * 获取学习统计
   * @returns {Promise<Object>} 学习统计
   */
  async getLearningStats() {
    try {
      const response = await api.get('/progress/stats')
      return response.data.stats
    } catch (error) {
      console.error('获取学习统计失败:', error)
      return null
    }
  }

  /**
   * 获取每日进度
   * @param {string} date 日期 (YYYY-MM-DD)
   * @returns {Promise<Object>} 每日进度
   */
  async getDailyProgress(date = null) {
    try {
      const params = date ? { date } : {}
      const response = await api.get('/progress/daily', { params })
      return response.data.daily_stats
    } catch (error) {
      console.error('获取每日进度失败:', error)
      return null
    }
  }

  /**
   * 获取每周进度
   * @param {string} startDate 开始日期 (YYYY-MM-DD)
   * @returns {Promise<Object>} 每周进度
   */
  async getWeeklyProgress(startDate = null) {
    try {
      const params = startDate ? { start_date: startDate } : {}
      const response = await api.get('/progress/weekly', { params })
      return response.data.weekly_stats
    } catch (error) {
      console.error('获取每周进度失败:', error)
      return null
    }
  }

  /**
   * 获取每月进度
   * @param {number} year 年份
   * @param {number} month 月份
   * @returns {Promise<Object>} 每月进度
   */
  async getMonthlyProgress(year = null, month = null) {
    try {
      const params = {}
      if (year) params.year = year
      if (month) params.month = month
      
      const response = await api.get('/progress/monthly', { params })
      return response.data.monthly_stats
    } catch (error) {
      console.error('获取每月进度失败:', error)
      return null
    }
  }

  /**
   * 获取断点续播位置
   * @param {number} lessonId 课时ID
   * @returns {Promise<number>} 续播位置（秒）
   */
  async getResumePosition(lessonId) {
    try {
      const response = await api.get(`/lessons/${lessonId}/resume`)
      return response.data.resume_position || 0
    } catch (error) {
      console.error('获取续播位置失败:', error)
      return 0
    }
  }

  /**
   * 保存断点续播位置
   * @param {number} lessonId 课时ID
   * @param {number} position 位置（秒）
   * @returns {Promise<boolean>} 保存结果
   */
  async saveResumePosition(lessonId, position) {
    try {
      await api.post(`/lessons/${lessonId}/resume`, { position })
      return true
    } catch (error) {
      console.error('保存续播位置失败:', error)
      
      // 添加到同步队列
      this.addToSyncQueue('saveResume', lessonId, { position })
      return false
    }
  }

  /**
   * 创建学习目标
   * @param {Object} goalData 目标数据
   * @returns {Promise<Object>} 创建结果
   */
  async createLearningGoal(goalData) {
    try {
      const response = await api.post('/progress/goals', goalData)
      return response.data.goal
    } catch (error) {
      console.error('创建学习目标失败:', error)
      throw error
    }
  }

  /**
   * 获取用户学习目标
   * @returns {Promise<Array>} 学习目标列表
   */
  async getUserGoals() {
    try {
      const response = await api.get('/progress/goals')
      return response.data.goals || []
    } catch (error) {
      console.error('获取学习目标失败:', error)
      return []
    }
  }

  /**
   * 生成学习报告
   * @param {Object} options 报告选项
   * @returns {Promise<Object>} 学习报告
   */
  async generateLearningReport(options = {}) {
    try {
      const params = {
        type: options.type || 'weekly',
        start_date: options.startDate,
        end_date: options.endDate
      }

      const response = await api.get('/progress/report', { params })
      return response.data.report
    } catch (error) {
      console.error('生成学习报告失败:', error)
      throw error
    }
  }

  /**
   * 批量更新进度（离线同步）
   * @param {Array} progressList 进度列表
   * @returns {Promise<boolean>} 同步结果
   */
  async batchUpdateProgress(progressList) {
    try {
      const response = await api.post('/progress/batch', {
        progress_list: progressList
      })
      return response.data.success || false
    } catch (error) {
      console.error('批量更新进度失败:', error)
      return false
    }
  }

  /**
   * 智能进度追踪
   * @param {Object} player Video.js播放器实例
   * @param {number} lessonId 课时ID
   * @param {number} courseId 课程ID
   */
  trackProgress(player, lessonId, courseId) {
    if (!player || !lessonId) return

    let lastSaveTime = 0
    let watchStartTime = Date.now()
    let totalWatchTime = 0
    let sessionId = null

    // 开始观看会话
    this.startWatchSession(lessonId, {
      startPosition: Math.floor(player.currentTime() || 0)
    }).then(session => {
      sessionId = session.session_id
    }).catch(error => {
      console.error('开始会话失败:', error)
    })

    // 播放事件
    player.on('play', () => {
      watchStartTime = Date.now()
    })

    // 暂停事件
    player.on('pause', () => {
      if (watchStartTime > 0) {
        totalWatchTime += Date.now() - watchStartTime
        watchStartTime = 0
      }
      this.saveProgressNow(player, lessonId, courseId, totalWatchTime)
    })

    // 结束事件
    player.on('ended', () => {
      if (watchStartTime > 0) {
        totalWatchTime += Date.now() - watchStartTime
      }

      // 标记为完成
      this.updateLessonProgress(lessonId, {
        course_id: courseId,
        current_time: player.duration(),
        duration: player.duration(),
        watch_time: Math.floor(totalWatchTime / 1000),
        is_completed: true,
        force_complete: true
      })

      // 结束会话
      if (sessionId) {
        this.endWatchSession(sessionId, Math.floor(player.duration()))
      }
    })

    // 时间更新事件（定期保存）
    player.on('timeupdate', () => {
      const now = Date.now()
      if (now - lastSaveTime > 30000) { // 每30秒保存一次
        lastSaveTime = now
        
        if (watchStartTime > 0) {
          const currentWatchTime = totalWatchTime + (now - watchStartTime)
          this.saveProgressNow(player, lessonId, courseId, currentWatchTime)
        }
      }
    })

    // 跳转事件
    player.on('seeked', () => {
      this.saveResumePosition(lessonId, Math.floor(player.currentTime()))
    })

    // 错误事件
    player.on('error', () => {
      if (watchStartTime > 0) {
        totalWatchTime += Date.now() - watchStartTime
        watchStartTime = 0
      }
      this.saveProgressNow(player, lessonId, courseId, totalWatchTime)
    })
  }

  /**
   * 立即保存进度
   * @private
   */
  async saveProgressNow(player, lessonId, courseId, totalWatchTime) {
    try {
      const currentTime = player.currentTime() || 0
      const duration = player.duration() || 0
      
      await this.updateLessonProgress(lessonId, {
        course_id: courseId,
        current_time: currentTime,
        duration: duration,
        watch_time: Math.floor(totalWatchTime / 1000),
        is_completed: false
      })

      // 保存续播位置
      await this.saveResumePosition(lessonId, Math.floor(currentTime))
    } catch (error) {
      console.error('保存进度失败:', error)
    }
  }

  /**
   * 添加到同步队列
   * @private
   */
  addToSyncQueue(action, id, data) {
    this.syncQueue.push({
      action,
      id,
      data,
      timestamp: Date.now()
    })

    // 限制队列大小
    if (this.syncQueue.length > 100) {
      this.syncQueue = this.syncQueue.slice(-50)
    }
  }

  /**
   * 开始定期同步
   * @private
   */
  startPeriodicSync() {
    if (this.syncInterval) {
      clearInterval(this.syncInterval)
    }

    this.syncInterval = setInterval(() => {
      this.syncAllProgress()
    }, 5 * 60 * 1000) // 每5分钟同步一次
  }

  /**
   * 同步所有进度
   * @private
   */
  async syncAllProgress() {
    if (this.isSyncing || this.syncQueue.length === 0) {
      return
    }

    this.isSyncing = true

    try {
      const queue = [...this.syncQueue]
      this.syncQueue = []

      for (const item of queue) {
        try {
          switch (item.action) {
            case 'updateProgress':
              await this.updateLessonProgress(item.id, item.data)
              break
            case 'updateSession':
              await this.updateWatchSession(item.id, item.data)
              break
            case 'endSession':
              await this.endWatchSession(item.id, item.data.end_position)
              break
            case 'saveResume':
              await this.saveResumePosition(item.id, item.data.position)
              break
          }
        } catch (error) {
          console.error('同步失败:', error)
          // 重新加入队列
          this.syncQueue.push(item)
        }
      }
    } finally {
      this.isSyncing = false
    }
  }

  /**
   * 获取设备类型
   * @private
   */
  getDeviceType() {
    const userAgent = navigator.userAgent.toLowerCase()
    
    if (/mobile|android|iphone|ipad|phone/i.test(userAgent)) {
      return 'mobile'
    } else if (/tablet|ipad/i.test(userAgent)) {
      return 'tablet'
    } else {
      return 'desktop'
    }
  }

  /**
   * 格式化时间
   * @param {number} seconds 秒数
   * @returns {string} 格式化的时间
   */
  formatTime(seconds) {
    if (!seconds || isNaN(seconds)) return '0分钟'
    
    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    
    if (hours > 0) {
      return `${hours}小时${minutes}分钟`
    }
    return `${minutes}分钟`
  }

  /**
   * 计算学习效率
   * @param {Object} stats 学习统计
   * @returns {Object} 效率分析
   */
  calculateEfficiency(stats) {
    if (!stats) return null

    const efficiency = {
      completionRate: stats.completion_rate || 0,
      averageSessionTime: 0,
      consistencyScore: 0,
      focusScore: 0
    }

    // 计算平均会话时间
    if (stats.total_lessons > 0) {
      efficiency.averageSessionTime = stats.total_watch_time / stats.total_lessons
    }

    // 计算一致性分数（基于连续学习天数）
    if (stats.current_streak > 0) {
      efficiency.consistencyScore = Math.min(100, stats.current_streak * 10)
    }

    // 计算专注度分数（基于完成率）
    efficiency.focusScore = efficiency.completionRate

    return efficiency
  }

  /**
   * 清理缓存
   */
  clearCache() {
    this.progressCache.clear()
    this.sessionCache.clear()
  }

  /**
   * 销毁服务
   */
  destroy() {
    if (this.syncInterval) {
      clearInterval(this.syncInterval)
      this.syncInterval = null
    }
    
    // 最后同步一次
    this.syncAllProgress()
    
    this.clearCache()
  }
}

// 创建单例实例
const learningProgressService = new LearningProgressService()

// 自动初始化
if (typeof window !== 'undefined') {
  learningProgressService.init()
}

export default learningProgressService