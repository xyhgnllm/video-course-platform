<template>
  <div class="file-upload">
    <el-upload
      ref="uploadRef"
      :action="uploadUrl"
      :headers="uploadHeaders"
      :data="uploadData"
      :before-upload="beforeUpload"
      :on-success="handleSuccess"
      :on-error="handleError"
      :on-progress="handleProgress"
      :file-list="fileList"
      :accept="acceptTypes"
      :multiple="multiple"
      :limit="limit"
      :show-file-list="showFileList"
      :drag="drag"
      :disabled="disabled"
    >
      <template v-if="drag">
        <div class="upload-dragger">
          <el-icon class="upload-icon"><UploadFilled /></el-icon>
          <div class="upload-text">
            将文件拖到此处，或<em>点击上传</em>
          </div>
          <div class="upload-hint">{{ uploadHint }}</div>
        </div>
      </template>
      <template v-else>
        <el-button type="primary" :loading="uploading">
          <el-icon><Upload /></el-icon>
          {{ uploadText }}
        </el-button>
      </template>
    </el-upload>

    <!-- 上传进度 -->
    <div v-if="uploading && showProgress" class="upload-progress">
      <el-progress 
        :percentage="uploadProgress" 
        :status="progressStatus"
        :stroke-width="6"
      />
      <div class="progress-text">{{ progressText }}</div>
    </div>

    <!-- 文件预览 -->
    <div v-if="previewVisible" class="file-preview">
      <el-dialog v-model="previewVisible" title="文件预览" width="60%">
        <div v-if="previewType === 'image'" class="image-preview">
          <img :src="previewUrl" alt="预览图片" style="max-width: 100%;" />
        </div>
        <div v-else-if="previewType === 'video'" class="video-preview">
          <video :src="previewUrl" controls style="max-width: 100%;" />
        </div>
        <div v-else class="file-info">
          <p>文件名: {{ previewFile.name }}</p>
          <p>文件大小: {{ formatFileSize(previewFile.size) }}</p>
          <p>上传时间: {{ formatTime(previewFile.uploadTime) }}</p>
        </div>
      </el-dialog>
    </div>
  </div>
</template>

<script>
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Upload, UploadFilled } from '@element-plus/icons-vue'
import { getUploadToken } from '@/api/upload'
import { useAuthStore } from '@/stores/auth'

export default {
  name: 'FileUpload',
  components: {
    Upload,
    UploadFilled
  },
  props: {
    // 文件类型: video, image, document
    fileType: {
      type: String,
      default: 'image',
      validator: (value) => ['video', 'image', 'document'].includes(value)
    },
    // 是否支持多文件上传
    multiple: {
      type: Boolean,
      default: false
    },
    // 文件数量限制
    limit: {
      type: Number,
      default: 1
    },
    // 是否显示文件列表
    showFileList: {
      type: Boolean,
      default: true
    },
    // 是否支持拖拽上传
    drag: {
      type: Boolean,
      default: false
    },
    // 是否禁用
    disabled: {
      type: Boolean,
      default: false
    },
    // 是否显示上传进度
    showProgress: {
      type: Boolean,
      default: true
    },
    // 自定义上传数据
    customData: {
      type: Object,
      default: () => ({})
    }
  },
  emits: ['success', 'error', 'progress', 'change'],
  setup(props, { emit }) {
    const authStore = useAuthStore()
    const uploadRef = ref()
    
    // 上传状态
    const uploading = ref(false)
    const uploadProgress = ref(0)
    const progressStatus = ref('')
    const progressText = ref('')
    
    // 文件列表
    const fileList = ref([])
    
    // 预览相关
    const previewVisible = ref(false)
    const previewUrl = ref('')
    const previewType = ref('')
    const previewFile = ref({})

    // 计算属性
    const uploadUrl = computed(() => {
      return `/api/upload/${props.fileType}`
    })

    const uploadHeaders = computed(() => {
      return {
        'Authorization': `Bearer ${authStore.token}`
      }
    })

    const uploadData = computed(() => {
      return {
        ...props.customData
      }
    })

    const acceptTypes = computed(() => {
      const types = {
        video: '.mp4,.avi,.mov,.wmv,.flv,.webm,.m4v',
        image: '.jpg,.jpeg,.png,.gif,.bmp,.webp',
        document: '.pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.txt'
      }
      return types[props.fileType] || ''
    })

    const uploadText = computed(() => {
      const texts = {
        video: '上传视频',
        image: '上传图片',
        document: '上传文档'
      }
      return texts[props.fileType] || '上传文件'
    })

    const uploadHint = computed(() => {
      const hints = {
        video: '支持 MP4、AVI、MOV 等格式，单个文件不超过 500MB',
        image: '支持 JPG、PNG、GIF 等格式，单个文件不超过 10MB',
        document: '支持 PDF、DOC、XLS 等格式，单个文件不超过 50MB'
      }
      return hints[props.fileType] || ''
    })

    // 上传前检查
    const beforeUpload = async (file) => {
      try {
        // 获取上传凭证
        const tokenResponse = await getUploadToken(props.fileType)
        const token = tokenResponse.data

        // 检查文件大小
        if (file.size > token.max_size) {
          ElMessage.error(`文件大小不能超过 ${formatFileSize(token.max_size)}`)
          return false
        }

        // 检查文件类型
        const fileExt = file.name.split('.').pop().toLowerCase()
        if (!token.allowed_types.includes(fileExt)) {
          ElMessage.error(`不支持的文件类型: ${fileExt}`)
          return false
        }

        uploading.value = true
        uploadProgress.value = 0
        progressStatus.value = 'active'
        progressText.value = '准备上传...'

        return true
      } catch (error) {
        ElMessage.error('获取上传凭证失败')
        return false
      }
    }

    // 上传成功
    const handleSuccess = (response, file) => {
      uploading.value = false
      uploadProgress.value = 100
      progressStatus.value = 'success'
      progressText.value = '上传完成'

      if (response.code === 200) {
        ElMessage.success(response.message || '上传成功')
        
        // 添加到文件列表
        const uploadedFile = {
          name: file.name,
          size: file.size,
          url: response.data.url,
          cdnUrl: response.data.cdn_url,
          key: response.data.key,
          uploadTime: new Date()
        }
        
        fileList.value.push(uploadedFile)
        emit('success', uploadedFile, response)
        emit('change', fileList.value)
      } else {
        ElMessage.error(response.message || '上传失败')
        emit('error', response)
      }
    }

    // 上传失败
    const handleError = (error, file) => {
      uploading.value = false
      progressStatus.value = 'exception'
      progressText.value = '上传失败'
      
      ElMessage.error('上传失败，请重试')
      emit('error', error, file)
    }

    // 上传进度
    const handleProgress = (event, file) => {
      uploadProgress.value = Math.round(event.percent)
      progressText.value = `上传中... ${uploadProgress.value}%`
      emit('progress', event, file)
    }

    // 预览文件
    const previewFile = (file) => {
      previewFile.value = file
      previewUrl.value = file.url || file.cdnUrl
      
      if (file.name.match(/\.(jpg|jpeg|png|gif|bmp|webp)$/i)) {
        previewType.value = 'image'
      } else if (file.name.match(/\.(mp4|avi|mov|wmv|flv|webm|m4v)$/i)) {
        previewType.value = 'video'
      } else {
        previewType.value = 'other'
      }
      
      previewVisible.value = true
    }

    // 删除文件
    const removeFile = (file) => {
      const index = fileList.value.findIndex(f => f.key === file.key)
      if (index > -1) {
        fileList.value.splice(index, 1)
        emit('change', fileList.value)
      }
    }

    // 清空文件列表
    const clearFiles = () => {
      fileList.value = []
      uploadRef.value?.clearFiles()
      emit('change', fileList.value)
    }

    // 格式化文件大小
    const formatFileSize = (size) => {
      if (size < 1024) {
        return size + ' B'
      } else if (size < 1024 * 1024) {
        return (size / 1024).toFixed(1) + ' KB'
      } else if (size < 1024 * 1024 * 1024) {
        return (size / 1024 / 1024).toFixed(1) + ' MB'
      } else {
        return (size / 1024 / 1024 / 1024).toFixed(1) + ' GB'
      }
    }

    // 格式化时间
    const formatTime = (time) => {
      return new Date(time).toLocaleString('zh-CN')
    }

    return {
      uploadRef,
      uploading,
      uploadProgress,
      progressStatus,
      progressText,
      fileList,
      previewVisible,
      previewUrl,
      previewType,
      previewFile,
      uploadUrl,
      uploadHeaders,
      uploadData,
      acceptTypes,
      uploadText,
      uploadHint,
      beforeUpload,
      handleSuccess,
      handleError,
      handleProgress,
      previewFile,
      removeFile,
      clearFiles,
      formatFileSize,
      formatTime
    }
  }
}
</script>

<style scoped>
.file-upload {
  width: 100%;
}

.upload-dragger {
  padding: 40px;
  text-align: center;
  border: 2px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  transition: border-color 0.3s;
}

.upload-dragger:hover {
  border-color: #409EFF;
}

.upload-icon {
  font-size: 48px;
  color: #c0c4cc;
  margin-bottom: 16px;
}

.upload-text {
  font-size: 16px;
  color: #606266;
  margin-bottom: 8px;
}

.upload-text em {
  color: #409EFF;
  font-style: normal;
}

.upload-hint {
  font-size: 12px;
  color: #909399;
}

.upload-progress {
  margin-top: 16px;
}

.progress-text {
  text-align: center;
  margin-top: 8px;
  font-size: 12px;
  color: #909399;
}

.file-preview {
  text-align: center;
}

.image-preview img,
.video-preview video {
  max-width: 100%;
  max-height: 500px;
}

.file-info {
  text-align: left;
  padding: 20px;
}

.file-info p {
  margin: 8px 0;
  font-size: 14px;
}
</style>