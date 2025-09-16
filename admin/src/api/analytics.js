import request from './request'

// ==================== 数据统计 ====================

// 获取仪表盘统计数据
export const getDashboardStats = () => {
  return request({
    url: '/admin/analytics/dashboard',
    method: 'get'
  })
}

// 获取用户统计
export const getUserAnalytics = (params) => {
  return request({
    url: '/admin/analytics/users',
    method: 'get',
    params
  })
}

// 获取课程统计
export const getCourseAnalytics = (params) => {
  return request({
    url: '/admin/analytics/courses',
    method: 'get',
    params
  })
}

// 获取学习统计
export const getLearningAnalytics = (params) => {
  return request({
    url: '/admin/analytics/learning',
    method: 'get',
    params
  })
}

// 获取收入统计
export const getRevenueAnalytics = (params) => {
  return request({
    url: '/admin/analytics/revenue',
    method: 'get',
    params
  })
}

// 获取访问统计
export const getVisitAnalytics = (params) => {
  return request({
    url: '/admin/analytics/visits',
    method: 'get',
    params
  })
}

// 获取搜索统计
export const getSearchAnalytics = (params) => {
  return request({
    url: '/admin/analytics/search',
    method: 'get',
    params
  })
}

// 获取实时统计
export const getRealTimeStats = () => {
  return request({
    url: '/admin/analytics/realtime',
    method: 'get'
  })
}

// 获取趋势数据
export const getTrendData = (params) => {
  return request({
    url: '/admin/analytics/trends',
    method: 'get',
    params
  })
}

// 获取热门内容
export const getPopularContent = (params) => {
  return request({
    url: '/admin/analytics/popular',
    method: 'get',
    params
  })
}

// 获取用户行为分析
export const getUserBehavior = (params) => {
  return request({
    url: '/admin/analytics/behavior',
    method: 'get',
    params
  })
}

// 获取转化漏斗
export const getConversionFunnel = (params) => {
  return request({
    url: '/admin/analytics/funnel',
    method: 'get',
    params
  })
}

// 导出统计报告
export const exportReport = (params) => {
  return request({
    url: '/admin/analytics/export',
    method: 'post',
    data: params,
    responseType: 'blob'
  })
}

// ==================== 日志管理 ====================

// 获取系统日志
export const getSystemLogs = (params) => {
  return request({
    url: '/admin/logs/system',
    method: 'get',
    params
  })
}

// 获取操作日志
export const getOperationLogs = (params) => {
  return request({
    url: '/admin/logs/operations',
    method: 'get',
    params
  })
}

// 获取错误日志
export const getErrorLogs = (params) => {
  return request({
    url: '/admin/logs/errors',
    method: 'get',
    params
  })
}

// 获取访问日志
export const getAccessLogs = (params) => {
  return request({
    url: '/admin/logs/access',
    method: 'get',
    params
  })
}

// 获取安全日志
export const getSecurityLogs = (params) => {
  return request({
    url: '/admin/logs/security',
    method: 'get',
    params
  })
}

// 获取API日志
export const getApiLogs = (params) => {
  return request({
    url: '/admin/logs/api',
    method: 'get',
    params
  })
}

// 搜索日志
export const searchLogs = (params) => {
  return request({
    url: '/admin/logs/search',
    method: 'get',
    params
  })
}

// 导出日志
export const exportLogs = (params) => {
  return request({
    url: '/admin/logs/export',
    method: 'post',
    data: params,
    responseType: 'blob'
  })
}

// 清理日志
export const cleanLogs = (params) => {
  return request({
    url: '/admin/logs/clean',
    method: 'post',
    data: params
  })
}

// ==================== 系统监控 ====================

// 获取系统状态
export const getSystemStatus = () => {
  return request({
    url: '/admin/monitor/status',
    method: 'get'
  })
}

// 获取性能指标
export const getPerformanceMetrics = (params) => {
  return request({
    url: '/admin/monitor/performance',
    method: 'get',
    params
  })
}

// 获取服务器信息
export const getServerInfo = () => {
  return request({
    url: '/admin/monitor/server',
    method: 'get'
  })
}

// 获取数据库状态
export const getDatabaseStatus = () => {
  return request({
    url: '/admin/monitor/database',
    method: 'get'
  })
}

// 获取缓存状态
export const getCacheStatus = () => {
  return request({
    url: '/admin/monitor/cache',
    method: 'get'
  })
}

// 获取队列状态
export const getQueueStatus = () => {
  return request({
    url: '/admin/monitor/queue',
    method: 'get'
  })
}

// 获取存储状态
export const getStorageStatus = () => {
  return request({
    url: '/admin/monitor/storage',
    method: 'get'
  })
}

// 获取网络状态
export const getNetworkStatus = () => {
  return request({
    url: '/admin/monitor/network',
    method: 'get'
  })
}

// 获取告警信息
export const getAlerts = (params) => {
  return request({
    url: '/admin/monitor/alerts',
    method: 'get',
    params
  })
}

// 创建告警规则
export const createAlertRule = (data) => {
  return request({
    url: '/admin/monitor/alerts/rules',
    method: 'post',
    data
  })
}

// 更新告警规则
export const updateAlertRule = (id, data) => {
  return request({
    url: `/admin/monitor/alerts/rules/${id}`,
    method: 'put',
    data
  })
}

// 删除告警规则
export const deleteAlertRule = (id) => {
  return request({
    url: `/admin/monitor/alerts/rules/${id}`,
    method: 'delete'
  })
}

// 确认告警
export const acknowledgeAlert = (id) => {
  return request({
    url: `/admin/monitor/alerts/${id}/acknowledge`,
    method: 'post'
  })
}

// 健康检查
export const healthCheck = () => {
  return request({
    url: '/admin/monitor/health',
    method: 'get'
  })
}