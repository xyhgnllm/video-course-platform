import api from './api'

/**
 * 评论服务
 */
class CommentService {
  constructor() {
    this.commentCache = new Map() // 评论缓存
    this.likeCache = new Map()    // 点赞状态缓存
  }

  /**
   * 创建评论
   * @param {Object} commentData - 评论数据
   * @returns {Promise<Object>} 创建的评论
   */
  async createComment(commentData) {
    try {
      const response = await api.post('/comments', commentData)
      
      // 清除相关缓存
      this.clearItemCache(commentData.item_type, commentData.item_id)
      
      return response.data
    } catch (error) {
      console.error('创建评论失败:', error)
      throw new Error('发布评论失败，请稍后重试')
    }
  }

  /**
   * 获取评论详情
   * @param {number} commentId - 评论ID
   * @returns {Promise<Object>} 评论详情
   */
  async getComment(commentId) {
    try {
      // 先检查缓存
      const cacheKey = `comment_${commentId}`
      if (this.commentCache.has(cacheKey)) {
        return this.commentCache.get(cacheKey)
      }

      const response = await api.get(`/comments/${commentId}`)
      
      // 更新缓存
      this.commentCache.set(cacheKey, response.data)
      
      return response.data
    } catch (error) {
      console.error('获取评论失败:', error)
      throw new Error('获取评论失败')
    }
  }

  /**
   * 更新评论
   * @param {number} commentId - 评论ID
   * @param {Object} updateData - 更新数据
   * @returns {Promise<Object>} 更新后的评论
   */
  async updateComment(commentId, updateData) {
    try {
      const response = await api.put(`/comments/${commentId}`, updateData)
      
      // 更新缓存
      const cacheKey = `comment_${commentId}`
      this.commentCache.set(cacheKey, response.data)
      
      return response.data
    } catch (error) {
      console.error('更新评论失败:', error)
      throw new Error('更新评论失败')
    }
  }

  /**
   * 删除评论
   * @param {number} commentId - 评论ID
   * @returns {Promise<boolean>} 是否删除成功
   */
  async deleteComment(commentId) {
    try {
      await api.delete(`/comments/${commentId}`)
      
      // 清除缓存
      const cacheKey = `comment_${commentId}`
      this.commentCache.delete(cacheKey)
      
      return true
    } catch (error) {
      console.error('删除评论失败:', error)
      throw new Error('删除评论失败')
    }
  }

  /**
   * 获取评论列表
   * @param {Object} params - 查询参数
   * @returns {Promise<Array>} 评论列表
   */
  async getComments(params) {
    try {
      const response = await api.get('/comments', { params })
      return response.data
    } catch (error) {
      console.error('获取评论列表失败:', error)
      throw new Error('获取评论列表失败')
    }
  }

  /**
   * 获取评论树
   * @param {string} itemType - 项目类型
   * @param {number} itemId - 项目ID
   * @param {Object} options - 选项
   * @returns {Promise<Array>} 评论树
   */
  async getCommentTree(itemType, itemId, options = {}) {
    try {
      const params = {
        item_type: itemType,
        item_id: itemId,
        page: options.page || 1,
        page_size: options.pageSize || 10
      }

      const response = await api.get('/comments/tree', { params })
      return response.data
    } catch (error) {
      console.error('获取评论树失败:', error)
      throw new Error('获取评论树失败')
    }
  }

  /**
   * 获取评论回复
   * @param {number} parentId - 父评论ID
   * @param {Object} options - 选项
   * @returns {Promise<Array>} 回复列表
   */
  async getReplies(parentId, options = {}) {
    try {
      const params = {
        page: options.page || 1,
        page_size: options.pageSize || 20
      }

      const response = await api.get(`/comments/${parentId}/replies`, { params })
      return response.data
    } catch (error) {
      console.error('获取回复失败:', error)
      throw new Error('获取回复失败')
    }
  }

  /**
   * 搜索评论
   * @param {Object} searchParams - 搜索参数
   * @returns {Promise<Array>} 搜索结果
   */
  async searchComments(searchParams) {
    try {
      const response = await api.get('/comments/search', { params: searchParams })
      return response.data
    } catch (error) {
      console.error('搜索评论失败:', error)
      throw new Error('搜索评论失败')
    }
  }

  /**
   * 点赞评论
   * @param {number} commentId - 评论ID
   * @returns {Promise<boolean>} 是否点赞成功
   */
  async likeComment(commentId) {
    try {
      await api.post(`/comments/${commentId}/like`)
      
      // 更新缓存
      this.likeCache.set(commentId, true)
      
      return true
    } catch (error) {
      console.error('点赞失败:', error)
      throw new Error('点赞失败')
    }
  }

  /**
   * 取消点赞评论
   * @param {number} commentId - 评论ID
   * @returns {Promise<boolean>} 是否取消成功
   */
  async unlikeComment(commentId) {
    try {
      await api.delete(`/comments/${commentId}/like`)
      
      // 更新缓存
      this.likeCache.set(commentId, false)
      
      return true
    } catch (error) {
      console.error('取消点赞失败:', error)
      throw new Error('取消点赞失败')
    }
  }

  /**
   * 切换点赞状态
   * @param {number} commentId - 评论ID
   * @param {boolean} currentLikeStatus - 当前点赞状态
   * @returns {Promise<boolean>} 新的点赞状态
   */
  async toggleLike(commentId, currentLikeStatus) {
    try {
      if (currentLikeStatus) {
        await this.unlikeComment(commentId)
        return false
      } else {
        await this.likeComment(commentId)
        return true
      }
    } catch (error) {
      console.error('切换点赞状态失败:', error)
      throw new Error('操作失败，请稍后重试')
    }
  }

  /**
   * 举报评论
   * @param {number} commentId - 评论ID
   * @param {Object} reportData - 举报数据
   * @returns {Promise<boolean>} 是否举报成功
   */
  async reportComment(commentId, reportData) {
    try {
      await api.post(`/comments/${commentId}/report`, reportData)
      return true
    } catch (error) {
      console.error('举报失败:', error)
      throw new Error('举报失败，请稍后重试')
    }
  }

  /**
   * 获取评论统计
   * @param {string} itemType - 项目类型
   * @param {number} itemId - 项目ID
   * @returns {Promise<Object>} 统计数据
   */
  async getCommentStats(itemType, itemId) {
    try {
      const params = {
        item_type: itemType,
        item_id: itemId
      }

      const response = await api.get('/comments/stats', { params })
      return response.data
    } catch (error) {
      console.error('获取评论统计失败:', error)
      throw new Error('获取评论统计失败')
    }
  }

  /**
   * 获取热门评论
   * @param {string} itemType - 项目类型
   * @param {number} itemId - 项目ID
   * @param {number} limit - 限制数量
   * @returns {Promise<Array>} 热门评论列表
   */
  async getHotComments(itemType, itemId, limit = 10) {
    try {
      const params = {
        item_type: itemType,
        item_id: itemId,
        limit
      }

      const response = await api.get('/comments/hot', { params })
      return response.data
    } catch (error) {
      console.error('获取热门评论失败:', error)
      throw new Error('获取热门评论失败')
    }
  }

  /**
   * 获取用户评论
   * @param {number} userId - 用户ID
   * @param {Object} options - 选项
   * @returns {Promise<Array>} 用户评论列表
   */
  async getUserComments(userId, options = {}) {
    try {
      const params = {
        page: options.page || 1,
        page_size: options.pageSize || 20
      }

      const response = await api.get(`/users/${userId}/comments`, { params })
      return response.data
    } catch (error) {
      console.error('获取用户评论失败:', error)
      throw new Error('获取用户评论失败')
    }
  }

  // 缓存管理方法

  /**
   * 清除项目相关缓存
   * @param {string} itemType - 项目类型
   * @param {number} itemId - 项目ID
   */
  clearItemCache(itemType, itemId) {
    const prefix = `${itemType}_${itemId}`
    for (const key of this.commentCache.keys()) {
      if (key.includes(prefix)) {
        this.commentCache.delete(key)
      }
    }
  }

  /**
   * 清除所有缓存
   */
  clearAllCache() {
    this.commentCache.clear()
    this.likeCache.clear()
  }

  // 辅助方法

  /**
   * 构建评论树结构
   * @param {Array} comments - 扁平评论列表
   * @returns {Array} 树形结构评论
   */
  buildCommentTree(comments) {
    const commentMap = new Map()
    const rootComments = []

    // 创建评论映射
    comments.forEach(comment => {
      comment.children = []
      commentMap.set(comment.id, comment)
    })

    // 构建树形结构
    comments.forEach(comment => {
      if (comment.parent_id === 0) {
        rootComments.push(comment)
      } else {
        const parent = commentMap.get(comment.parent_id)
        if (parent) {
          parent.children.push(comment)
        }
      }
    })

    return rootComments
  }

  /**
   * 扁平化评论树
   * @param {Array} tree - 树形评论结构
   * @returns {Array} 扁平评论列表
   */
  flattenCommentTree(tree) {
    const result = []
    
    const traverse = (nodes, level = 0) => {
      nodes.forEach(node => {
        result.push({ ...node, level })
        if (node.children && node.children.length > 0) {
          traverse(node.children, level + 1)
        }
      })
    }

    traverse(tree)
    return result
  }

  /**
   * 格式化评论时间
   * @param {string} timestamp - 时间戳
   * @returns {string} 格式化的时间
   */
  formatCommentTime(timestamp) {
    const date = new Date(timestamp)
    const now = new Date()
    const diff = now - date

    if (diff < 60000) { // 1分钟内
      return '刚刚'
    } else if (diff < 3600000) { // 1小时内
      return Math.floor(diff / 60000) + '分钟前'
    } else if (diff < 86400000) { // 24小时内
      return Math.floor(diff / 3600000) + '小时前'
    } else if (diff < 604800000) { // 7天内
      return Math.floor(diff / 86400000) + '天前'
    } else {
      return date.toLocaleDateString()
    }
  }

  /**
   * 处理评论内容中的@提及
   * @param {string} content - 评论内容
   * @returns {string} 处理后的内容
   */
  processMentions(content) {
    // 将@用户名转换为可点击的链接
    return content.replace(/@(\w+)/g, '<span class="mention" data-username="$1">@$1</span>')
  }

  /**
   * 验证评论内容
   * @param {string} content - 评论内容
   * @returns {Object} 验证结果
   */
  validateComment(content) {
    const result = {
      valid: true,
      errors: []
    }

    if (!content || !content.trim()) {
      result.valid = false
      result.errors.push('评论内容不能为空')
    }

    if (content.length > 2000) {
      result.valid = false
      result.errors.push('评论内容不能超过2000个字符')
    }

    if (content.length < 2) {
      result.valid = false
      result.errors.push('评论内容至少需要2个字符')
    }

    // 检查是否包含敏感词
    const sensitiveWords = ['垃圾', '广告', 'spam']
    for (const word of sensitiveWords) {
      if (content.toLowerCase().includes(word)) {
        result.valid = false
        result.errors.push('评论内容包含敏感词')
        break
      }
    }

    return result
  }

  /**
   * 获取评论排序选项
   * @returns {Array} 排序选项
   */
  getSortOptions() {
    return [
      { value: 'created_at', label: '时间排序', order: 'desc' },
      { value: 'like_count', label: '点赞数排序', order: 'desc' },
      { value: 'reply_count', label: '回复数排序', order: 'desc' }
    ]
  }

  /**
   * 获取举报原因选项
   * @returns {Array} 举报原因选项
   */
  getReportReasons() {
    return [
      { value: 'spam', label: '垃圾信息' },
      { value: 'inappropriate', label: '不当内容' },
      { value: 'harassment', label: '骚扰他人' },
      { value: 'fake', label: '虚假信息' },
      { value: 'other', label: '其他原因' }
    ]
  }

  /**
   * 计算评论热度分数
   * @param {Object} comment - 评论对象
   * @returns {number} 热度分数
   */
  calculateHotScore(comment) {
    const now = new Date()
    const createdAt = new Date(comment.created_at)
    const hoursSinceCreated = (now - createdAt) / (1000 * 60 * 60)
    
    // 简单的热度算法：点赞数 + 回复数 - 时间衰减
    const likeScore = comment.like_count * 2
    const replyScore = comment.reply_count * 1.5
    const timeDecay = Math.max(0, 24 - hoursSinceCreated) / 24
    
    return (likeScore + replyScore) * timeDecay
  }

  /**
   * 过滤和排序评论
   * @param {Array} comments - 评论列表
   * @param {Object} filters - 过滤条件
   * @returns {Array} 过滤后的评论
   */
  filterAndSortComments(comments, filters = {}) {
    let filtered = [...comments]

    // 按用户过滤
    if (filters.userId) {
      filtered = filtered.filter(comment => comment.user_id === filters.userId)
    }

    // 按时间范围过滤
    if (filters.startDate) {
      const startDate = new Date(filters.startDate)
      filtered = filtered.filter(comment => new Date(comment.created_at) >= startDate)
    }

    if (filters.endDate) {
      const endDate = new Date(filters.endDate)
      filtered = filtered.filter(comment => new Date(comment.created_at) <= endDate)
    }

    // 按关键词过滤
    if (filters.keyword) {
      const keyword = filters.keyword.toLowerCase()
      filtered = filtered.filter(comment => 
        comment.content.toLowerCase().includes(keyword)
      )
    }

    // 排序
    if (filters.sortBy) {
      filtered.sort((a, b) => {
        let aValue = a[filters.sortBy]
        let bValue = b[filters.sortBy]

        if (filters.sortBy === 'created_at') {
          aValue = new Date(aValue)
          bValue = new Date(bValue)
        }

        if (filters.order === 'asc') {
          return aValue > bValue ? 1 : -1
        } else {
          return aValue < bValue ? 1 : -1
        }
      })
    }

    return filtered
  }

  /**
   * 导出评论数据
   * @param {Array} comments - 评论列表
   * @param {string} format - 导出格式 (json, csv)
   * @returns {string} 导出的数据
   */
  exportComments(comments, format = 'json') {
    if (format === 'json') {
      return JSON.stringify(comments, null, 2)
    } else if (format === 'csv') {
      const headers = ['ID', '用户', '内容', '点赞数', '回复数', '创建时间']
      const rows = comments.map(comment => [
        comment.id,
        comment.user?.username || '未知用户',
        comment.content.replace(/"/g, '""'), // 转义双引号
        comment.like_count,
        comment.reply_count,
        comment.created_at
      ])

      const csvContent = [
        headers.join(','),
        ...rows.map(row => row.map(cell => `"${cell}"`).join(','))
      ].join('\n')

      return csvContent
    }

    throw new Error('不支持的导出格式')
  }
}

// 创建单例实例
const commentService = new CommentService()

export default commentService