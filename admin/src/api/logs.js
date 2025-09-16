import request from '@/utils/request'

// 获取系统日志
export function getSystemLogs(params) {
  return request({
    url: '/admin/logs/system',
    method: 'get',
    params
  })
}

// 获取用户活动日志
export function getUserActivityLogs(params) {
  return request({
    url: '/admin/logs/user-activity',
    method: 'get',
    params
  })
}

// 获取操作日志
export function getOperationLogs(params) {
  return request({
    url: '/admin/logs/operation',
    method: 'get',
    params
  })
}

// 导出日志
export function exportLogs(params) {
  return request({
    url: '/admin/logs/export',
    method: 'get',
    params,
    responseType: 'blob'
  })
}