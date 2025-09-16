<template>
  <div class="mobile-test-page">
    <MobileNavigation />
    
    <div class="test-content">
      <div class="container">
        <h1>移动端适配测试</h1>
        
        <!-- 响应式网格测试 -->
        <section class="test-section">
          <h2>响应式网格</h2>
          <div class="row">
            <div class="col-12 col-md-6 col-lg-4">
              <div class="test-card">
                <h3>卡片 1</h3>
                <p>这是一个测试卡片，用于验证响应式布局。</p>
              </div>
            </div>
            <div class="col-12 col-md-6 col-lg-4">
              <div class="test-card">
                <h3>卡片 2</h3>
                <p>这是一个测试卡片，用于验证响应式布局。</p>
              </div>
            </div>
            <div class="col-12 col-md-6 col-lg-4">
              <div class="test-card">
                <h3>卡片 3</h3>
                <p>这是一个测试卡片，用于验证响应式布局。</p>
              </div>
            </div>
          </div>
        </section>
        
        <!-- 触摸手势测试 -->
        <section class="test-section">
          <h2>触摸手势测试</h2>
          <div 
            ref="gestureArea"
            class="gesture-test-area"
            @touchstart="onTouchStart"
            @touchmove="onTouchMove"
            @touchend="onTouchEnd"
          >
            <p>在这里测试触摸手势</p>
            <div class="gesture-info">
              <div>手势类型: {{ gestureType }}</div>
              <div>触摸点数: {{ touchCount }}</div>
              <div>移动距离: {{ moveDistance }}px</div>
            </div>
          </div>
        </section>
        
        <!-- 表单测试 -->
        <section class="test-section">
          <h2>移动端表单</h2>
          <form class="mobile-form" @submit.prevent="handleSubmit">
            <div class="form-group">
              <label class="form-label">姓名</label>
              <input 
                v-model="form.name"
                type="text" 
                class="form-input" 
                placeholder="请输入姓名"
              />
            </div>
            
            <div class="form-group">
              <label class="form-label">邮箱</label>
              <input 
                v-model="form.email"
                type="email" 
                class="form-input" 
                placeholder="请输入邮箱"
              />
            </div>
            
            <div class="form-group">
              <label class="form-label">手机号</label>
              <input 
                v-model="form.phone"
                type="tel" 
                class="form-input" 
                placeholder="请输入手机号"
              />
            </div>
            
            <div class="form-group">
              <label class="form-label">备注</label>
              <textarea 
                v-model="form.note"
                class="form-input" 
                rows="4"
                placeholder="请输入备注"
              ></textarea>
            </div>
            
            <button type="submit" class="btn btn-primary btn-block">
              提交表单
            </button>
          </form>
        </section>
        
        <!-- 设备信息 -->
        <section class="test-section">
          <h2>设备信息</h2>
          <div class="device-info">
            <div class="info-item">
              <span class="info-label">用户代理:</span>
              <span class="info-value">{{ deviceInfo.userAgent }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">屏幕尺寸:</span>
              <span class="info-value">{{ deviceInfo.screenSize }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">视口尺寸:</span>
              <span class="info-value">{{ deviceInfo.viewportSize }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">设备像素比:</span>
              <span class="info-value">{{ deviceInfo.pixelRatio }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">是否移动设备:</span>
              <span class="info-value">{{ deviceInfo.isMobile ? '是' : '否' }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">是否iOS:</span>
              <span class="info-value">{{ deviceInfo.isIOS ? '是' : '否' }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">是否Android:</span>
              <span class="info-value">{{ deviceInfo.isAndroid ? '是' : '否' }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">屏幕方向:</span>
              <span class="info-value">{{ deviceInfo.orientation }}</span>
            </div>
          </div>
        </section>
        
        <!-- Toast测试 -->
        <section class="test-section">
          <h2>Toast消息测试</h2>
          <div class="toast-buttons">
            <button class="btn btn-primary" @click="showToast('success', '操作成功！')">
              成功消息
            </button>
            <button class="btn btn-secondary" @click="showToast('error', '操作失败！')">
              错误消息
            </button>
            <button class="btn btn-secondary" @click="showToast('warning', '警告信息！')">
              警告消息
            </button>
            <button class="btn btn-secondary" @click="showToast('info', '提示信息！')">
              提示消息
            </button>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import MobileNavigation from '@/components/MobileNavigation.vue'

export default {
  name: 'MobileTest',
  components: {
    MobileNavigation
  },
  setup() {
    const gestureArea = ref(null)
    
    // 表单数据
    const form = reactive({
      name: '',
      email: '',
      phone: '',
      note: ''
    })
    
    // 手势数据
    const gestureType = ref('无')
    const touchCount = ref(0)
    const moveDistance = ref(0)
    const startX = ref(0)
    const startY = ref(0)
    
    // 设备信息
    const deviceInfo = reactive({
      userAgent: navigator.userAgent,
      screenSize: `${screen.width} x ${screen.height}`,
      viewportSize: `${window.innerWidth} x ${window.innerHeight}`,
      pixelRatio: window.devicePixelRatio || 1,
      isMobile: /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(navigator.userAgent),
      isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent),
      isAndroid: /Android/.test(navigator.userAgent),
      orientation: window.innerWidth > window.innerHeight ? '横屏' : '竖屏'
    })
    
    // 触摸事件处理
    const onTouchStart = (event) => {
      const touches = event.touches
      touchCount.value = touches.length
      
      if (touches.length === 1) {
        startX.value = touches[0].clientX
        startY.value = touches[0].clientY
        gestureType.value = '单点触摸'
      } else if (touches.length === 2) {
        gestureType.value = '双点触摸'
      }
    }
    
    const onTouchMove = (event) => {
      const touches = event.touches
      
      if (touches.length === 1) {
        const deltaX = touches[0].clientX - startX.value
        const deltaY = touches[0].clientY - startY.value
        moveDistance.value = Math.round(Math.sqrt(deltaX * deltaX + deltaY * deltaY))
        
        if (moveDistance.value > 10) {
          if (Math.abs(deltaX) > Math.abs(deltaY)) {
            gestureType.value = deltaX > 0 ? '向右滑动' : '向左滑动'
          } else {
            gestureType.value = deltaY > 0 ? '向下滑动' : '向上滑动'
          }
        }
      }
    }
    
    const onTouchEnd = () => {
      setTimeout(() => {
        gestureType.value = '无'
        touchCount.value = 0
        moveDistance.value = 0
      }, 1000)
    }
    
    // 表单提交
    const handleSubmit = () => {
      console.log('表单数据:', form)
      showToast('success', '表单提交成功！')
    }
    
    // Toast消息
    const showToast = (type, message) => {
      // 这里应该调用全局的toast方法
      console.log(`Toast [${type}]: ${message}`)
      
      // 简单的toast实现
      const toast = document.createElement('div')
      toast.className = `toast toast-${type}`
      toast.textContent = message
      toast.style.cssText = `
        position: fixed;
        top: 80px;
        left: 50%;
        transform: translateX(-50%);
        background: ${type === 'success' ? '#28a745' : type === 'error' ? '#dc3545' : type === 'warning' ? '#ffc107' : '#17a2b8'};
        color: white;
        padding: 12px 24px;
        border-radius: 4px;
        z-index: 9999;
        font-size: 14px;
      `
      
      document.body.appendChild(toast)
      
      setTimeout(() => {
        document.body.removeChild(toast)
      }, 3000)
    }
    
    // 更新设备信息
    const updateDeviceInfo = () => {
      deviceInfo.viewportSize = `${window.innerWidth} x ${window.innerHeight}`
      deviceInfo.orientation = window.innerWidth > window.innerHeight ? '横屏' : '竖屏'
    }
    
    onMounted(() => {
      window.addEventListener('resize', updateDeviceInfo)
      window.addEventListener('orientationchange', updateDeviceInfo)
    })
    
    onUnmounted(() => {
      window.removeEventListener('resize', updateDeviceInfo)
      window.removeEventListener('orientationchange', updateDeviceInfo)
    })
    
    return {
      gestureArea,
      form,
      gestureType,
      touchCount,
      moveDistance,
      deviceInfo,
      onTouchStart,
      onTouchMove,
      onTouchEnd,
      handleSubmit,
      showToast
    }
  }
}
</script>

<style scoped>
.mobile-test-page {
  padding-top: 56px; /* 为顶部导航留空间 */
  padding-bottom: 60px; /* 为底部导航留空间 */
  min-height: 100vh;
}

.test-content {
  padding: 20px 0;
}

.test-section {
  margin-bottom: 40px;
  background: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.test-section h2 {
  margin-bottom: 20px;
  color: #333;
  font-size: 18px;
  border-bottom: 2px solid #007bff;
  padding-bottom: 8px;
}

.test-card {
  background: #f8f9fa;
  padding: 16px;
  border-radius: 8px;
  margin-bottom: 16px;
  border: 1px solid #e0e0e0;
}

.test-card h3 {
  margin-bottom: 8px;
  color: #333;
  font-size: 16px;
}

.test-card p {
  color: #666;
  font-size: 14px;
  margin: 0;
}

.gesture-test-area {
  background: #e3f2fd;
  border: 2px dashed #2196f3;
  border-radius: 8px;
  padding: 40px 20px;
  text-align: center;
  min-height: 200px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  user-select: none;
}

.gesture-info {
  margin-top: 20px;
  font-size: 14px;
  color: #666;
}

.gesture-info div {
  margin-bottom: 8px;
}

.mobile-form {
  max-width: 100%;
}

.form-group {
  margin-bottom: 20px;
}

.form-label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #333;
  font-size: 14px;
}

.form-input {
  width: 100%;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 16px; /* 防止iOS缩放 */
  background: white;
}

.form-input:focus {
  outline: none;
  border-color: #007bff;
  box-shadow: 0 0 0 2px rgba(0, 123, 255, 0.25);
}

.btn-block {
  width: 100%;
  margin-top: 10px;
}

.device-info {
  font-size: 14px;
}

.info-item {
  display: flex;
  margin-bottom: 12px;
  padding: 8px 0;
  border-bottom: 1px solid #f0f0f0;
}

.info-label {
  font-weight: 500;
  color: #333;
  min-width: 100px;
  flex-shrink: 0;
}

.info-value {
  color: #666;
  word-break: break-all;
  flex: 1;
}

.toast-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.toast-buttons .btn {
  flex: 1;
  min-width: 120px;
}

/* 移动端优化 */
@media (max-width: 768px) {
  .test-content {
    padding: 16px 0;
  }
  
  .test-section {
    margin-bottom: 24px;
    padding: 16px;
  }
  
  .test-section h2 {
    font-size: 16px;
    margin-bottom: 16px;
  }
  
  .gesture-test-area {
    padding: 30px 16px;
    min-height: 160px;
  }
  
  .toast-buttons {
    flex-direction: column;
  }
  
  .toast-buttons .btn {
    min-width: auto;
  }
  
  .info-item {
    flex-direction: column;
    gap: 4px;
  }
  
  .info-label {
    min-width: auto;
  }
}

@media (max-width: 480px) {
  .test-section {
    padding: 12px;
  }
  
  .form-input {
    padding: 10px;
  }
}
</style>