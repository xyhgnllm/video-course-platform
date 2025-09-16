/**
 * 前端错误处理工具
 */

// 错误类型定义
export const ErrorTypes = {
  NETWORK_ERROR: 'NETWORK_ERROR',
  VALIDATION_ERROR: 'VALIDATION_ERROR',
  AUTHENTICATION_ERROR: 'AUTHENTICATION_ERROR',
  AUTHORIZATION_ERROR: 'AUTHORIZATION_ERROR',
  NOT_FOUND_ERROR: 'NOT_FOUND_ERROR',
  SERVER_ERROR: 'SERVER_ERROR',
  BUSINESS_ERROR: 'BUSINESS_ERROR',
  UNKNOWN_ERROR: 'UNKNOWN_ERROR'
}

// 错误消息映射
const ErrorMessages = {
  [ErrorTypes.NETWORK_ERROR]: '网络连接失败，请检查网络设置',
  [ErrorTypes.VALIDATION_ERROR]: '输入数据格式不正确',
  [ErrorTypes.AUTHENTICATION_ERROR]: '登录已过期，请重新登录',
  [ErrorTypes.AUTHORIZATION_ERROR]: '您没有权限执行此操作',
  [ErrorTypes.NOT_FOUND_ERROR]: '请求的资源不存在',
  [ErrorTypes.SERVER_ERROR]: '服务器内部错误，请稍后重试',
  [ErrorTypes.BUSINESS_ERROR]: '操作失败',
  [ErrorTypes.UNKNOWN_ERROR]: '未知错误，请联系技术支持'
}

// 应用错误类
export class AppError extends Error {
  constructor(type, message, details = null, originalError = null) {
    super(message || ErrorMessages[type] || ErrorMessages[ErrorTypes.UNKNOWN_ERROR])
    this.name = 'AppError'
    this.type = type
    this.details = details
    this.originalError = originalError
    this.timestamp = new Date().toISOString()
    
    // 保持错误堆栈
    if (Error.captureStackTrace) {
      Error.captureStackTrace(this, AppError)
    }
  }
  
  // 转换为用户友好的消息
  toUserMessage() {
    if (this.type === ErrorTypes.VALIDATION_ERROR && this.details) {
      return this.formatValidationErrors(this.details)
    }
    return this.message
  }
  
  // 格式化验证错误
  formatValidationErrors(details) {
    if (typeof details === 'object' && details !== null) {
      const errors = []
      for (const [field, message] of Object.entries(details)) {
        errors.push(`${this.getFieldDisplayName(field)}: ${message}`)
      }
      return errors.join('\n')
    }
    return this.message
  }
  
  // 获取字段显示名称
  getFieldDisplayName(field) {
    const fieldNames = {
      email: '邮箱',
      password: '密码',
      name: '姓名',
      phone: '手机号',
      title: '标题',
      content: '内容',
      // 添加更多字段映射
    }
    return fieldNames[field] || field
  }
}

// HTTP错误处理器
export class HttpErrorHandler {
  constructor(router = null, store = null) {
    this.router = router
    this.store = store
    this.retryCount = new Map() // 重试计数
    this.maxRetries = 3
  }
  
  // 处理HTTP响应错误
  handleResponse(error) {
    if (!error.response) {
      return this.handleNetworkError(error)
    }
    
    const { status, data } = error.response
    const requestId = data?.request_id || 'unknown'
    
    // 记录错误日志
    this.logError(error, requestId)
    
    switch (status) {
      case 400:
        return this.handleBadRequest(data)
      case 401:
        return this.handleUnauthorized(data)
      case 403:
        return this.handleForbidden(data)
      case 404:
        return this.handleNotFound(data)
      case 422:
        return this.handleValidationError(data)
      case 429:
        return this.handleTooManyRequests(data)
      case 500:
      case 502:
      case 503:
      case 504:
        return this.handleServerError(data, status)
      default:
        return this.handleUnknownError(data, status)
    }
  }
  
  // 处理网络错误
  handleNetworkError(error) {
    if (error.code === 'ECONNABORTED') {
      return new AppError(
        ErrorTypes.NETWORK_ERROR,
        '请求超时，请检查网络连接',
        null,
        error
      )
    }
    
    return new AppError(
      ErrorTypes.NETWORK_ERROR,
      '网络连接失败，请检查网络设置',
      null,
      error
    )
  }
  
  // 处理400错误
  handleBadRequest(data) {
    return new AppError(
      ErrorTypes.BUSINESS_ERROR,
      data?.message || '请求参数错误',
      data?.details,
      null
    )
  }
  
  // 处理401错误
  handleUnauthorized(data) {
    // 清除用户认证信息
    if (this.store) {
      this.store.dispatch('auth/logout')
    }
    
    // 重定向到登录页
    if (this.router && this.router.currentRoute.value.name !== 'login') {
      this.router.push({
        name: 'login',
        query: { redirect: this.router.currentRoute.value.fullPath }
      })
    }
    
    return new AppError(
      ErrorTypes.AUTHENTICATION_ERROR,
      data?.message || '登录已过期，请重新登录',
      data?.details,
      null
    )
  }
  
  // 处理403错误
  handleForbidden(data) {
    return new AppError(
      ErrorTypes.AUTHORIZATION_ERROR,
      data?.message || '您没有权限执行此操作',
      data?.details,
      null
    )
  }
  
  // 处理404错误
  handleNotFound(data) {
    return new AppError(
      ErrorTypes.NOT_FOUND_ERROR,
      data?.message || '请求的资源不存在',
      data?.details,
      null
    )
  }
  
  // 处理422验证错误
  handleValidationError(data) {
    return new AppError(
      ErrorTypes.VALIDATION_ERROR,
      data?.message || '数据验证失败',
      data?.details,
      null
    )
  }
  
  // 处理429限流错误
  handleTooManyRequests(data) {
    return new AppError(
      ErrorTypes.NETWORK_ERROR,
      data?.message || '请求过于频繁，请稍后重试',
      data?.details,
      null
    )
  }
  
  // 处理服务器错误
  handleServerError(data, status) {
    const requestUrl = data?.request_url || 'unknown'
    
    // 检查是否可以重试
    if (this.canRetry(requestUrl)) {
      return new AppError(
        ErrorTypes.SERVER_ERROR,
        '服务器暂时不可用，正在重试...',
        { retryable: true, status },
        null
      )
    }
    
    return new AppError(
      ErrorTypes.SERVER_ERROR,
      data?.message || '服务器内部错误，请稍后重试',
      data?.details,
      null
    )
  }
  
  // 处理未知错误
  handleUnknownError(data, status) {
    return new AppError(
      ErrorTypes.UNKNOWN_ERROR,
      data?.message || `未知错误 (${status})`,
      data?.details,
      null
    )
  }
  
  // 检查是否可以重试
  canRetry(requestUrl) {
    const count = this.retryCount.get(requestUrl) || 0
    if (count < this.maxRetries) {
      this.retryCount.set(requestUrl, count + 1)
      return true
    }
    return false
  }
  
  // 重置重试计数
  resetRetryCount(requestUrl) {
    this.retryCount.delete(requestUrl)
  }
  
  // 记录错误日志
  logError(error, requestId) {
    const errorInfo = {
      timestamp: new Date().toISOString(),
      requestId,
      url: error.config?.url,
      method: error.config?.method,
      status: error.response?.status,
      message: error.message,
      userAgent: navigator.userAgent,
      userId: this.store?.state?.auth?.user?.id
    }
    
    // 发送到日志服务或本地存储
    console.error('HTTP Error:', errorInfo)
    
    // 可以发送到远程日志服务
    this.sendToLogService(errorInfo)
  }
  
  // 发送到日志服务
  async sendToLogService(errorInfo) {
    try {
      // 这里可以发送到远程日志服务
      // await logService.sendError(errorInfo)
    } catch (err) {
      console.error('Failed to send error to log service:', err)
    }
  }
}

// 全局错误处理器
export class GlobalErrorHandler {
  constructor() {
    this.errorQueue = []
    this.isProcessing = false
    this.maxQueueSize = 100
    
    // 监听未捕获的Promise错误
    window.addEventListener('unhandledrejection', this.handleUnhandledRejection.bind(this))
    
    // 监听JavaScript错误
    window.addEventListener('error', this.handleJavaScriptError.bind(this))
    
    // 监听Vue错误（如果使用Vue）
    this.setupVueErrorHandler()
  }
  
  // 处理未捕获的Promise错误
  handleUnhandledRejection(event) {
    const error = new AppError(
      ErrorTypes.UNKNOWN_ERROR,
      '未处理的Promise错误',
      {
        reason: event.reason,
        promise: event.promise
      },
      event.reason
    )
    
    this.addToQueue(error)
    event.preventDefault() // 阻止默认的错误处理
  }
  
  // 处理JavaScript错误
  handleJavaScriptError(event) {
    const error = new AppError(
      ErrorTypes.UNKNOWN_ERROR,
      'JavaScript运行时错误',
      {
        message: event.message,
        filename: event.filename,
        lineno: event.lineno,
        colno: event.colno,
        stack: event.error?.stack
      },
      event.error
    )
    
    this.addToQueue(error)
  }
  
  // 设置Vue错误处理器
  setupVueErrorHandler() {
    if (typeof window !== 'undefined' && window.Vue) {
      window.Vue.config.errorHandler = (err, vm, info) => {
        const error = new AppError(
          ErrorTypes.UNKNOWN_ERROR,
          'Vue组件错误',
          {
            componentInfo: info,
            componentName: vm?.$options?.name || 'Unknown',
            propsData: vm?.$options?.propsData
          },
          err
        )
        
        this.addToQueue(error)
      }
    }
  }
  
  // 添加错误到队列
  addToQueue(error) {
    if (this.errorQueue.length >= this.maxQueueSize) {
      this.errorQueue.shift() // 移除最旧的错误
    }
    
    this.errorQueue.push({
      error,
      timestamp: Date.now()
    })
    
    this.processQueue()
  }
  
  // 处理错误队列
  async processQueue() {
    if (this.isProcessing || this.errorQueue.length === 0) {
      return
    }
    
    this.isProcessing = true
    
    try {
      while (this.errorQueue.length > 0) {
        const { error, timestamp } = this.errorQueue.shift()
        await this.processError(error, timestamp)
      }
    } finally {
      this.isProcessing = false
    }
  }
  
  // 处理单个错误
  async processError(error, timestamp) {
    try {
      // 记录错误
      console.error('Global Error:', {
        type: error.type,
        message: error.message,
        details: error.details,
        timestamp: new Date(timestamp).toISOString(),
        stack: error.stack
      })
      
      // 发送到错误监控服务
      await this.sendToErrorService(error, timestamp)
      
      // 显示用户友好的错误提示
      this.showUserNotification(error)
      
    } catch (err) {
      console.error('Failed to process error:', err)
    }
  }
  
  // 发送到错误监控服务
  async sendToErrorService(error, timestamp) {
    try {
      const errorData = {
        type: error.type,
        message: error.message,
        details: error.details,
        stack: error.stack,
        timestamp: new Date(timestamp).toISOString(),
        url: window.location.href,
        userAgent: navigator.userAgent,
        userId: this.getCurrentUserId()
      }
      
      // 这里可以发送到Sentry、Bugsnag等错误监控服务
      // await errorMonitoringService.captureError(errorData)
      
    } catch (err) {
      console.error('Failed to send error to monitoring service:', err)
    }
  }
  
  // 显示用户通知
  showUserNotification(error) {
    // 只对某些类型的错误显示用户通知
    const showToUser = [
      ErrorTypes.NETWORK_ERROR,
      ErrorTypes.SERVER_ERROR,
      ErrorTypes.AUTHENTICATION_ERROR
    ].includes(error.type)
    
    if (showToUser) {
      // 这里可以集成Toast组件或其他通知系统
      this.showToast(error.toUserMessage(), 'error')
    }
  }
  
  // 显示Toast消息
  showToast(message, type = 'error') {
    // 简单的Toast实现
    const toast = document.createElement('div')
    toast.className = `toast toast-${type}`
    toast.textContent = message
    toast.style.cssText = `
      position: fixed;
      top: 20px;
      right: 20px;
      background: ${type === 'error' ? '#f56565' : '#48bb78'};
      color: white;
      padding: 12px 24px;
      border-radius: 4px;
      z-index: 9999;
      max-width: 300px;
      word-wrap: break-word;
    `
    
    document.body.appendChild(toast)
    
    setTimeout(() => {
      if (document.body.contains(toast)) {
        document.body.removeChild(toast)
      }
    }, 5000)
  }
  
  // 获取当前用户ID
  getCurrentUserId() {
    try {
      // 这里根据实际的状态管理方式获取用户ID
      return localStorage.getItem('userId') || 'anonymous'
    } catch {
      return 'anonymous'
    }
  }
}

// 错误边界组件（Vue 3）
export const ErrorBoundary = {
  name: 'ErrorBoundary',
  data() {
    return {
      hasError: false,
      error: null
    }
  },
  errorCaptured(err, instance, info) {
    this.hasError = true
    this.error = new AppError(
      ErrorTypes.UNKNOWN_ERROR,
      '组件渲染错误',
      {
        componentInfo: info,
        componentName: instance?.$options?.name || 'Unknown'
      },
      err
    )
    
    // 记录错误
    console.error('Component Error Boundary:', this.error)
    
    return false // 阻止错误继续传播
  },
  render() {
    if (this.hasError) {
      return this.$slots.fallback?.() || h('div', {
        class: 'error-boundary',
        style: {
          padding: '20px',
          border: '1px solid #f56565',
          borderRadius: '4px',
          backgroundColor: '#fed7d7',
          color: '#c53030'
        }
      }, [
        h('h3', '出现了一些问题'),
        h('p', this.error?.message || '组件加载失败'),
        h('button', {
          onClick: () => {
            this.hasError = false
            this.error = null
          },
          style: {
            marginTop: '10px',
            padding: '8px 16px',
            backgroundColor: '#c53030',
            color: 'white',
            border: 'none',
            borderRadius: '4px',
            cursor: 'pointer'
          }
        }, '重试')
      ])
    }
    
    return this.$slots.default?.()
  }
}

// 导出工具函数
export function createErrorHandler(router, store) {
  return new HttpErrorHandler(router, store)
}

export function initGlobalErrorHandler() {
  return new GlobalErrorHandler()
}

// 错误重试装饰器
export function withRetry(fn, maxRetries = 3, delay = 1000) {
  return async function(...args) {
    let lastError
    
    for (let i = 0; i <= maxRetries; i++) {
      try {
        return await fn.apply(this, args)
      } catch (error) {
        lastError = error
        
        if (i === maxRetries) {
          throw error
        }
        
        // 指数退避延迟
        const retryDelay = delay * Math.pow(2, i)
        await new Promise(resolve => setTimeout(resolve, retryDelay))
      }
    }
    
    throw lastError
  }
}