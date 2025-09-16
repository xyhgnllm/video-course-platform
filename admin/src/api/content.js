import request from './request'

// ==================== 分类管理 ====================

// 获取分类列表
export const getCategoryList = (params) => {
  return request({
    url: '/admin/categories',
    method: 'get',
    params
  })
}

// 获取分类详情
export const getCategoryDetail = (id) => {
  return request({
    url: `/admin/categories/${id}`,
    method: 'get'
  })
}

// 创建分类
export const createCategory = (data) => {
  return request({
    url: '/admin/categories',
    method: 'post',
    data
  })
}

// 更新分类
export const updateCategory = (id, data) => {
  return request({
    url: `/admin/categories/${id}`,
    method: 'put',
    data
  })
}

// 删除分类
export const deleteCategory = (id) => {
  return request({
    url: `/admin/categories/${id}`,
    method: 'delete'
  })
}

// 激活/停用分类
export const toggleCategoryStatus = (id, isActive) => {
  return request({
    url: `/admin/categories/${id}/${isActive ? 'activate' : 'deactivate'}`,
    method: 'post'
  })
}

// 获取分类树
export const getCategoryTree = () => {
  return request({
    url: '/categories/tree',
    method: 'get'
  })
}

// ==================== 课程管理 ====================

// 获取课程列表
export const getCourseList = (params) => {
  return request({
    url: '/admin/courses',
    method: 'get',
    params
  })
}

// 获取课程详情
export const getCourseDetail = (id) => {
  return request({
    url: `/admin/courses/${id}`,
    method: 'get'
  })
}

// 创建课程
export const createCourse = (data) => {
  return request({
    url: '/admin/courses',
    method: 'post',
    data
  })
}

// 更新课程
export const updateCourse = (id, data) => {
  return request({
    url: `/admin/courses/${id}`,
    method: 'put',
    data
  })
}

// 删除课程
export const deleteCourse = (id) => {
  return request({
    url: `/admin/courses/${id}`,
    method: 'delete'
  })
}

// 发布/下架课程
export const toggleCoursePublish = (id, isPublished) => {
  return request({
    url: `/admin/courses/${id}/${isPublished ? 'publish' : 'unpublish'}`,
    method: 'post'
  })
}

// 归档课程
export const archiveCourse = (id) => {
  return request({
    url: `/admin/courses/${id}/archive`,
    method: 'post'
  })
}

// 批量操作课程
export const batchOperateCourses = (data) => {
  return request({
    url: '/admin/courses/batch',
    method: 'post',
    data
  })
}

// ==================== 课时管理 ====================

// 获取课时列表
export const getLessonList = (params) => {
  return request({
    url: '/admin/lessons',
    method: 'get',
    params
  })
}

// 根据课程获取课时列表
export const getLessonsByCourse = (courseId) => {
  return request({
    url: `/lessons/course/${courseId}`,
    method: 'get'
  })
}

// 获取课时详情
export const getLessonDetail = (id) => {
  return request({
    url: `/admin/lessons/${id}`,
    method: 'get'
  })
}

// 创建课时
export const createLesson = (data) => {
  return request({
    url: '/admin/lessons',
    method: 'post',
    data
  })
}

// 更新课时
export const updateLesson = (id, data) => {
  return request({
    url: `/admin/lessons/${id}`,
    method: 'put',
    data
  })
}

// 删除课时
export const deleteLesson = (id) => {
  return request({
    url: `/admin/lessons/${id}`,
    method: 'delete'
  })
}

// 发布/下架课时
export const toggleLessonPublish = (id, isPublished) => {
  return request({
    url: `/admin/lessons/${id}/${isPublished ? 'publish' : 'unpublish'}`,
    method: 'post'
  })
}

// 更新课时排序
export const updateLessonOrder = (data) => {
  return request({
    url: '/admin/lessons/order',
    method: 'post',
    data
  })
}

// ==================== 文件上传 ====================

// 上传图片
export const uploadImage = (file, onProgress) => {
  const formData = new FormData()
  formData.append('file', file)
  
  return request({
    url: '/upload/image',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    onUploadProgress: onProgress
  })
}

// 上传视频
export const uploadVideo = (file, onProgress) => {
  const formData = new FormData()
  formData.append('file', file)
  
  return request({
    url: '/upload/video',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    onUploadProgress: onProgress,
    timeout: 300000 // 5分钟超时
  })
}

// 上传文档
export const uploadDocument = (file, onProgress) => {
  const formData = new FormData()
  formData.append('file', file)
  
  return request({
    url: '/upload/document',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    onUploadProgress: onProgress
  })
}

// 删除文件
export const deleteFile = (fileUrl) => {
  return request({
    url: '/upload/delete',
    method: 'post',
    data: { file_url: fileUrl }
  })
}