import api from './api'

/**
 * 学习计划服务
 */
class LearningPlanService {
  /**
   * 创建学习计划
   * @param {Object} planData - 学习计划数据
   * @returns {Promise<Object>} 创建的学习计划
   */
  async createPlan(planData) {
    try {
      const response = await api.post('/learning-plans', planData)
      return response.data
    } catch (error) {
      console.error('创建学习计划失败:', error)
      throw new Error('创建学习计划失败，请稍后重试')
    }
  }

  /**
   * 获取学习计划详情
   * @param {number} planId - 计划ID
   * @returns {Promise<Object>} 学习计划详情
   */
  async getPlan(planId) {
    try {
      const response = await api.get(`/learning-plans/${planId}`)
      return response.data
    } catch (error) {
      console.error('获取学习计划失败:', error)
      throw new Error('获取学习计划失败')
    }
  }

  /**
   * 更新学习计划
   * @param {number} planId - 计划ID
   * @param {Object} planData - 更新的计划数据
   * @returns {Promise<Object>} 更新后的学习计划
   */
  async updatePlan(planId, planData) {
    try {
      const response = await api.put(`/learning-plans/${planId}`, planData)
      return response.data
    } catch (error) {
      console.error('更新学习计划失败:', error)
      throw new Error('更新学习计划失败')
    }
  }

  /**
   * 删除学习计划
   * @param {number} planId - 计划ID
   * @returns {Promise<boolean>} 是否删除成功
   */
  async deletePlan(planId) {
    try {
      await api.delete(`/learning-plans/${planId}`)
      return true
    } catch (error) {
      console.error('删除学习计划失败:', error)
      throw new Error('删除学习计划失败')
    }
  }

  /**
   * 获取用户学习计划列表
   * @param {Object} params - 查询参数
   * @returns {Promise<Array>} 学习计划列表
   */
  async getUserPlans(params = {}) {
    try {
      const response = await api.get('/learning-plans', { params })
      return response.data
    } catch (error) {
      console.error('获取学习计划列表失败:', error)
      throw new Error('获取学习计划列表失败')
    }
  }

  /**
   * 搜索学习计划
   * @param {string} query - 搜索关键词
   * @param {Object} params - 其他参数
   * @returns {Promise<Array>} 搜索结果
   */
  async searchPlans(query, params = {}) {
    try {
      const response = await api.get('/learning-plans/search', {
        params: { q: query, ...params }
      })
      return response.data
    } catch (error) {
      console.error('搜索学习计划失败:', error)
      throw new Error('搜索学习计划失败')
    }
  }

  /**
   * 获取学习计划统计
   * @param {number} planId - 计划ID
   * @returns {Promise<Object>} 统计数据
   */
  async getPlanStats(planId) {
    try {
      const response = await api.get(`/learning-plans/${planId}/stats`)
      return response.data
    } catch (error) {
      console.error('获取计划统计失败:', error)
      throw new Error('获取计划统计失败')
    }
  }

  /**
   * 刷新学习计划统计
   * @param {number} planId - 计划ID
   * @returns {Promise<boolean>} 是否刷新成功
   */
  async refreshPlanStats(planId) {
    try {
      await api.post(`/learning-plans/${planId}/refresh-stats`)
      return true
    } catch (error) {
      console.error('刷新计划统计失败:', error)
      throw new Error('刷新计划统计失败')
    }
  }

  // 学习计划项目管理

  /**
   * 添加学习计划项目
   * @param {number} planId - 计划ID
   * @param {Object} itemData - 项目数据
   * @returns {Promise<Object>} 创建的项目
   */
  async addPlanItem(planId, itemData) {
    try {
      const response = await api.post(`/learning-plans/${planId}/items`, itemData)
      return response.data
    } catch (error) {
      console.error('添加计划项目失败:', error)
      throw new Error('添加计划项目失败')
    }
  }

  /**
   * 更新学习计划项目
   * @param {number} planId - 计划ID
   * @param {number} itemId - 项目ID
   * @param {Object} itemData - 更新的项目数据
   * @returns {Promise<Object>} 更新后的项目
   */
  async updatePlanItem(planId, itemId, itemData) {
    try {
      const response = await api.put(`/learning-plans/${planId}/items/${itemId}`, itemData)
      return response.data
    } catch (error) {
      console.error('更新计划项目失败:', error)
      throw new Error('更新计划项目失败')
    }
  }

  /**
   * 删除学习计划项目
   * @param {number} planId - 计划ID
   * @param {number} itemId - 项目ID
   * @returns {Promise<boolean>} 是否删除成功
   */
  async deletePlanItem(planId, itemId) {
    try {
      await api.delete(`/learning-plans/${planId}/items/${itemId}`)
      return true
    } catch (error) {
      console.error('删除计划项目失败:', error)
      throw new Error('删除计划项目失败')
    }
  }

  /**
   * 标记项目完成
   * @param {number} planId - 计划ID
   * @param {number} itemId - 项目ID
   * @returns {Promise<boolean>} 是否标记成功
   */
  async markItemCompleted(planId, itemId) {
    try {
      await api.post(`/learning-plans/${planId}/items/${itemId}/complete`)
      return true
    } catch (error) {
      console.error('标记项目完成失败:', error)
      throw new Error('标记项目完成失败')
    }
  }

  /**
   * 更新项目进度
   * @param {number} planId - 计划ID
   * @param {number} itemId - 项目ID
   * @param {number} progress - 进度百分比
   * @param {number} actualTime - 实际花费时间（分钟）
   * @returns {Promise<boolean>} 是否更新成功
   */
  async updateItemProgress(planId, itemId, progress, actualTime = 0) {
    try {
      await api.post(`/learning-plans/${planId}/items/${itemId}/progress`, {
        progress,
        actual_time: actualTime
      })
      return true
    } catch (error) {
      console.error('更新项目进度失败:', error)
      throw new Error('更新项目进度失败')
    }
  }

  /**
   * 重新排序计划项目
   * @param {number} planId - 计划ID
   * @param {Object} itemOrders - 项目顺序映射 {itemId: order}
   * @returns {Promise<boolean>} 是否排序成功
   */
  async reorderPlanItems(planId, itemOrders) {
    try {
      await api.post(`/learning-plans/${planId}/items/reorder`, {
        item_orders: itemOrders
      })
      return true
    } catch (error) {
      console.error('重新排序项目失败:', error)
      throw new Error('重新排序项目失败')
    }
  }

  // 统计相关

  /**
   * 获取用户学习计划统计
   * @returns {Promise<Object>} 统计数据
   */
  async getUserPlanStats() {
    try {
      const response = await api.get('/learning-stats/plans')
      return response.data
    } catch (error) {
      console.error('获取用户计划统计失败:', error)
      throw new Error('获取用户计划统计失败')
    }
  }

  /**
   * 获取学习概览
   * @returns {Promise<Object>} 概览数据
   */
  async getLearningOverview() {
    try {
      const response = await api.get('/learning-stats/overview')
      return response.data
    } catch (error) {
      console.error('获取学习概览失败:', error)
      throw new Error('获取学习概览失败')
    }
  }

  // 模板相关

  /**
   * 获取学习计划模板
   * @param {string} category - 模板分类
   * @param {Object} params - 查询参数
   * @returns {Promise<Array>} 模板列表
   */
  async getPlanTemplates(category = '', params = {}) {
    try {
      const response = await api.get('/learning-plan-templates', {
        params: { category, ...params }
      })
      return response.data
    } catch (error) {
      console.error('获取计划模板失败:', error)
      throw new Error('获取计划模板失败')
    }
  }

  /**
   * 应用学习计划模板
   * @param {number} templateId - 模板ID
   * @param {Object} customizations - 自定义配置
   * @returns {Promise<Object>} 创建的学习计划
   */
  async applyPlanTemplate(templateId, customizations = {}) {
    try {
      const response = await api.post(`/learning-plan-templates/${templateId}/apply`, customizations)
      return response.data
    } catch (error) {
      console.error('应用计划模板失败:', error)
      throw new Error('应用计划模板失败')
    }
  }

  // 辅助方法

  /**
   * 计算学习计划进度
   * @param {Object} plan - 学习计划对象
   * @returns {Object} 进度信息
   */
  calculatePlanProgress(plan) {
    if (!plan.items || plan.items.length === 0) {
      return {
        totalItems: 0,
        completedItems: 0,
        progress: 0,
        estimatedTime: 0,
        actualTime: 0
      }
    }

    const totalItems = plan.items.length
    const completedItems = plan.items.filter(item => item.status === 'completed').length
    const progress = totalItems > 0 ? (completedItems / totalItems) * 100 : 0
    const estimatedTime = plan.items.reduce((sum, item) => sum + (item.estimated_time || 0), 0)
    const actualTime = plan.items.reduce((sum, item) => sum + (item.actual_time || 0), 0)

    return {
      totalItems,
      completedItems,
      progress: Math.round(progress * 100) / 100,
      estimatedTime,
      actualTime
    }
  }

  /**
   * 获取计划状态颜色
   * @param {string} status - 计划状态
   * @returns {string} 颜色值
   */
  getPlanStatusColor(status) {
    const colors = {
      active: '#52c41a',
      completed: '#1890ff',
      paused: '#faad14',
      archived: '#8c8c8c'
    }
    return colors[status] || '#d9d9d9'
  }

  /**
   * 获取项目类型图标
   * @param {string} itemType - 项目类型
   * @returns {string} 图标类名
   */
  getItemTypeIcon(itemType) {
    const icons = {
      course: 'fas fa-book',
      lesson: 'fas fa-play-circle',
      category: 'fas fa-folder',
      custom: 'fas fa-star'
    }
    return icons[itemType] || 'fas fa-circle'
  }

  /**
   * 格式化学习时间
   * @param {number} minutes - 分钟数
   * @returns {string} 格式化的时间字符串
   */
  formatLearningTime(minutes) {
    if (minutes < 60) {
      return `${minutes}分钟`
    } else if (minutes < 1440) {
      const hours = Math.floor(minutes / 60)
      const remainingMinutes = minutes % 60
      return remainingMinutes > 0 ? `${hours}小时${remainingMinutes}分钟` : `${hours}小时`
    } else {
      const days = Math.floor(minutes / 1440)
      const remainingHours = Math.floor((minutes % 1440) / 60)
      return remainingHours > 0 ? `${days}天${remainingHours}小时` : `${days}天`
    }
  }

  /**
   * 生成学习计划建议
   * @param {Object} userProfile - 用户画像
   * @returns {Object} 建议配置
   */
  generatePlanSuggestions(userProfile) {
    const suggestions = {
      beginner: {
        dailyTime: 30,
        weeklyGoal: 3,
        difficulty: 'easy',
        topics: ['基础概念', '入门教程']
      },
      intermediate: {
        dailyTime: 60,
        weeklyGoal: 5,
        difficulty: 'medium',
        topics: ['进阶技能', '实战项目']
      },
      advanced: {
        dailyTime: 90,
        weeklyGoal: 7,
        difficulty: 'hard',
        topics: ['高级技术', '架构设计']
      }
    }

    const level = userProfile.level || 'beginner'
    return suggestions[level] || suggestions.beginner
  }
}

// 创建单例实例
const learningPlanService = new LearningPlanService()

export default learningPlanService