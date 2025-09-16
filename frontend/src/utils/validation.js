// 表单验证工具函数

/**
 * 手机号验证
 * @param {string} phone - 手机号
 * @returns {object} 验证结果
 */
export const validatePhone = (phone) => {
  const phoneRegex = /^1[3-9]\d{9}$/
  
  if (!phone || !phone.trim()) {
    return { valid: false, message: '请输入手机号' }
  }
  
  const cleanPhone = phone.trim()
  
  if (!phoneRegex.test(cleanPhone)) {
    return { valid: false, message: '请输入正确的手机号格式' }
  }
  
  return { valid: true, message: '' }
}

/**
 * 密码验证
 * @param {string} password - 密码
 * @param {object} options - 验证选项
 * @returns {object} 验证结果
 */
export const validatePassword = (password, options = {}) => {
  const {
    minLength = 6,
    maxLength = 20,
    requireUppercase = false,
    requireLowercase = false,
    requireNumbers = false,
    requireSpecialChars = false
  } = options
  
  if (!password) {
    return { valid: false, message: '请输入密码' }
  }
  
  if (password.length < minLength) {
    return { valid: false, message: `密码长度不能少于${minLength}位` }
  }
  
  if (password.length > maxLength) {
    return { valid: false, message: `密码长度不能超过${maxLength}位` }
  }
  
  if (requireUppercase && !/[A-Z]/.test(password)) {
    return { valid: false, message: '密码必须包含大写字母' }
  }
  
  if (requireLowercase && !/[a-z]/.test(password)) {
    return { valid: false, message: '密码必须包含小写字母' }
  }
  
  if (requireNumbers && !/\d/.test(password)) {
    return { valid: false, message: '密码必须包含数字' }
  }
  
  if (requireSpecialChars && !/[!@#$%^&*(),.?":{}|<>]/.test(password)) {
    return { valid: false, message: '密码必须包含特殊字符' }
  }
  
  return { valid: true, message: '' }
}

/**
 * 用户名验证
 * @param {string} username - 用户名
 * @param {object} options - 验证选项
 * @returns {object} 验证结果
 */
export const validateUsername = (username, options = {}) => {
  const { minLength = 2, maxLength = 20, required = false } = options
  
  if (!username || !username.trim()) {
    if (required) {
      return { valid: false, message: '请输入用户名' }
    }
    return { valid: true, message: '' }
  }
  
  const cleanUsername = username.trim()
  
  if (cleanUsername.length < minLength) {
    return { valid: false, message: `用户名长度不能少于${minLength}个字符` }
  }
  
  if (cleanUsername.length > maxLength) {
    return { valid: false, message: `用户名长度不能超过${maxLength}个字符` }
  }
  
  // 只允许中文、英文、数字和下划线
  if (!/^[\u4e00-\u9fa5a-zA-Z0-9_]+$/.test(cleanUsername)) {
    return { valid: false, message: '用户名只能包含中文、英文、数字和下划线' }
  }
  
  return { valid: true, message: '' }
}

/**
 * 红兔码验证
 * @param {string} rabbitCode - 红兔码
 * @returns {object} 验证结果
 */
export const validateRabbitCode = (rabbitCode) => {
  if (!rabbitCode || !rabbitCode.trim()) {
    return { valid: false, message: '请输入红兔码' }
  }
  
  const cleanCode = rabbitCode.trim()
  
  if (cleanCode.length < 3) {
    return { valid: false, message: '红兔码长度不能少于3位' }
  }
  
  if (cleanCode.length > 50) {
    return { valid: false, message: '红兔码长度不能超过50位' }
  }
  
  return { valid: true, message: '' }
}

/**
 * 邮箱验证
 * @param {string} email - 邮箱
 * @param {boolean} required - 是否必填
 * @returns {object} 验证结果
 */
export const validateEmail = (email, required = false) => {
  if (!email || !email.trim()) {
    if (required) {
      return { valid: false, message: '请输入邮箱地址' }
    }
    return { valid: true, message: '' }
  }
  
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  
  if (!emailRegex.test(email.trim())) {
    return { valid: false, message: '请输入正确的邮箱格式' }
  }
  
  return { valid: true, message: '' }
}

/**
 * 确认密码验证
 * @param {string} password - 原密码
 * @param {string} confirmPassword - 确认密码
 * @returns {object} 验证结果
 */
export const validateConfirmPassword = (password, confirmPassword) => {
  if (!confirmPassword) {
    return { valid: false, message: '请确认密码' }
  }
  
  if (password !== confirmPassword) {
    return { valid: false, message: '两次输入的密码不一致' }
  }
  
  return { valid: true, message: '' }
}

/**
 * 通用必填字段验证
 * @param {string} value - 字段值
 * @param {string} fieldName - 字段名称
 * @returns {object} 验证结果
 */
export const validateRequired = (value, fieldName) => {
  if (!value || !value.toString().trim()) {
    return { valid: false, message: `请输入${fieldName}` }
  }
  
  return { valid: true, message: '' }
}

/**
 * 验证工具类
 */
export class FormValidator {
  constructor() {
    this.rules = {}
    this.errors = {}
  }
  
  /**
   * 添加验证规则
   * @param {string} field - 字段名
   * @param {Array} rules - 验证规则数组
   */
  addRule(field, rules) {
    this.rules[field] = rules
  }
  
  /**
   * 验证单个字段
   * @param {string} field - 字段名
   * @param {any} value - 字段值
   * @returns {boolean} 是否验证通过
   */
  validateField(field, value) {
    const fieldRules = this.rules[field]
    if (!fieldRules) return true
    
    for (const rule of fieldRules) {
      const result = rule(value)
      if (!result.valid) {
        this.errors[field] = result.message
        return false
      }
    }
    
    delete this.errors[field]
    return true
  }
  
  /**
   * 验证所有字段
   * @param {object} data - 表单数据
   * @returns {boolean} 是否全部验证通过
   */
  validateAll(data) {
    let isValid = true
    
    for (const field in this.rules) {
      const fieldValid = this.validateField(field, data[field])
      if (!fieldValid) {
        isValid = false
      }
    }
    
    return isValid
  }
  
  /**
   * 获取字段错误信息
   * @param {string} field - 字段名
   * @returns {string} 错误信息
   */
  getError(field) {
    return this.errors[field] || ''
  }
  
  /**
   * 获取所有错误信息
   * @returns {object} 所有错误信息
   */
  getAllErrors() {
    return { ...this.errors }
  }
  
  /**
   * 清除错误信息
   * @param {string} field - 字段名，不传则清除所有
   */
  clearErrors(field) {
    if (field) {
      delete this.errors[field]
    } else {
      this.errors = {}
    }
  }
  
  /**
   * 是否有错误
   * @returns {boolean} 是否有错误
   */
  hasErrors() {
    return Object.keys(this.errors).length > 0
  }
}

export default {
  validatePhone,
  validatePassword,
  validateUsername,
  validateRabbitCode,
  validateEmail,
  validateConfirmPassword,
  validateRequired,
  FormValidator
}