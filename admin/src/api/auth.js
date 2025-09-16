import request from './request'

// 管理员登录
export const login = (data) => {
  return request({
    url: '/auth/admin/login',
    method: 'post',
    data
  })
}

// 管理员登出
export const logout = () => {
  return request({
    url: '/auth/admin/logout',
    method: 'post'
  })
}

// 获取当前用户信息
export const getUserInfo = () => {
  return request({
    url: '/auth/admin/info',
    method: 'get'
  })
}

// 修改密码
export const changePassword = (data) => {
  return request({
    url: '/auth/admin/change-password',
    method: 'post',
    data
  })
}