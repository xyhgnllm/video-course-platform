import request from '@/utils/request'

// 获取仪表板统计数据
export function getDashboardStats() {
  return request({
    url: '/admin/statistics/dashboard',
    method: 'get'
  })
}

// 获取用户统计数据
export function getUserStats(days = 30) {
  return request({
    url: '/admin/statistics/users',
    method: 'get',
    params: { days }
  })
}

// 获取课程统计数据
export function getCourseStats(days = 30) {
  return request({
    url: '/admin/statistics/courses',
    method: 'get',
    params: { days }
  })
}

// 获取系统统计数据
export function getSystemStats() {
  return request({
    url: '/admin/statistics/system',
    method: 'get'
  })
}