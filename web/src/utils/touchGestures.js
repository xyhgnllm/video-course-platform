/**
 * 移动端触摸手势工具类
 */

export class TouchGestureHandler {
  constructor(element, options = {}) {
    this.element = element
    this.options = {
      threshold: 10, // 最小滑动距离
      velocity: 0.3, // 最小滑动速度
      preventScroll: false, // 是否阻止默认滚动
      ...options
    }
    
    this.startX = 0
    this.startY = 0
    this.startTime = 0
    this.endX = 0
    this.endY = 0
    this.endTime = 0
    this.isMoving = false
    
    this.callbacks = {
      tap: [],
      doubleTap: [],
      longPress: [],
      swipeLeft: [],
      swipeRight: [],
      swipeUp: [],
      swipeDown: [],
      pinchStart: [],
      pinchMove: [],
      pinchEnd: []
    }
    
    this.lastTapTime = 0
    this.longPressTimer = null
    this.isLongPress = false
    
    // 多点触控相关
    this.initialDistance = 0
    this.currentScale = 1
    this.isPinching = false
    
    this.bindEvents()
  }
  
  bindEvents() {
    this.element.addEventListener('touchstart', this.handleTouchStart.bind(this), { passive: false })
    this.element.addEventListener('touchmove', this.handleTouchMove.bind(this), { passive: false })
    this.element.addEventListener('touchend', this.handleTouchEnd.bind(this), { passive: false })
    this.element.addEventListener('touchcancel', this.handleTouchCancel.bind(this), { passive: false })
  }
  
  unbindEvents() {
    this.element.removeEventListener('touchstart', this.handleTouchStart)
    this.element.removeEventListener('touchmove', this.handleTouchMove)
    this.element.removeEventListener('touchend', this.handleTouchEnd)
    this.element.removeEventListener('touchcancel', this.handleTouchCancel)
  }
  
  handleTouchStart(event) {
    const touches = event.touches
    
    if (touches.length === 1) {
      // 单点触控
      const touch = touches[0]
      this.startX = touch.clientX
      this.startY = touch.clientY
      this.startTime = Date.now()
      this.isMoving = false
      this.isLongPress = false
      
      // 长按检测
      this.longPressTimer = setTimeout(() => {
        if (!this.isMoving) {
          this.isLongPress = true
          this.trigger('longPress', {
            x: this.startX,
            y: this.startY,
            target: event.target
          })
        }
      }, 500)
      
    } else if (touches.length === 2) {
      // 双点触控 - 缩放手势
      this.isPinching = true
      this.initialDistance = this.getDistance(touches[0], touches[1])
      this.currentScale = 1
      
      this.trigger('pinchStart', {
        distance: this.initialDistance,
        center: this.getCenter(touches[0], touches[1])
      })
    }
    
    if (this.options.preventScroll) {
      event.preventDefault()
    }
  }
  
  handleTouchMove(event) {
    const touches = event.touches
    
    if (touches.length === 1 && !this.isPinching) {
      // 单点滑动
      const touch = touches[0]
      this.endX = touch.clientX
      this.endY = touch.clientY
      
      const deltaX = Math.abs(this.endX - this.startX)
      const deltaY = Math.abs(this.endY - this.startY)
      
      if (deltaX > this.options.threshold || deltaY > this.options.threshold) {
        this.isMoving = true
        this.clearLongPressTimer()
      }
      
    } else if (touches.length === 2 && this.isPinching) {
      // 双点缩放
      const currentDistance = this.getDistance(touches[0], touches[1])
      const scale = currentDistance / this.initialDistance
      
      this.trigger('pinchMove', {
        scale: scale,
        distance: currentDistance,
        center: this.getCenter(touches[0], touches[1])
      })
    }
    
    if (this.options.preventScroll && this.isMoving) {
      event.preventDefault()
    }
  }
  
  handleTouchEnd(event) {
    this.clearLongPressTimer()
    
    if (this.isPinching) {
      this.isPinching = false
      this.trigger('pinchEnd', {
        scale: this.currentScale
      })
      return
    }
    
    if (!this.isMoving && !this.isLongPress) {
      // 点击事件
      const currentTime = Date.now()
      const timeDiff = currentTime - this.lastTapTime
      
      if (timeDiff < 300) {
        // 双击
        this.trigger('doubleTap', {
          x: this.startX,
          y: this.startY,
          target: event.target
        })
      } else {
        // 单击
        this.trigger('tap', {
          x: this.startX,
          y: this.startY,
          target: event.target
        })
      }
      
      this.lastTapTime = currentTime
      
    } else if (this.isMoving) {
      // 滑动事件
      this.endTime = Date.now()
      this.handleSwipe()
    }
    
    this.reset()
  }
  
  handleTouchCancel(event) {
    this.clearLongPressTimer()
    this.reset()
  }
  
  handleSwipe() {
    const deltaX = this.endX - this.startX
    const deltaY = this.endY - this.startY
    const deltaTime = this.endTime - this.startTime
    const velocity = Math.sqrt(deltaX * deltaX + deltaY * deltaY) / deltaTime
    
    if (velocity < this.options.velocity) {
      return
    }
    
    const absDeltaX = Math.abs(deltaX)
    const absDeltaY = Math.abs(deltaY)
    
    if (absDeltaX > absDeltaY) {
      // 水平滑动
      if (deltaX > 0) {
        this.trigger('swipeRight', {
          distance: absDeltaX,
          velocity: velocity,
          duration: deltaTime
        })
      } else {
        this.trigger('swipeLeft', {
          distance: absDeltaX,
          velocity: velocity,
          duration: deltaTime
        })
      }
    } else {
      // 垂直滑动
      if (deltaY > 0) {
        this.trigger('swipeDown', {
          distance: absDeltaY,
          velocity: velocity,
          duration: deltaTime
        })
      } else {
        this.trigger('swipeUp', {
          distance: absDeltaY,
          velocity: velocity,
          duration: deltaTime
        })
      }
    }
  }
  
  getDistance(touch1, touch2) {
    const deltaX = touch1.clientX - touch2.clientX
    const deltaY = touch1.clientY - touch2.clientY
    return Math.sqrt(deltaX * deltaX + deltaY * deltaY)
  }
  
  getCenter(touch1, touch2) {
    return {
      x: (touch1.clientX + touch2.clientX) / 2,
      y: (touch1.clientY + touch2.clientY) / 2
    }
  }
  
  clearLongPressTimer() {
    if (this.longPressTimer) {
      clearTimeout(this.longPressTimer)
      this.longPressTimer = null
    }
  }
  
  reset() {
    this.startX = 0
    this.startY = 0
    this.endX = 0
    this.endY = 0
    this.startTime = 0
    this.endTime = 0
    this.isMoving = false
    this.isLongPress = false
  }
  
  on(event, callback) {
    if (this.callbacks[event]) {
      this.callbacks[event].push(callback)
    }
  }
  
  off(event, callback) {
    if (this.callbacks[event]) {
      const index = this.callbacks[event].indexOf(callback)
      if (index > -1) {
        this.callbacks[event].splice(index, 1)
      }
    }
  }
  
  trigger(event, data) {
    if (this.callbacks[event]) {
      this.callbacks[event].forEach(callback => {
        callback(data)
      })
    }
  }
  
  destroy() {
    this.unbindEvents()
    this.clearLongPressTimer()
    this.callbacks = {}
  }
}

/**
 * 滑动轮播手势处理
 */
export class SwipeCarousel {
  constructor(container, options = {}) {
    this.container = container
    this.options = {
      threshold: 50, // 最小滑动距离
      resistance: 0.3, // 边界阻力
      snapBack: true, // 是否回弹
      ...options
    }
    
    this.currentIndex = 0
    this.itemCount = 0
    this.itemWidth = 0
    this.startX = 0
    this.currentX = 0
    this.isDragging = false
    
    this.gestureHandler = new TouchGestureHandler(container, {
      preventScroll: true
    })
    
    this.bindGestures()
    this.updateDimensions()
  }
  
  bindGestures() {
    this.gestureHandler.on('touchstart', (data) => {
      this.startX = data.x
      this.currentX = data.x
      this.isDragging = true
      this.container.style.transition = 'none'
    })
    
    this.gestureHandler.on('touchmove', (data) => {
      if (!this.isDragging) return
      
      const deltaX = data.x - this.startX
      let newX = -this.currentIndex * this.itemWidth + deltaX
      
      // 边界处理
      if (newX > 0) {
        newX = newX * this.options.resistance
      } else if (newX < -(this.itemCount - 1) * this.itemWidth) {
        const maxX = -(this.itemCount - 1) * this.itemWidth
        newX = maxX + (newX - maxX) * this.options.resistance
      }
      
      this.container.style.transform = `translateX(${newX}px)`
      this.currentX = data.x
    })
    
    this.gestureHandler.on('touchend', () => {
      if (!this.isDragging) return
      
      const deltaX = this.currentX - this.startX
      const threshold = this.options.threshold
      
      if (Math.abs(deltaX) > threshold) {
        if (deltaX > 0 && this.currentIndex > 0) {
          this.currentIndex--
        } else if (deltaX < 0 && this.currentIndex < this.itemCount - 1) {
          this.currentIndex++
        }
      }
      
      this.snapToIndex(this.currentIndex)
      this.isDragging = false
    })
  }
  
  updateDimensions() {
    this.itemWidth = this.container.offsetWidth
    this.itemCount = this.container.children.length
  }
  
  snapToIndex(index) {
    this.currentIndex = Math.max(0, Math.min(index, this.itemCount - 1))
    this.container.style.transition = 'transform 0.3s ease-out'
    this.container.style.transform = `translateX(${-this.currentIndex * this.itemWidth}px)`
  }
  
  goTo(index) {
    this.snapToIndex(index)
  }
  
  next() {
    this.goTo(this.currentIndex + 1)
  }
  
  prev() {
    this.goTo(this.currentIndex - 1)
  }
  
  destroy() {
    this.gestureHandler.destroy()
  }
}

/**
 * 下拉刷新手势处理
 */
export class PullToRefresh {
  constructor(container, options = {}) {
    this.container = container
    this.options = {
      threshold: 60, // 触发刷新的距离
      maxDistance: 120, // 最大拉动距离
      resistance: 0.5, // 拉动阻力
      ...options
    }
    
    this.startY = 0
    this.currentY = 0
    this.isPulling = false
    this.isRefreshing = false
    this.pullDistance = 0
    
    this.refreshElement = this.createRefreshElement()
    this.container.insertBefore(this.refreshElement, this.container.firstChild)
    
    this.gestureHandler = new TouchGestureHandler(container)
    this.bindGestures()
  }
  
  createRefreshElement() {
    const element = document.createElement('div')
    element.className = 'pull-refresh-indicator'
    element.innerHTML = `
      <div class="refresh-spinner"></div>
      <div class="refresh-text">下拉刷新</div>
    `
    element.style.cssText = `
      position: absolute;
      top: -60px;
      left: 0;
      right: 0;
      height: 60px;
      display: flex;
      align-items: center;
      justify-content: center;
      background: #f8f9fa;
      transition: transform 0.2s ease;
    `
    return element
  }
  
  bindGestures() {
    this.gestureHandler.on('touchstart', (data) => {
      if (this.container.scrollTop === 0) {
        this.startY = data.y
        this.isPulling = true
      }
    })
    
    this.gestureHandler.on('touchmove', (data) => {
      if (!this.isPulling || this.isRefreshing) return
      
      const deltaY = data.y - this.startY
      if (deltaY > 0) {
        this.pullDistance = Math.min(deltaY * this.options.resistance, this.options.maxDistance)
        this.updateRefreshIndicator()
        
        if (deltaY > 10) {
          event.preventDefault()
        }
      }
    })
    
    this.gestureHandler.on('touchend', () => {
      if (!this.isPulling) return
      
      if (this.pullDistance >= this.options.threshold && !this.isRefreshing) {
        this.triggerRefresh()
      } else {
        this.resetPull()
      }
      
      this.isPulling = false
    })
  }
  
  updateRefreshIndicator() {
    const progress = Math.min(this.pullDistance / this.options.threshold, 1)
    const translateY = this.pullDistance - 60
    
    this.refreshElement.style.transform = `translateY(${translateY}px)`
    
    if (progress >= 1) {
      this.refreshElement.querySelector('.refresh-text').textContent = '释放刷新'
    } else {
      this.refreshElement.querySelector('.refresh-text').textContent = '下拉刷新'
    }
  }
  
  triggerRefresh() {
    this.isRefreshing = true
    this.refreshElement.style.transform = 'translateY(0)'
    this.refreshElement.querySelector('.refresh-text').textContent = '正在刷新...'
    this.refreshElement.querySelector('.refresh-spinner').style.animation = 'spin 1s linear infinite'
    
    // 触发刷新回调
    if (this.options.onRefresh) {
      this.options.onRefresh(() => {
        this.finishRefresh()
      })
    }
  }
  
  finishRefresh() {
    this.isRefreshing = false
    this.resetPull()
    this.refreshElement.querySelector('.refresh-spinner').style.animation = 'none'
  }
  
  resetPull() {
    this.pullDistance = 0
    this.refreshElement.style.transform = 'translateY(-60px)'
    this.refreshElement.querySelector('.refresh-text').textContent = '下拉刷新'
  }
  
  destroy() {
    this.gestureHandler.destroy()
    if (this.refreshElement.parentNode) {
      this.refreshElement.parentNode.removeChild(this.refreshElement)
    }
  }
}

/**
 * 移动端适配工具函数
 */
export const mobileUtils = {
  // 检测是否为移动设备
  isMobile() {
    return /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(navigator.userAgent)
  },
  
  // 检测是否为iOS设备
  isIOS() {
    return /iPad|iPhone|iPod/.test(navigator.userAgent)
  },
  
  // 检测是否为Android设备
  isAndroid() {
    return /Android/.test(navigator.userAgent)
  },
  
  // 获取设备像素比
  getPixelRatio() {
    return window.devicePixelRatio || 1
  },
  
  // 获取视口尺寸
  getViewportSize() {
    return {
      width: window.innerWidth,
      height: window.innerHeight
    }
  },
  
  // 禁用页面滚动
  disableScroll() {
    document.body.style.overflow = 'hidden'
    document.body.style.position = 'fixed'
    document.body.style.width = '100%'
  },
  
  // 启用页面滚动
  enableScroll() {
    document.body.style.overflow = ''
    document.body.style.position = ''
    document.body.style.width = ''
  },
  
  // 防抖函数
  debounce(func, wait) {
    let timeout
    return function executedFunction(...args) {
      const later = () => {
        clearTimeout(timeout)
        func(...args)
      }
      clearTimeout(timeout)
      timeout = setTimeout(later, wait)
    }
  },
  
  // 节流函数
  throttle(func, limit) {
    let inThrottle
    return function(...args) {
      if (!inThrottle) {
        func.apply(this, args)
        inThrottle = true
        setTimeout(() => inThrottle = false, limit)
      }
    }
  },
  
  // 安全区域适配
  getSafeAreaInsets() {
    const style = getComputedStyle(document.documentElement)
    return {
      top: parseInt(style.getPropertyValue('--sat') || '0'),
      right: parseInt(style.getPropertyValue('--sar') || '0'),
      bottom: parseInt(style.getPropertyValue('--sab') || '0'),
      left: parseInt(style.getPropertyValue('--sal') || '0')
    }
  }
}