import request from './request'

// ==================== 用户管理 ====================

// 获取用户列表
export const getUserList = (params) => {
  return request({
    url: '/admin/users',
    method: 'get',
    params
  })
}

// 获取用户详情
export const getUserDetail = (id) => {
  return request({
    url: `/admin/users/${id}`,
    method: 'get'
  })
}

// 创建用户
export const createUser = (data) => {
  return request({
    url: '/admin/users',
    method: 'post',
    data
  })
}

// 更新用户
export const updateUser = (id, data) => {
  return request({
    url: `/admin/users/${id}`,
    method: 'put',
    data
  })
}

// 删除用户
export const deleteUser = (id) => {
  return request({
    url: `/admin/users/${id}`,
    method: 'delete'
  })
}

// 批量操作用户
export const batchOperateUsers = (data) => {
  return request({
    url: '/admin/users/batch',
    method: 'post',
    data
  })
}

// 重置用户密码
export const resetUserPassword = (id, data) => {
  return request({
    url: `/admin/users/${id}/reset-password`,
    method: 'post',
    data
  })
}

// 切换用户状态
export const toggleUserStatus = (id, isActive) => {
  return request({
    url: `/admin/users/${id}/${isActive ? 'activate' : 'deactivate'}`,
    method: 'post'
  })
}

// ==================== 用户分组管理 ====================

// 获取用户分组列表
export const getUserGroupList = (params) => {
  return request({
    url: '/user-groups',
    method: 'get',
    params
  })
}

// 获取用户分组详情
export const getUserGroupDetail = (id) => {
  return request({
    url: `/user-groups/${id}`,
    method: 'get'
  })
}

// 创建用户分组
export const createUserGroup = (data) => {
  return request({
    url: '/user-groups',
    method: 'post',
    data
  })
}

// 更新用户分组
export const updateUserGroup = (id, data) => {
  return request({
    url: `/user-groups/${id}`,
    method: 'put',
    data
  })
}

// 删除用户分组
export const deleteUserGroup = (id) => {
  return request({
    url: `/user-groups/${id}`,
    method: 'delete'
  })
}

// 获取分组成员
export const getGroupMembers = (id, params) => {
  return request({
    url: `/user-groups/${id}/members`,
    method: 'get',
    params
  })
}

// 添加用户到分组
export const addUserToGroup = (data) => {
  return request({
    url: '/user-groups/members',
    method: 'post',
    data
  })
}

// 从分组移除用户
export const removeUserFromGroup = (data) => {
  return request({
    url: '/user-groups/members',
    method: 'delete',
    data
  })
}

// 批量添加用户到分组
export const batchAddUsersToGroup = (data) => {
  return request({
    url: '/user-groups/members/batch-add',
    method: 'post',
    data
  })
}

// 批量移除用户从分组
export const batchRemoveUsersFromGroup = (data) => {
  return request({
    url: '/user-groups/members/batch-remove',
    method: 'post',
    data
  })
}

// ==================== 用户标签管理 ====================

// 获取用户标签列表
export const getUserTagList = (params) => {
  return request({
    url: '/user-tags',
    method: 'get',
    params
  })
}

// 获取用户标签详情
export const getUserTagDetail = (id) => {
  return request({
    url: `/user-tags/${id}`,
    method: 'get'
  })
}

// 创建用户标签
export const createUserTag = (data) => {
  return request({
    url: '/user-tags',
    method: 'post',
    data
  })
}

// 更新用户标签
export const updateUserTag = (id, data) => {
  return request({
    url: `/user-tags/${id}`,
    method: 'put',
    data
  })
}

// 删除用户标签
export const deleteUserTag = (id) => {
  return request({
    url: `/user-tags/${id}`,
    method: 'delete'
  })
}

// 获取标签用户
export const getTagUsers = (id, params) => {
  return request({
    url: `/user-tags/${id}/users`,
    method: 'get',
    params
  })
}

// 添加标签到用户
export const addTagToUser = (data) => {
  return request({
    url: '/user-tags/users',
    method: 'post',
    data
  })
}

// 从用户移除标签
export const removeTagFromUser = (data) => {
  return request({
    url: '/user-tags/users',
    method: 'delete',
    data
  })
}

// 批量添加标签到用户
export const batchAddTagsToUser = (data) => {
  return request({
    url: '/user-tags/users/batch-add',
    method: 'post',
    data
  })
}

// 批量移除用户标签
export const batchRemoveTagsFromUser = (data) => {
  return request({
    url: '/user-tags/users/batch-remove',
    method: 'post',
    data
  })
}

// ==================== 角色管理 ====================

// 获取角色列表
export const getRoleList = () => {
  return request({
    url: '/admin/roles',
    method: 'get'
  })
}

// 获取角色权限
export const getRolePermissions = (role) => {
  return request({
    url: `/admin/roles/${role}/permissions`,
    method: 'get'
  })
}

// 更新角色权限
export const updateRolePermissions = (role, data) => {
  return request({
    url: `/admin/roles/${role}/permissions`,
    method: 'put',
    data
  })
}

// ==================== 权限管理 ====================

// 获取权限列表
export const getPermissionList = () => {
  return request({
    url: '/admin/permissions',
    method: 'get'
  })
}

// 获取用户权限
export const getUserPermissions = (userId) => {
  return request({
    url: `/admin/users/${userId}/permissions`,
    method: 'get'
  })
}

// 更新用户权限
export const updateUserPermissions = (userId, data) => {
  return request({
    url: `/admin/users/${userId}/permissions`,
    method: 'put',
    data
  })
}

// 获取权限配置列表
export const getPermissionConfigList = (params) => {
  return request({
    url: '/admin/permissions/configs',
    method: 'get',
    params
  })
}

// 创建权限配置
export const createPermissionConfig = (data) => {
  return request({
    url: '/admin/permissions/configs',
    method: 'post',
    data
  })
}

// 更新权限配置
export const updatePermissionConfig = (id, data) => {
  return request({
    url: `/admin/permissions/configs/${id}`,
    method: 'put',
    data
  })
}

// 删除权限配置
export const deletePermissionConfig = (id) => {
  return request({
    url: `/admin/permissions/configs/${id}`,
    method: 'delete'
  })
}

// 批量授权
export const batchGrantPermissions = (data) => {
  return request({
    url: '/admin/permissions/batch/grant',
    method: 'post',
    data
  })
}

// 批量撤销权限
export const batchRevokePermissions = (data) => {
  return request({
    url: '/admin/permissions/batch/revoke',
    method: 'post',
    data
  })
}

// ==================== 统计信息 ====================

// 获取用户统计
export const getUserStats = () => {
  return request({
    url: '/admin/users/stats',
    method: 'get'
  })
}

// 获取分组统计
export const getGroupStats = () => {
  return request({
    url: '/user-groups/stats',
    method: 'get'
  })
}

// 获取标签统计
export const getTagStats = () => {
  return request({
    url: '/user-tags/stats',
    method: 'get'
  })
}