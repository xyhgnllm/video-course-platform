import api from './api'

/**
 * 收藏服务
 */
class FavoriteService {
  constructor() {
    this.favoriteCache = new Map() // 缓存收藏状态
    this.folderCache = new Map()   // 缓存文件夹信息
  }

  /**
   * 添加收藏
   * @param {Object} favoriteData - 收藏数据
   * @returns {Promise<Object>} 收藏记录
   */
  async addFavorite(favoriteData) {
    try {
      const response = await api.post('/favorites', favoriteData)
      
      // 更新缓存
      const cacheKey = `${favoriteData.item_type}_${favoriteData.item_id}`
      this.favoriteCache.set(cacheKey, true)
      
      return response.data
    } catch (error) {
      console.error('添加收藏失败:', error)
      throw new Error('添加收藏失败，请稍后重试')
    }
  }

  /**
   * 取消收藏
   * @param {string} itemType - 项目类型
   * @param {number} itemId - 项目ID
   * @returns {Promise<boolean>} 是否取消成功
   */
  async removeFavorite(itemType, itemId) {
    try {
      await api.delete('/favorites', {
        params: {
          item_type: itemType,
          item_id: itemId
        }
      })
      
      // 更新缓存
      const cacheKey = `${itemType}_${itemId}`
      this.favoriteCache.set(cacheKey, false)
      
      return true
    } catch (error) {
      console.error('取消收藏失败:', error)
      throw new Error('取消收藏失败')
    }
  }

  /**
   * 切换收藏状态
   * @param {string} itemType - 项目类型
   * @param {number} itemId - 项目ID
   * @param {Object} extraData - 额外数据（文件夹ID、标签等）
   * @returns {Promise<boolean>} 收藏后的状态
   */
  async toggleFavorite(itemType, itemId, extraData = {}) {
    try {
      const isFavorited = await this.isFavorited(itemType, itemId)
      
      if (isFavorited) {
        await this.removeFavorite(itemType, itemId)
        return false
      } else {
        await this.addFavorite({
          item_type: itemType,
          item_id: itemId,
          ...extraData
        })
        return true
      }
    } catch (error) {
      console.error('切换收藏状态失败:', error)
      throw new Error('操作失败，请稍后重试')
    }
  }

  /**
   * 检查是否已收藏
   * @param {string} itemType - 项目类型
   * @param {number} itemId - 项目ID
   * @returns {Promise<boolean>} 是否已收藏
   */
  async isFavorited(itemType, itemId) {
    const cacheKey = `${itemType}_${itemId}`
    
    // 先检查缓存
    if (this.favoriteCache.has(cacheKey)) {
      return this.favoriteCache.get(cacheKey)
    }

    try {
      // 通过获取收藏列表来检查
      const favorites = await this.getUserFavorites({ 
        item_type: itemType,
        page_size: 1000 // 获取足够多的数据来检查
      })
      
      const isFavorited = favorites.some(fav => 
        fav.item_type === itemType && fav.item_id === itemId
      )
      
      // 更新缓存
      this.favoriteCache.set(cacheKey, isFavorited)
      
      return isFavorited
    } catch (error) {
      console.error('检查收藏状态失败:', error)
      return false
    }
  }

  /**
   * 获取用户收藏列表
   * @param {Object} params - 查询参数
   * @returns {Promise<Array>} 收藏列表
   */
  async getUserFavorites(params = {}) {
    try {
      const response = await api.get('/favorites', { params })
      return response.data
    } catch (error) {
      console.error('获取收藏列表失败:', error)
      throw new Error('获取收藏列表失败')
    }
  }

  /**
   * 更新收藏信息
   * @param {number} favoriteId - 收藏ID
   * @param {Object} updateData - 更新数据
   * @returns {Promise<Object>} 更新后的收藏
   */
  async updateFavorite(favoriteId, updateData) {
    try {
      const response = await api.put(`/favorites/${favoriteId}`, updateData)
      return response.data
    } catch (error) {
      console.error('更新收藏失败:', error)
      throw new Error('更新收藏失败')
    }
  }

  /**
   * 移动收藏到文件夹
   * @param {number} favoriteId - 收藏ID
   * @param {number} folderId - 目标文件夹ID
   * @returns {Promise<boolean>} 是否移动成功
   */
  async moveFavoriteToFolder(favoriteId, folderId) {
    try {
      await api.post(`/favorites/${favoriteId}/move`, {
        folder_id: folderId
      })
      return true
    } catch (error) {
      console.error('移动收藏失败:', error)
      throw new Error('移动收藏失败')
    }
  }

  /**
   * 批量移动收藏
   * @param {Array} favoriteIds - 收藏ID列表
   * @param {number} folderId - 目标文件夹ID
   * @returns {Promise<boolean>} 是否移动成功
   */
  async batchMoveFavorites(favoriteIds, folderId) {
    try {
      const promises = favoriteIds.map(id => this.moveFavoriteToFolder(id, folderId))
      await Promise.all(promises)
      return true
    } catch (error) {
      console.error('批量移动收藏失败:', error)
      throw new Error('批量移动收藏失败')
    }
  }

  /**
   * 获取收藏统计
   * @returns {Promise<Object>} 统计数据
   */
  async getFavoriteStats() {
    try {
      const response = await api.get('/favorites/stats')
      return response.data
    } catch (error) {
      console.error('获取收藏统计失败:', error)
      throw new Error('获取收藏统计失败')
    }
  }

  // 收藏夹管理

  /**
   * 创建收藏夹
   * @param {Object} folderData - 文件夹数据
   * @returns {Promise<Object>} 创建的文件夹
   */
  async createFolder(folderData) {
    try {
      const response = await api.post('/favorite-folders', folderData)
      
      // 清除文件夹缓存
      this.folderCache.clear()
      
      return response.data
    } catch (error) {
      console.error('创建收藏夹失败:', error)
      throw new Error('创建收藏夹失败')
    }
  }

  /**
   * 更新收藏夹
   * @param {number} folderId - 文件夹ID
   * @param {Object} folderData - 更新数据
   * @returns {Promise<Object>} 更新后的文件夹
   */
  async updateFolder(folderId, folderData) {
    try {
      const response = await api.put(`/favorite-folders/${folderId}`, folderData)
      
      // 更新缓存
      this.folderCache.set(folderId, response.data)
      
      return response.data
    } catch (error) {
      console.error('更新收藏夹失败:', error)
      throw new Error('更新收藏夹失败')
    }
  }

  /**
   * 删除收藏夹
   * @param {number} folderId - 文件夹ID
   * @returns {Promise<boolean>} 是否删除成功
   */
  async deleteFolder(folderId) {
    try {
      await api.delete(`/favorite-folders/${folderId}`)
      
      // 清除缓存
      this.folderCache.delete(folderId)
      
      return true
    } catch (error) {
      console.error('删除收藏夹失败:', error)
      throw new Error('删除收藏夹失败')
    }
  }

  /**
   * 获取用户收藏夹列表
   * @returns {Promise<Array>} 收藏夹列表
   */
  async getUserFolders() {
    try {
      const response = await api.get('/favorite-folders')
      
      // 更新缓存
      response.data.forEach(folder => {
        this.folderCache.set(folder.id, folder)
      })
      
      return response.data
    } catch (error) {
      console.error('获取收藏夹列表失败:', error)
      throw new Error('获取收藏夹列表失败')
    }
  }

  /**
   * 获取文件夹及其收藏内容
   * @param {number} folderId - 文件夹ID
   * @returns {Promise<Object>} 文件夹详情
   */
  async getFolderWithFavorites(folderId) {
    try {
      const response = await api.get(`/favorite-folders/${folderId}`)
      return response.data
    } catch (error) {
      console.error('获取文件夹详情失败:', error)
      throw new Error('获取文件夹详情失败')
    }
  }

  // 辅助方法

  /**
   * 清除收藏缓存
   */
  clearFavoriteCache() {
    this.favoriteCache.clear()
  }

  /**
   * 清除文件夹缓存
   */
  clearFolderCache() {
    this.folderCache.clear()
  }

  /**
   * 清除所有缓存
   */
  clearAllCache() {
    this.clearFavoriteCache()
    this.clearFolderCache()
  }

  /**
   * 获取项目类型显示名称
   * @param {string} itemType - 项目类型
   * @returns {string} 显示名称
   */
  getItemTypeDisplayName(itemType) {
    const names = {
      course: '课程',
      lesson: '课时',
      category: '分类',
      plan: '学习计划'
    }
    return names[itemType] || itemType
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
      plan: 'fas fa-calendar-alt'
    }
    return icons[itemType] || 'fas fa-star'
  }

  /**
   * 获取文件夹颜色选项
   * @returns {Array} 颜色选项
   */
  getFolderColorOptions() {
    return [
      { name: '蓝色', value: '#1890ff' },
      { name: '绿色', value: '#52c41a' },
      { name: '橙色', value: '#fa8c16' },
      { name: '红色', value: '#f5222d' },
      { name: '紫色', value: '#722ed1' },
      { name: '青色', value: '#13c2c2' },
      { name: '粉色', value: '#eb2f96' },
      { name: '灰色', value: '#8c8c8c' }
    ]
  }

  /**
   * 获取文件夹图标选项
   * @returns {Array} 图标选项
   */
  getFolderIconOptions() {
    return [
      { name: '星星', value: 'star' },
      { name: '文件夹', value: 'folder' },
      { name: '书籍', value: 'book' },
      { name: '心形', value: 'heart' },
      { name: '标签', value: 'tag' },
      { name: '收藏', value: 'bookmark' },
      { name: '目标', value: 'target' },
      { name: '火箭', value: 'rocket' }
    ]
  }

  /**
   * 按类型分组收藏
   * @param {Array} favorites - 收藏列表
   * @returns {Object} 分组后的收藏
   */
  groupFavoritesByType(favorites) {
    const grouped = {}
    
    favorites.forEach(favorite => {
      const type = favorite.item_type
      if (!grouped[type]) {
        grouped[type] = []
      }
      grouped[type].push(favorite)
    })
    
    return grouped
  }

  /**
   * 按文件夹分组收藏
   * @param {Array} favorites - 收藏列表
   * @returns {Object} 分组后的收藏
   */
  groupFavoritesByFolder(favorites) {
    const grouped = {}
    
    favorites.forEach(favorite => {
      const folderId = favorite.folder_id || 0
      if (!grouped[folderId]) {
        grouped[folderId] = []
      }
      grouped[folderId].push(favorite)
    })
    
    return grouped
  }

  /**
   * 搜索收藏
   * @param {Array} favorites - 收藏列表
   * @param {string} query - 搜索关键词
   * @returns {Array} 搜索结果
   */
  searchFavorites(favorites, query) {
    if (!query || !query.trim()) {
      return favorites
    }
    
    const searchTerm = query.toLowerCase().trim()
    
    return favorites.filter(favorite => {
      // 搜索标题
      if (favorite.course && favorite.course.title.toLowerCase().includes(searchTerm)) {
        return true
      }
      if (favorite.lesson && favorite.lesson.title.toLowerCase().includes(searchTerm)) {
        return true
      }
      
      // 搜索标签
      if (favorite.tags) {
        try {
          const tags = JSON.parse(favorite.tags)
          if (tags.some(tag => tag.toLowerCase().includes(searchTerm))) {
            return true
          }
        } catch (e) {
          // 忽略JSON解析错误
        }
      }
      
      // 搜索笔记
      if (favorite.notes && favorite.notes.toLowerCase().includes(searchTerm)) {
        return true
      }
      
      return false
    })
  }

  /**
   * 导出收藏数据
   * @param {Array} favorites - 收藏列表
   * @returns {string} JSON字符串
   */
  exportFavorites(favorites) {
    const exportData = {
      version: '1.0',
      exportTime: new Date().toISOString(),
      favorites: favorites.map(fav => ({
        item_type: fav.item_type,
        item_id: fav.item_id,
        title: fav.course?.title || fav.lesson?.title || '未知',
        tags: fav.tags,
        notes: fav.notes,
        created_at: fav.created_at
      }))
    }
    
    return JSON.stringify(exportData, null, 2)
  }

  /**
   * 导入收藏数据
   * @param {string} jsonData - JSON数据
   * @returns {Promise<boolean>} 是否导入成功
   */
  async importFavorites(jsonData) {
    try {
      const importData = JSON.parse(jsonData)
      
      if (!importData.favorites || !Array.isArray(importData.favorites)) {
        throw new Error('无效的导入数据格式')
      }
      
      const promises = importData.favorites.map(fav => 
        this.addFavorite({
          item_type: fav.item_type,
          item_id: fav.item_id,
          tags: fav.tags ? JSON.parse(fav.tags) : [],
          notes: fav.notes || ''
        }).catch(error => {
          console.warn('导入收藏项失败:', fav, error)
          return null
        })
      )
      
      await Promise.all(promises)
      
      // 清除缓存以刷新数据
      this.clearAllCache()
      
      return true
    } catch (error) {
      console.error('导入收藏数据失败:', error)
      throw new Error('导入收藏数据失败')
    }
  }
}

// 创建单例实例
const favoriteService = new FavoriteService()

export default favoriteService