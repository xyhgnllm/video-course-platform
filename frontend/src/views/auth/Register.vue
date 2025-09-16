<template>
  <div class="register-page">
    <div class="register-container">
      <div class="register-card">
        <!-- 头部 -->
        <div class="register-header">
          <div class="logo-section">
            <div class="logo">📚</div>
            <h1 class="title">加入学习平台</h1>
            <p class="subtitle">创建您的账号，开始学习之旅</p>
          </div>
        </div>

        <!-- 注册表单 -->
        <div class="register-form">
          <form @submit.prevent="handleRegister" novalidate>
            <!-- 手机号输入 -->
            <div class="form-group">
              <label class="form-label">
                <span class="label-text">手机号</span>
                <span class="required">*</span>
              </label>
              <div class="input-wrapper">
                <div class="input-icon">📱</div>
                <input
                  v-model="form.phone"
                  type="tel"
                  class="form-input"
                  :class="{ 
                    'error': validation.phone.error,
                    'success': validation.phone.valid && form.phone
                  }"
                  placeholder="请输入11位手机号"
                  @blur="validatePhone"
                  @input="clearPhoneError"
                  maxlength="11"
                />
                <div v-if="validation.phone.valid && form.phone" class="input-success">✓</div>
              </div>
              <div v-if="validation.phone.error" class="field-error">
                {{ validation.phone.message }}
              </div>
            </div>

            <!-- 红兔码输入 -->
            <div class="form-group">
              <label class="form-label">
                <span class="label-text">红兔码</span>
                <span class="required">*</span>
              </label>
              <div class="input-wrapper">
                <div class="input-icon">🔑</div>
                <input
                  v-model="form.rabbitCode"
                  type="text"
                  class="form-input"
                  :class="{ 
                    'error': validation.rabbitCode.error,
                    'success': validation.rabbitCode.valid && form.rabbitCode
                  }"
                  placeholder="请输入您的红兔码"
                  @blur="validateRabbitCode"
                  @input="clearRabbitCodeError"
                />
                <div v-if="validation.rabbitCode.valid && form.rabbitCode" class="input-success">✓</div>
              </div>
              <div v-if="validation.rabbitCode.error" class="field-error">
                {{ validation.rabbitCode.message }}
              </div>
              <div class="field-hint">
                红兔码用于验证您的身份，请确保输入正确
              </div>
            </div>

            <!-- 用户名输入 -->
            <div class="form-group">
              <label class="form-label">
                <span class="label-text">用户名</span>
                <span class="optional">（可选）</span>
              </label>
              <div class="input-wrapper">
                <div class="input-icon">👤</div>
                <input
                  v-model="form.username"
                  type="text"
                  class="form-input"
                  :class="{ 
                    'error': validation.username.error,
                    'success': validation.username.valid && form.username
                  }"
                  placeholder="请输入用户名（2-20个字符）"
                  @blur="validateUsername"
                  @input="clearUsernameError"
                  maxlength="20"
                />
                <div v-if="validation.username.valid && form.username" class="input-success">✓</div>
              </div>
              <div v-if="validation.username.error" class="field-error">
                {{ validation.username.message }}
              </div>
            </div>

            <!-- 服务条款 -->
            <div class="form-group">
              <label class="checkbox-wrapper">
                <input
                  v-model="form.agreeTerms"
                  type="checkbox"
                  class="checkbox-input"
                />
                <span class="checkbox-custom"></span>
                <span class="checkbox-text">
                  我已阅读并同意
                  <a href="#" class="link" @click.prevent="showTerms">《用户服务协议》</a>
                  和
                  <a href="#" class="link" @click.prevent="showPrivacy">《隐私政策》</a>
                </span>
              </label>
              <div v-if="validation.agreeTerms.error" class="field-error">
                {{ validation.agreeTerms.message }}
              </div>
            </div>

            <!-- 错误提示 -->
            <div v-if="error" class="error-alert">
              <div class="error-icon">⚠️</div>
              <div class="error-content">
                <div class="error-title">注册失败</div>
                <div class="error-message">{{ error }}</div>
              </div>
            </div>

            <!-- 成功提示 -->
            <div v-if="success" class="success-alert">
              <div class="success-icon">✅</div>
              <div class="success-content">
                <div class="success-title">注册成功</div>
                <div class="success-message">{{ success }}</div>
              </div>
            </div>

            <!-- 注册按钮 -->
            <button 
              type="submit" 
              class="register-btn"
              :class="{ 'loading': loading }"
              :disabled="loading || !isFormValid"
            >
              <span v-if="loading" class="loading-spinner"></span>
              <span class="btn-text">{{ loading ? '注册中...' : '立即注册' }}</span>
            </button>
          </form>

          <!-- 登录链接 -->
          <div class="auth-footer">
            <p class="auth-text">
              已有账号？
              <router-link to="/login" class="auth-link">立即登录</router-link>
            </p>
          </div>
        </div>
      </div>

      <!-- 背景装饰 -->
      <div class="bg-decoration">
        <div class="decoration-circle circle-1"></div>
        <div class="decoration-circle circle-2"></div>
        <div class="decoration-circle circle-3"></div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'

export default {
  name: 'Register',
  setup() {
    const router = useRouter()
    const authStore = useAuthStore()
    
    const form = ref({
      phone: '',
      rabbitCode: '',
      username: '',
      agreeTerms: false
    })
    
    const loading = ref(false)
    const error = ref('')
    const success = ref('')
    
    // 表单验证状态
    const validation = reactive({
      phone: { valid: false, error: false, message: '' },
      rabbitCode: { valid: false, error: false, message: '' },
      username: { valid: false, error: false, message: '' },
      agreeTerms: { valid: false, error: false, message: '' }
    })
    
    // 手机号验证
    const validatePhone = () => {
      const phone = form.value.phone.trim()
      const phoneRegex = /^1[3-9]\d{9}$/
      
      if (!phone) {
        validation.phone = { valid: false, error: true, message: '请输入手机号' }
      } else if (!phoneRegex.test(phone)) {
        validation.phone = { valid: false, error: true, message: '请输入正确的手机号格式' }
      } else {
        validation.phone = { valid: true, error: false, message: '' }
      }
    }
    
    // 红兔码验证
    const validateRabbitCode = () => {
      const rabbitCode = form.value.rabbitCode.trim()
      
      if (!rabbitCode) {
        validation.rabbitCode = { valid: false, error: true, message: '请输入红兔码' }
      } else if (rabbitCode.length < 3) {
        validation.rabbitCode = { valid: false, error: true, message: '红兔码长度不能少于3位' }
      } else {
        validation.rabbitCode = { valid: true, error: false, message: '' }
      }
    }
    
    // 用户名验证
    const validateUsername = () => {
      const username = form.value.username.trim()
      
      if (username && (username.length < 2 || username.length > 20)) {
        validation.username = { valid: false, error: true, message: '用户名长度应在2-20个字符之间' }
      } else if (username && !/^[\u4e00-\u9fa5a-zA-Z0-9_]+$/.test(username)) {
        validation.username = { valid: false, error: true, message: '用户名只能包含中文、英文、数字和下划线' }
      } else {
        validation.username = { valid: true, error: false, message: '' }
      }
    }
    
    // 服务条款验证
    const validateTerms = () => {
      if (!form.value.agreeTerms) {
        validation.agreeTerms = { valid: false, error: true, message: '请同意用户服务协议和隐私政策' }
      } else {
        validation.agreeTerms = { valid: true, error: false, message: '' }
      }
    }
    
    // 清除错误状态
    const clearPhoneError = () => {
      if (validation.phone.error) {
        validation.phone.error = false
      }
    }
    
    const clearRabbitCodeError = () => {
      if (validation.rabbitCode.error) {
        validation.rabbitCode.error = false
      }
    }
    
    const clearUsernameError = () => {
      if (validation.username.error) {
        validation.username.error = false
      }
    }
    
    // 表单整体验证
    const isFormValid = computed(() => {
      return validation.phone.valid && 
             validation.rabbitCode.valid && 
             (!form.value.username || validation.username.valid) &&
             form.value.agreeTerms
    })
    
    // 显示服务条款
    const showTerms = () => {
      // 这里可以打开服务条款模态框或跳转到条款页面
      console.log('显示用户服务协议')
    }
    
    // 显示隐私政策
    const showPrivacy = () => {
      // 这里可以打开隐私政策模态框或跳转到隐私政策页面
      console.log('显示隐私政策')
    }
    
    // 处理注册
    const handleRegister = async () => {
      // 验证所有字段
      validatePhone()
      validateRabbitCode()
      validateUsername()
      validateTerms()
      
      // 如果有验证错误，不提交
      if (!isFormValid.value) {
        return
      }
      
      loading.value = true
      error.value = ''
      success.value = ''
      
      try {
        const result = await authStore.register(
          form.value.phone,
          form.value.rabbitCode,
          form.value.username
        )
        
        if (result.success) {
          success.value = '注册成功！正在跳转到登录页面...'
          setTimeout(() => {
            router.push('/login')
          }, 2000)
        } else {
          error.value = result.error
        }
      } catch (err) {
        error.value = '注册过程中发生错误，请稍后重试'
      } finally {
        loading.value = false
      }
    }
    
    return {
      form,
      loading,
      error,
      success,
      validation,
      isFormValid,
      validatePhone,
      validateRabbitCode,
      validateUsername,
      clearPhoneError,
      clearRabbitCodeError,
      clearUsernameError,
      showTerms,
      showPrivacy,
      handleRegister
    }
  }
}
</script>

<style scoped>
.register-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem 1rem;
  position: relative;
  overflow: hidden;
}

.register-container {
  width: 100%;
  max-width: 480px;
  position: relative;
  z-index: 10;
}

.register-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 24px;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.register-header {
  padding: 3rem 2rem 2rem;
  text-align: center;
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  color: white;
}

.logo-section .logo {
  font-size: 3rem;
  margin-bottom: 1rem;
  display: inline-block;
  animation: bounce 2s infinite;
}

.title {
  font-size: 2rem;
  font-weight: 700;
  margin: 0 0 0.5rem 0;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.subtitle {
  font-size: 1rem;
  opacity: 0.9;
  margin: 0;
  font-weight: 300;
}

.register-form {
  padding: 2rem;
}

.form-group {
  margin-bottom: 1.5rem;
}

.form-label {
  display: flex;
  align-items: center;
  margin-bottom: 0.5rem;
  font-weight: 600;
  color: #374151;
  font-size: 0.875rem;
}

.label-text {
  margin-right: 0.25rem;
}

.required {
  color: #ef4444;
  font-weight: 700;
}

.optional {
  color: #6b7280;
  font-weight: 400;
  font-size: 0.75rem;
}

.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
}

.input-icon {
  position: absolute;
  left: 1rem;
  font-size: 1.125rem;
  color: #6b7280;
  z-index: 2;
}

.form-input {
  width: 100%;
  padding: 1rem 1rem 1rem 3rem;
  border: 2px solid #e5e7eb;
  border-radius: 12px;
  font-size: 1rem;
  transition: all 0.3s ease;
  background: #ffffff;
  color: #374151;
}

.form-input:focus {
  outline: none;
  border-color: #667eea;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
  transform: translateY(-1px);
}

.form-input.error {
  border-color: #ef4444;
  background-color: #fef2f2;
}

.form-input.success {
  border-color: #10b981;
  background-color: #f0fdf4;
}

.input-success {
  position: absolute;
  right: 1rem;
  color: #10b981;
  font-weight: 700;
  font-size: 1.125rem;
}

.field-error {
  color: #ef4444;
  font-size: 0.875rem;
  margin-top: 0.5rem;
  display: flex;
  align-items: center;
}

.field-error::before {
  content: "⚠️";
  margin-right: 0.5rem;
}

.field-hint {
  color: #6b7280;
  font-size: 0.75rem;
  margin-top: 0.25rem;
}

.checkbox-wrapper {
  display: flex;
  align-items: flex-start;
  cursor: pointer;
  line-height: 1.5;
}

.checkbox-input {
  display: none;
}

.checkbox-custom {
  width: 1.25rem;
  height: 1.25rem;
  border: 2px solid #d1d5db;
  border-radius: 4px;
  margin-right: 0.75rem;
  margin-top: 0.125rem;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s ease;
}

.checkbox-input:checked + .checkbox-custom {
  background-color: #667eea;
  border-color: #667eea;
}

.checkbox-input:checked + .checkbox-custom::after {
  content: "✓";
  color: white;
  font-size: 0.875rem;
  font-weight: 700;
}

.checkbox-text {
  font-size: 0.875rem;
  color: #374151;
}

.link {
  color: #667eea;
  text-decoration: none;
  font-weight: 600;
}

.link:hover {
  text-decoration: underline;
}

.error-alert, .success-alert {
  display: flex;
  align-items: flex-start;
  padding: 1rem;
  border-radius: 12px;
  margin-bottom: 1.5rem;
}

.error-alert {
  background-color: #fef2f2;
  border: 1px solid #fecaca;
}

.success-alert {
  background-color: #f0fdf4;
  border: 1px solid #bbf7d0;
}

.error-icon, .success-icon {
  margin-right: 0.75rem;
  font-size: 1.25rem;
  flex-shrink: 0;
}

.error-content, .success-content {
  flex: 1;
}

.error-title, .success-title {
  font-weight: 600;
  margin-bottom: 0.25rem;
}

.error-title {
  color: #dc2626;
}

.success-title {
  color: #059669;
}

.error-message, .success-message {
  font-size: 0.875rem;
}

.error-message {
  color: #7f1d1d;
}

.success-message {
  color: #064e3b;
}

.register-btn {
  width: 100%;
  padding: 1rem 2rem;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  border-radius: 12px;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
}

.register-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 10px 25px rgba(102, 126, 234, 0.3);
}

.register-btn:active:not(:disabled) {
  transform: translateY(0);
}

.register-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
  transform: none;
}

.register-btn.loading {
  pointer-events: none;
}

.loading-spinner {
  width: 1.25rem;
  height: 1.25rem;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top: 2px solid white;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-right: 0.5rem;
}

.btn-text {
  transition: opacity 0.3s ease;
}

.auth-footer {
  text-align: center;
  margin-top: 2rem;
  padding-top: 2rem;
  border-top: 1px solid #e5e7eb;
}

.auth-text {
  color: #6b7280;
  margin: 0;
  font-size: 0.875rem;
}

.auth-link {
  color: #667eea;
  text-decoration: none;
  font-weight: 600;
  margin-left: 0.25rem;
}

.auth-link:hover {
  text-decoration: underline;
}

.bg-decoration {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  pointer-events: none;
  overflow: hidden;
}

.decoration-circle {
  position: absolute;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.1);
  animation: float 6s ease-in-out infinite;
}

.circle-1 {
  width: 200px;
  height: 200px;
  top: 10%;
  left: -5%;
  animation-delay: 0s;
}

.circle-2 {
  width: 150px;
  height: 150px;
  top: 60%;
  right: -5%;
  animation-delay: 2s;
}

.circle-3 {
  width: 100px;
  height: 100px;
  bottom: 20%;
  left: 20%;
  animation-delay: 4s;
}

@keyframes bounce {
  0%, 20%, 50%, 80%, 100% {
    transform: translateY(0);
  }
  40% {
    transform: translateY(-10px);
  }
  60% {
    transform: translateY(-5px);
  }
}

@keyframes spin {
  0% {
    transform: rotate(0deg);
  }
  100% {
    transform: rotate(360deg);
  }
}

@keyframes float {
  0%, 100% {
    transform: translateY(0px) rotate(0deg);
  }
  50% {
    transform: translateY(-20px) rotate(180deg);
  }
}

/* 响应式设计 */
@media (max-width: 640px) {
  .register-page {
    padding: 1rem 0.5rem;
  }
  
  .register-header {
    padding: 2rem 1.5rem 1.5rem;
  }
  
  .title {
    font-size: 1.75rem;
  }
  
  .register-form {
    padding: 1.5rem;
  }
  
  .form-input {
    padding: 0.875rem 0.875rem 0.875rem 2.75rem;
  }
  
  .input-icon {
    left: 0.875rem;
  }
}

@media (max-width: 480px) {
  .register-container {
    max-width: 100%;
  }
  
  .register-card {
    border-radius: 16px;
    margin: 0 0.5rem;
  }
  
  .checkbox-wrapper {
    align-items: flex-start;
  }
  
  .checkbox-text {
    font-size: 0.8rem;
  }
}
</style>