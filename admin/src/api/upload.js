import request from '@/utils/request'

// 获取上传凭证
export function getUploadToken(type) {
  return request({
    url: '/upload/token',
    method: 'get',
    params: { type }
  })
}

// 上传视频
export function uploadVideo(formData) {
  return request({
    url: '/upload/video',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

// 上传图片
export function uploadImage(formData) {
  return request({
    url: '/upload/image',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

// 上传文档
export function uploadDocument(formData) {
  return request({
    url: '/upload/document',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

// 删除文件
export function deleteFile(key) {
  return request({
    url: `/upload/file/${key}`,
    method: 'delete'
  })
}

// 获取视频播放URL
export function getVideoPlayURL(key) {
  return request({
    url: `/upload/video/${key}/play-url`,
    method: 'get'
  })
}

// 处理视频
export function processVideo(key, options) {
  return request({
    url: `/upload/video/${key}/process`,
    method: 'post',
    data: options
  })
}