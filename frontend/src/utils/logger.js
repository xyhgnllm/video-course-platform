/**
 * 前端日志系统
 */

// 日志级别
export const LogLevel = {
  DEBUG: 0,
  INFO: 1,
  WARN: 2,
  ERROR: 3,
  FATAL: 4
}

// 日志级别名称
const LogLevelNames = {
  [LogLevel.DEBUG]: 'DEBUG',
  [LogLevel.INFO]: 'INFO',
  [LogLevel.WARN]: 'WARN',
  [LogLevel.ERROR]: 'ERROR',
  [LogLevel.FATAL]: 'FATAL'
}

// 日志条目
class LogEntry {
  constructor(level, message, data = null, error = null) {
    this.id = this.generateId()
    this.level = level
    this.levelName = LogLevelNames[level]
    this.message = message
    this.data = data
    this.error = error
    this.timestamp = new Date().toISOString()
    this.url = window.location.href
    this.userAgent = navigator.userAgent
    this.userId = this.getCurrentUserId()
    this.sessionId = this.getSessionId()
    this.stack = error?.stack || new Error().stack
  }
  
  generateId() {
    return `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
  }
  
  getCurrentUserId() {
    try {
      return localStorage.getItem('userId') || 'anonymous'
    } catch {
      return 'anonymous'
    }
  }
  
  getSessionId() {
    try {
      let sessionId = sessionStorage.getItem('sessionId')
      if (!sessionId) {
        sessionId = `session-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
        sessionStorage.setItem('sessionId', sessionId)
      }
      return sessionId
    } catch {
      return 'unknown'
    }
  }
  
  toJSON() {
    return {
      id: this.id,
      level: this.level,
      levelName: this.levelName,
      message: this.message,
      data: this.data,
      error: this.error ? {
        name: this.error.name,
        message: this.error.message,
        stack: this.error.stack
      } : null,
      timestamp: this.timestamp,
      url: this.url,
      userAgent: this.userAgent,
      userId: this.userId,
      sessionId: this.sessionId,
      stack: this.stack
    }
  }
}

// 日志传输器接口
class LogTransporter {
  async send(entries) {
    throw new Error('send method must be implemented')
  }
}

// 控制台传输器
class ConsoleTransporter extends LogTransporter {
  constructor(options = {}) {
    super()
    this.colorize = options.colorize !== false
    this.showTimestamp = options.showTimestamp !== false
    this.showLevel = options.showLevel !== false
  }
  
  async send(entries) {
    entries.forEach(entry => {
      const parts = []
      
      if (this.showTimestamp) {
        parts.push(`[${new Date(entry.timestamp).toLocaleTimeString()}]`)
      }
      
      if (this.showLevel) {
        parts.push(`[${entry.levelName}]`)
      }
      
      parts.push(entry.message)
      
      const message = parts.join(' ')
      const consoleMethod = this.getConsoleMethod(entry.level)
      
      if (entry.data || entry.error) {
        consoleMethod(message, entry.data || entry.error)
      } else {
        consoleMethod(message)
      }
    })
  }
  
  getConsoleMethod(level) {
    switch (level) {
      case LogLevel.DEBUG:
        return console.debug
      case LogLevel.INFO:
        return console.info
      case LogLevel.WARN:
        return console.warn
      case LogLevel.ERROR:
      case LogLevel.FATAL:
        return console.error
      default:
        return console.log
    }
  }
}

// 本地存储传输器
class LocalStorageTransporter extends LogTransporter {
  constructor(options = {}) {
    super()
    this.key = options.key || 'app_logs'
    this.maxEntries = options.maxEntries || 1000
  }
  
  async send(entries) {
    try {
      const existingLogs = this.getLogs()
      const newLogs = [...existingLogs, ...entries.map(entry => entry.toJSON())]
      
      // 限制日志数量
      if (newLogs.length > this.maxEntries) {
        newLogs.splice(0, newLogs.length - this.maxEntries)
      }
      
      localStorage.setItem(this.key, JSON.stringify(newLogs))
    } catch (error) {
      console.error('Failed to save logs to localStorage:', error)
    }
  }
  
  getLogs() {
    try {
      const logs = localStorage.getItem(this.key)
      return logs ? JSON.parse(logs) : []
    } catch {
      return []
    }
  }
  
  clearLogs() {
    try {
      localStorage.removeItem(this.key)
    } catch (error) {
      console.error('Failed to clear logs from localStorage:', error)
    }
  }
}

// 远程传输器
class RemoteTransporter extends LogTransporter {
  constructor(options = {}) {
    super()
    this.endpoint = options.endpoint || '/api/logs'
    this.batchSize = options.batchSize || 10
    this.timeout = options.timeout || 5000
    this.headers = options.headers || {}
    this.retryAttempts = options.retryAttempts || 3
    this.retryDelay = options.retryDelay || 1000
  }
  
  async send(entries) {
    const batches = this.createBatches(entries)
    
    for (const batch of batches) {
      await this.sendBatch(batch)
    }
  }
  
  createBatches(entries) {
    const batches = []
    for (let i = 0; i < entries.length; i += this.batchSize) {
      batches.push(entries.slice(i, i + this.batchSize))
    }
    return batches
  }
  
  async sendBatch(entries) {
    const payload = {
      logs: entries.map(entry => entry.toJSON()),
      timestamp: new Date().toISOString(),
      source: 'frontend'
    }
    
    let lastError
    for (let attempt = 0; attempt < this.retryAttempts; attempt++) {
      try {
        const response = await fetch(this.endpoint, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            ...this.headers
          },
          body: JSON.stringify(payload),
          signal: AbortSignal.timeout(this.timeout)
        })
        
        if (!response.ok) {
          throw new Error(`HTTP ${response.status}: ${response.statusText}`)
        }
        
        return // 成功发送
      } catch (error) {
        lastError = error
        
        if (attempt < this.retryAttempts - 1) {
          await this.delay(this.retryDelay * Math.pow(2, attempt))
        }
      }
    }
    
    console.error('Failed to send logs to remote endpoint:', lastError)
  }
  
  delay(ms) {
    return new Promise(resolve => setTimeout(resolve, ms))
  }
}

// 主日志器类
class Logger {
  constructor(options = {}) {
    this.level = options.level || LogLevel.INFO
    this.transporters = options.transporters || [new ConsoleTransporter()]
    this.buffer = []
    this.bufferSize = options.bufferSize || 100
    this.flushInterval = options.flushInterval || 5000
    this.autoFlush = options.autoFlush !== false
    
    if (this.autoFlush) {
      this.startAutoFlush()
    }
    
    // 页面卸载时刷新日志
    window.addEventListener('beforeunload', () => {
      this.flush()
    })
  }
  
  // 设置日志级别
  setLevel(level) {
    this.level = level
  }
  
  // 添加传输器
  addTransporter(transporter) {
    this.transporters.push(transporter)
  }
  
  // 移除传输器
  removeTransporter(transporter) {
    const index = this.transporters.indexOf(transporter)
    if (index > -1) {
      this.transporters.splice(index, 1)
    }
  }
  
  // 记录日志
  log(level, message, data = null, error = null) {
    if (level < this.level) {
      return
    }
    
    const entry = new LogEntry(level, message, data, error)
    this.buffer.push(entry)
    
    // 如果缓冲区满了或者是错误/致命级别，立即刷新
    if (this.buffer.length >= this.bufferSize || level >= LogLevel.ERROR) {
      this.flush()
    }
  }
  
  // 调试日志
  debug(message, data = null) {
    this.log(LogLevel.DEBUG, message, data)
  }
  
  // 信息日志
  info(message, data = null) {
    this.log(LogLevel.INFO, message, data)
  }
  
  // 警告日志
  warn(message, data = null) {
    this.log(LogLevel.WARN, message, data)
  }
  
  // 错误日志
  error(message, error = null, data = null) {
    this.log(LogLevel.ERROR, message, data, error)
  }
  
  // 致命错误日志
  fatal(message, error = null, data = null) {
    this.log(LogLevel.FATAL, message, data, error)
  }
  
  // 刷新缓冲区
  async flush() {
    if (this.buffer.length === 0) {
      return
    }
    
    const entries = [...this.buffer]
    this.buffer = []
    
    // 并行发送到所有传输器
    const promises = this.transporters.map(transporter => 
      transporter.send(entries).catch(error => {
        console.error('Transporter failed:', error)
      })
    )
    
    await Promise.allSettled(promises)
  }
  
  // 开始自动刷新
  startAutoFlush() {
    setInterval(() => {
      this.flush()
    }, this.flushInterval)
  }
  
  // 创建子日志器
  child(context = {}) {
    return new ChildLogger(this, context)
  }
}

// 子日志器
class ChildLogger {
  constructor(parent, context) {
    this.parent = parent
    this.context = context
  }
  
  log(level, message, data = null, error = null) {
    const mergedData = { ...this.context, ...data }
    this.parent.log(level, message, mergedData, error)
  }
  
  debug(message, data = null) {
    this.log(LogLevel.DEBUG, message, data)
  }
  
  info(message, data = null) {
    this.log(LogLevel.INFO, message, data)
  }
  
  warn(message, data = null) {
    this.log(LogLevel.WARN, message, data)
  }
  
  error(message, error = null, data = null) {
    this.log(LogLevel.ERROR, message, data, error)
  }
  
  fatal(message, error = null, data = null) {
    this.log(LogLevel.FATAL, message, data, error)
  }
  
  child(context = {}) {
    return new ChildLogger(this.parent, { ...this.context, ...context })
  }
}

// 性能日志器
class PerformanceLogger {
  constructor(logger) {
    this.logger = logger
    this.marks = new Map()
  }
  
  // 开始计时
  start(name) {
    const startTime = performance.now()
    this.marks.set(name, startTime)
    this.logger.debug(`Performance mark started: ${name}`)
  }
  
  // 结束计时
  end(name, data = {}) {
    const endTime = performance.now()
    const startTime = this.marks.get(name)
    
    if (startTime === undefined) {
      this.logger.warn(`Performance mark not found: ${name}`)
      return
    }
    
    const duration = endTime - startTime
    this.marks.delete(name)
    
    this.logger.info(`Performance: ${name}`, {
      duration: `${duration.toFixed(2)}ms`,
      startTime,
      endTime,
      ...data
    })
    
    return duration
  }
  
  // 测量函数执行时间
  async measure(name, fn) {
    this.start(name)
    try {
      const result = await fn()
      this.end(name, { success: true })
      return result
    } catch (error) {
      this.end(name, { success: false, error: error.message })
      throw error
    }
  }
}

// 用户行为日志器
class UserActionLogger {
  constructor(logger) {
    this.logger = logger.child({ category: 'user_action' })
  }
  
  // 记录页面访问
  pageView(path, title = null) {
    this.logger.info('Page view', {
      action: 'page_view',
      path,
      title: title || document.title,
      referrer: document.referrer
    })
  }
  
  // 记录点击事件
  click(element, data = {}) {
    this.logger.info('Click event', {
      action: 'click',
      element: this.getElementInfo(element),
      ...data
    })
  }
  
  // 记录表单提交
  formSubmit(formName, data = {}) {
    this.logger.info('Form submit', {
      action: 'form_submit',
      form: formName,
      ...data
    })
  }
  
  // 记录搜索
  search(query, results = null) {
    this.logger.info('Search', {
      action: 'search',
      query,
      results: results?.length || null
    })
  }
  
  // 记录视频播放
  videoPlay(videoId, title = null) {
    this.logger.info('Video play', {
      action: 'video_play',
      videoId,
      title
    })
  }
  
  // 记录视频暂停
  videoPause(videoId, currentTime = null) {
    this.logger.info('Video pause', {
      action: 'video_pause',
      videoId,
      currentTime
    })
  }
  
  // 记录下载
  download(fileName, fileType = null) {
    this.logger.info('Download', {
      action: 'download',
      fileName,
      fileType
    })
  }
  
  // 获取元素信息
  getElementInfo(element) {
    if (!element) return null
    
    return {
      tagName: element.tagName,
      id: element.id || null,
      className: element.className || null,
      textContent: element.textContent?.substring(0, 100) || null
    }
  }
}

// 创建默认日志器实例
const defaultLogger = new Logger({
  level: process.env.NODE_ENV === 'development' ? LogLevel.DEBUG : LogLevel.INFO,
  transporters: [
    new ConsoleTransporter(),
    new LocalStorageTransporter(),
    // 生产环境可以添加远程传输器
    // new RemoteTransporter({ endpoint: '/api/logs' })
  ]
})

// 创建性能日志器
const performanceLogger = new PerformanceLogger(defaultLogger)

// 创建用户行为日志器
const userActionLogger = new UserActionLogger(defaultLogger)

// 导出
export {
  Logger,
  LogLevel,
  LogEntry,
  ConsoleTransporter,
  LocalStorageTransporter,
  RemoteTransporter,
  PerformanceLogger,
  UserActionLogger,
  defaultLogger as logger,
  performanceLogger,
  userActionLogger
}

// 默认导出
export default defaultLogger

// 便捷方法
export const debug = (message, data) => defaultLogger.debug(message, data)
export const info = (message, data) => defaultLogger.info(message, data)
export const warn = (message, data) => defaultLogger.warn(message, data)
export const error = (message, err, data) => defaultLogger.error(message, err, data)
export const fatal = (message, err, data) => defaultLogger.fatal(message, err, data)

// 性能测量便捷方法
export const measurePerformance = (name, fn) => performanceLogger.measure(name, fn)

// 用户行为记录便捷方法
export const logPageView = (path, title) => userActionLogger.pageView(path, title)
export const logClick = (element, data) => userActionLogger.click(element, data)
export const logFormSubmit = (formName, data) => userActionLogger.formSubmit(formName, data)
export const logSearch = (query, results) => userActionLogger.search(query, results)
export const logVideoPlay = (videoId, title) => userActionLogger.videoPlay(videoId, title)
export const logVideoPause = (videoId, currentTime) => userActionLogger.videoPause(videoId, currentTime)