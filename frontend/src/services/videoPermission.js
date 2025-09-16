import api from '../api/client'

/**
 * 视频权限服务
 */
class VideoPermissionService {
  constructor() {
    this.playTokens = new Map() // 存储播放令牌
    this.accessCache = new Map() // 缓存权限检查结果
    this.violationReports = [] // 违规报告队列
  }

  /**
   * 检查课时访问权限
   * @param {number} lessonId 课时ID
   * @param {boolean} useCache 是否使用缓存
   * @returns {Promise<Object>} 权限检查结果
   */
  async checkLessonAccess(lessonId, useCache = true) {
    const cacheKey = `lesson_access_${lessonId}`
    
    // 检查缓存
    if (useCache && this.accessCache.has(cacheKey)) {
      const cached = this.accessCache.get(cacheKey)
      if (Date.now() - cached.timestamp < 5 * 60 * 1000) { // 5分钟缓存
        return cached.data
      }
    }

    try {
      const response = await api.get(`/lessons/${lessonId}/access`)
      const result = response.data

      // 缓存结果
      this.accessCache.set(cacheKey, {
        data: result,
        timestamp: Date.now()
      })

      return result
    } catch (error) {
      console.error('检查课时访问权限失败:', error)
      throw error
    }
  }

  /**
   * 生成播放令牌
   * @param {number} lessonId 课时ID
   * @returns {Promise<Object>} 播放令牌信息
   */
  async generatePlayToken(lessonId) {
    try {
      const response = await api.post(`/lessons/${lessonId}/play-token`)
      const tokenData = response.data

      // 存储令牌
      this.playTokens.set(lessonId, {
        ...tokenData,
        createdAt: Date.now()
      })

      return tokenData
    } catch (error) {
      console.error('生成播放令牌失败:', error)
      throw error
    }
  }

  /**
   * 验证播放令牌
   * @param {string} token 播放令牌
   * @param {number} lessonId 课时ID
   * @returns {Promise<Object>} 验证结果
   */
  async validatePlayToken(token, lessonId) {
    try {
      const response = await api.get(`/lessons/${lessonId}/validate-token`, {
        params: { token }
      })
      return response.data
    } catch (error) {
      console.error('验证播放令牌失败:', error)
      throw error
    }
  }

  /**
   * 获取有效的播放令牌
   * @param {number} lessonId 课时ID
   * @returns {Promise<string|null>} 播放令牌
   */
  async getValidPlayToken(lessonId) {
    // 检查是否有缓存的令牌
    const cached = this.playTokens.get(lessonId)
    if (cached) {
      const now = Date.now()
      const expiresAt = new Date(cached.expires_at).getTime()
      
      // 如果令牌还有10分钟以上有效期，直接使用
      if (expiresAt - now > 10 * 60 * 1000) {
        return cached.token
      }
    }

    // 生成新令牌
    try {
      const tokenData = await this.generatePlayToken(lessonId)
      return tokenData.token
    } catch (error) {
      console.error('获取播放令牌失败:', error)
      return null
    }
  }

  /**
   * 记录播放事件
   * @param {Object} eventData 事件数据
   */
  async recordPlaybackEvent(eventData) {
    try {
      await api.post('/playback/events', eventData)
    } catch (error) {
      console.error('记录播放事件失败:', error)
      // 不抛出错误，避免影响播放体验
    }
  }

  /**
   * 更新观看进度
   * @param {number} lessonId 课时ID
   * @param {Object} progressData 进度数据
   */
  async updateWatchProgress(lessonId, progressData) {
    try {
      const response = await api.post(`/lessons/${lessonId}/progress`, progressData)
      return response.data
    } catch (error) {
      console.error('更新观看进度失败:', error)
      throw error
    }
  }

  /**
   * 获取观看进度
   * @param {number} lessonId 课时ID
   * @returns {Promise<Object>} 观看进度
   */
  async getWatchProgress(lessonId) {
    try {
      const response = await api.get(`/lessons/${lessonId}/progress`)
      return response.data
    } catch (error) {
      console.error('获取观看进度失败:', error)
      return null
    }
  }

  /**
   * 获取视频质量选项
   * @param {number} lessonId 课时ID
   * @returns {Promise<Object>} 质量选项
   */
  async getVideoQualityOptions(lessonId) {
    try {
      const response = await api.get(`/lessons/${lessonId}/quality-options`)
      return response.data
    } catch (error) {
      console.error('获取视频质量选项失败:', error)
      return {
        available: [
          { quality: '480p', label: '标清', bitrate: 800 }
        ],
        default: '480p'
      }
    }
  }

  /**
   * 报告违规行为
   * @param {Object} violationData 违规数据
   */
  async reportViolation(violationData) {
    // 添加到队列
    this.violationReports.push({
      ...violationData,
      timestamp: Date.now()
    })

    // 批量发送违规报告
    this.flushViolationReports()
  }

  /**
   * 批量发送违规报告
   */
  async flushViolationReports() {
    if (this.violationReports.length === 0) return

    const reports = [...this.violationReports]
    this.violationReports = []

    try {
      await api.post('/violations/report', { reports })
    } catch (error) {
      console.error('发送违规报告失败:', error)
      // 重新加入队列
      this.violationReports.unshift(...reports)
    }
  }

  /**
   * 检查权限并处理权限不足的情况
   * @param {number} lessonId 课时ID
   * @param {Function} onPermissionDenied 权限不足回调
   * @returns {Promise<Object>} 权限检查结果
   */
  async checkAndHandlePermission(lessonId, onPermissionDenied) {
    try {
      const accessResult = await this.checkLessonAccess(lessonId)
      
      if (!accessResult.has_access) {
        if (onPermissionDenied) {
          onPermissionDenied(accessResult)
        }
        return accessResult
      }

      return accessResult
    } catch (error) {
      console.error('权限检查失败:', error)
      throw error
    }
  }

  /**
   * 创建带权限控制的视频URL
   * @param {string} baseUrl 基础视频URL
   * @param {string} token 播放令牌
   * @returns {string} 带权限控制的URL
   */
  createSecureVideoUrl(baseUrl, token) {
    const url = new URL(baseUrl)
    url.searchParams.set('token', token)
    url.searchParams.set('t', Date.now()) // 防止缓存
    return url.toString()
  }

  /**
   * 监控播放行为
   * @param {Object} player Video.js播放器实例
   * @param {number} lessonId 课时ID
   * @param {Object} accessResult 权限检查结果
   */
  monitorPlayback(player, lessonId, accessResult) {
    if (!player) return

    let lastReportTime = 0
    let watchStartTime = Date.now()
    let totalWatchTime = 0

    // 播放事件监听
    player.on('play', () => {
      watchStartTime = Date.now()
      this.recordPlaybackEvent({
        lesson_id: lessonId,
        event_type: 'play',
        current_time: player.currentTime(),
        duration: player.duration()
      })
    })

    player.on('pause', () => {
      if (watchStartTime > 0) {
        totalWatchTime += Date.now() - watchStartTime
        watchStartTime = 0
      }
      
      this.recordPlaybackEvent({
        lesson_id: lessonId,
        event_type: 'pause',
        current_time: player.currentTime(),
        duration: player.duration()
      })
    })

    player.on('ended', () => {
      if (watchStartTime > 0) {
        totalWatchTime += Date.now() - watchStartTime
      }

      this.recordPlaybackEvent({
        lesson_id: lessonId,
        event_type: 'end',
        current_time: player.currentTime(),
        duration: player.duration()
      })

      // 更新完成状态
      this.updateWatchProgress(lessonId, {
        current_time: player.duration(),
        duration: player.duration(),
        is_completed: true
      })
    })

    // 时间更新监听
    player.on('timeupdate', () => {
      const currentTime = player.currentTime()
      const duration = player.duration()

      // 权限控制：试看时长限制
      if (accessResult.access_type === 'preview' && 
          accessResult.preview_duration > 0 && 
          currentTime >= accessResult.preview_duration) {
        
        player.pause()
        this.reportViolation({
          lesson_id: lessonId,
          violation_type: 'preview_time_exceeded',
          description: `试看时长超限: ${currentTime}s / ${accessResult.preview_duration}s`
        })
        return
      }

      // 定期更新进度（每30秒）
      const now = Date.now()
      if (now - lastReportTime > 30000) {
        lastReportTime = now
        
        this.updateWatchProgress(lessonId, {
          current_time: currentTime,
          duration: duration,
          is_completed: false
        })
      }
    })

    // 跳转监听
    player.on('seeked', () => {
      const currentTime = player.currentTime()
      
      // 权限控制：试看模式不允许跳转
      if (accessResult.access_type === 'preview' && !accessResult.can_seek) {
        // 跳转到试看范围内
        const maxTime = Math.min(currentTime, accessResult.preview_duration)
        player.currentTime(maxTime)
        
        this.reportViolation({
          lesson_id: lessonId,
          violation_type: 'unauthorized_seek',
          description: `试看模式下尝试跳转到: ${currentTime}s`
        })
        return
      }

      this.recordPlaybackEvent({
        lesson_id: lessonId,
        event_type: 'seek',
        current_time: currentTime,
        duration: player.duration()
      })
    })

    // 错误监听
    player.on('error', (error) => {
      this.recordPlaybackEvent({
        lesson_id: lessonId,
        event_type: 'error',
        current_time: player.currentTime(),
        duration: player.duration(),
        error_code: error.code,
        error_message: error.message
      })
    })
  }

  /**
   * 清理缓存
   */
  clearCache() {
    this.accessCache.clear()
    this.playTokens.clear()
  }

  /**
   * 获取权限状态摘要
   * @param {number} lessonId 课时ID
   * @returns {Promise<Object>} 权限状态摘要
   */
  async getPermissionSummary(lessonId) {
    try {
      const accessResult = await this.checkLessonAccess(lessonId)
      const progress = await this.getWatchProgress(lessonId)
      const qualityOptions = await this.getVideoQualityOptions(lessonId)

      return {
        access: accessResult,
        progress: progress,
        quality: qualityOptions,
        hasToken: this.playTokens.has(lessonId)
      }
    } catch (error) {
      console.error('获取权限状态摘要失败:', error)
      throw error
    }
  }
}

// 创建单例实例
const videoPermissionService = new VideoPermissionService()

export default videoPermissionService