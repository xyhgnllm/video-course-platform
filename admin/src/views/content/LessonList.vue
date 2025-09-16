<template>
  <div class="lesson-list">
    <div class="admin-card">
      <div class="admin-card-header">
        课时管理
        <span v-if="selectedCourse" class="course-info">
          - {{ selectedCourse.title }}
        </span>
      </div>
      <div class="admin-card-body">
        <!-- 搜索和操作栏 -->
        <div class="admin-actions">
          <el-select
            v-model="filterCourse"
            placeholder="选择课程"
            clearable
            filterable
            style="width: 250px"
            @change="handleCourseChange"
          >
            <el-option
              v-for="course in courseOptions"
              :key="course.id"
              :label="course.title"
              :value="course.id"
            />
          </el-select>
          
          <el-input
            v-model="searchQuery"
            placeholder="搜索课时标题"
            style="width: 200px"
            clearable
            @input="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          
          <el-button type="primary" :disabled="!filterCourse" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加课时
          </el-button>
          
          <el-button @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
          
          <el-button :disabled="!filterCourse" @click="handleSortLessons">
            <el-icon><Sort /></el-icon>
            排序课时
          </el-button>
        </div>
        
        <!-- 课时表格 -->
        <el-table
          v-loading="loading"
          :data="lessonList"
          class="admin-table"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="order" label="序号" width="80">
            <template #default="{ row }">
              <el-tag type="info">{{ row.order }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="title" label="课时标题" min-width="200" show-overflow-tooltip />
          <el-table-column prop="type" label="类型" width="100">
            <template #default="{ row }">
              <el-tag :type="getLessonTypeColor(row.type)">
                {{ getLessonTypeLabel(row.type) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="duration" label="时长" width="100">
            <template #default="{ row }">
              <span v-if="row.duration">{{ formatDuration(row.duration) }}</span>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column prop="is_free" label="试看" width="80">
            <template #default="{ row }">
              <el-tag v-if="row.is_free" type="success" size="small">免费</el-tag>
              <el-tag v-else type="info" size="small">付费</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="view_count" label="观看数" width="100">
            <template #default="{ row }">
              <el-tag type="success">{{ row.view_count || 0 }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)">
                {{ getStatusLabel(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="创建时间" width="180">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="handleEdit(row)">
                编辑
              </el-button>
              <el-button
                size="small"
                :type="row.status === 'published' ? 'warning' : 'success'"
                @click="handleTogglePublish(row)"
              >
                {{ row.status === 'published' ? '下架' : '发布' }}
              </el-button>
              <el-button size="small" type="danger" @click="handleDelete(row)">
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        
        <!-- 分页 -->
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
          style="margin-top: 20px; justify-content: center"
        />
      </div>
    </div>
    
    <!-- 课时编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="900px"
      @close="handleDialogClose"
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="formRules"
        label-width="100px"
        class="admin-form"
      >
        <el-row :gutter="20">
          <el-col :span="16">
            <el-form-item label="课时标题" prop="title">
              <el-input
                v-model="formData.title"
                placeholder="请输入课时标题"
                maxlength="100"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="课时类型" prop="type">
              <el-select v-model="formData.type" placeholder="请选择类型" style="width: 100%">
                <el-option label="视频" value="video" />
                <el-option label="音频" value="audio" />
                <el-option label="文档" value="document" />
                <el-option label="直播" value="live" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="课时描述" prop="description">
          <el-input
            v-model="formData.description"
            type="textarea"
            :rows="3"
            placeholder="请输入课时描述"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
        
        <!-- 视频上传 -->
        <el-form-item v-if="formData.type === 'video'" label="视频文件" prop="video_url">
          <div class="upload-container">
            <el-upload
              :action="videoUploadAction"
              :headers="uploadHeaders"
              :show-file-list="false"
              :before-upload="beforeVideoUpload"
              :on-success="handleVideoUploadSuccess"
              :on-error="handleUploadError"
              :on-progress="handleUploadProgress"
              accept="video/*"
            >
              <el-button type="primary" :loading="uploading">
                <el-icon><Upload /></el-icon>
                {{ uploading ? '上传中...' : '上传视频' }}
              </el-button>
            </el-upload>
            <div v-if="uploadProgress > 0 && uploadProgress < 100" class="upload-progress">
              <el-progress :percentage="uploadProgress" />
            </div>
            <div v-if="formData.video_url" class="video-info">
              <el-tag type="success">视频已上传</el-tag>
              <el-button size="small" type="danger" @click="removeVideo">删除</el-button>
            </div>
          </div>
        </el-form-item>
        
        <!-- 音频上传 -->
        <el-form-item v-if="formData.type === 'audio'" label="音频文件" prop="audio_url">
          <div class="upload-container">
            <el-upload
              :action="audioUploadAction"
              :headers="uploadHeaders"
              :show-file-list="false"
              :before-upload="beforeAudioUpload"
              :on-success="handleAudioUploadSuccess"
              :on-error="handleUploadError"
              accept="audio/*"
            >
              <el-button type="primary">
                <el-icon><Upload /></el-icon>
                上传音频
              </el-button>
            </el-upload>
            <div v-if="formData.audio_url" class="audio-info">
              <el-tag type="success">音频已上传</el-tag>
              <el-button size="small" type="danger" @click="removeAudio">删除</el-button>
            </div>
          </div>
        </el-form-item>
        
        <!-- 文档内容 -->
        <el-form-item v-if="formData.type === 'document'" label="文档内容" prop="content">
          <div class="editor-container">
            <el-input
              v-model="formData.content"
              type="textarea"
              :rows="10"
              placeholder="请输入文档内容，支持Markdown格式"
            />
          </div>
        </el-form-item>
        
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="时长(分钟)" prop="duration">
              <el-input-number
                v-model="formData.duration"
                :min="0"
                :max="999"
                placeholder="课时时长"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="排序" prop="order">
              <el-input-number
                v-model="formData.order"
                :min="1"
                :max="999"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="试看" prop="is_free">
              <el-switch
                v-model="formData.is_free"
                active-text="免费"
                inactive-text="付费"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="发布状态" prop="is_published">
          <el-switch
            v-model="formData.is_published"
            active-text="发布"
            inactive-text="草稿"
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">
          确定
        </el-button>
      </template>
    </el-dialog>
    
    <!-- 课时排序对话框 -->
    <el-dialog
      v-model="sortDialogVisible"
      title="课时排序"
      width="600px"
    >
      <div class="sort-container">
        <el-alert
          title="拖拽课时可以调整顺序"
          type="info"
          :closable="false"
          style="margin-bottom: 20px"
        />
        <draggable
          v-model="sortLessonList"
          item-key="id"
          class="sort-list"
        >
          <template #item="{ element, index }">
            <div class="sort-item">
              <el-icon class="drag-handle"><Rank /></el-icon>
              <span class="lesson-order">{{ index + 1 }}</span>
              <span class="lesson-title">{{ element.title }}</span>
            </div>
          </template>
        </draggable>
      </div>
      
      <template #footer>
        <el-button @click="sortDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSaveSort">
          保存排序
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Refresh, Sort, Upload, Rank } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import draggable from 'vuedraggable'
import {
  getLessonList,
  getLessonsByCourse,
  createLesson,
  updateLesson,
  deleteLesson,
  toggleLessonPublish,
  updateLessonOrder
} from '@/api/content'
import { getCourseList } from '@/api/content'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const authStore = useAuthStore()

// 响应式数据
const loading = ref(false)
const submitLoading = ref(false)
const uploading = ref(false)
const uploadProgress = ref(0)
const dialogVisible = ref(false)
const sortDialogVisible = ref(false)
const lessonList = ref([])
const sortLessonList = ref([])
const courseOptions = ref([])
const selectedLessons = ref([])
const searchQuery = ref('')
const filterCourse = ref('')
const formRef = ref()

// 分页数据
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 表单数据
const formData = reactive({
  id: null,
  course_id: null,
  title: '',
  description: '',
  type: 'video',
  video_url: '',
  audio_url: '',
  content: '',
  duration: 0,
  order: 1,
  is_free: false,
  is_published: false
})

// 表单验证规则
const formRules = {
  title: [
    { required: true, message: '请输入课时标题', trigger: 'blur' },
    { min: 2, max: 100, message: '课时标题长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择课时类型', trigger: 'change' }
  ],
  description: [
    { max: 500, message: '描述不能超过 500 个字符', trigger: 'blur' }
  ]
}

// 模拟课时数据
const mockLessons = [
  {
    id: 1,
    course_id: 1,
    title: 'Vue.js 简介',
    description: 'Vue.js框架的基本介绍',
    type: 'video',
    duration: 30,
    order: 1,
    is_free: true,
    view_count: 1234,
    status: 'published',
    created_at: '2024-01-01T00:00:00Z'
  },
  {
    id: 2,
    course_id: 1,
    title: '组件基础',
    description: 'Vue.js组件的基本概念和使用',
    type: 'video',
    duration: 45,
    order: 2,
    is_free: false,
    view_count: 856,
    status: 'published',
    created_at: '2024-01-02T00:00:00Z'
  }
]

// 计算属性
const dialogTitle = computed(() => {
  return formData.id ? '编辑课时' : '添加课时'
})

const selectedCourse = computed(() => {
  return courseOptions.value.find(course => course.id === filterCourse.value)
})

const videoUploadAction = computed(() => {
  return '/api/upload/video'
})

const audioUploadAction = computed(() => {
  return '/api/upload/audio'
})

const uploadHeaders = computed(() => {
  return {
    Authorization: `Bearer ${authStore.token}`
  }
})

// 监听路由参数
watch(() => route.query.course_id, (courseId) => {
  if (courseId) {
    filterCourse.value = parseInt(courseId)
    handleCourseChange(filterCourse.value)
  }
}, { immediate: true })

// 获取课时列表
const fetchLessons = async () => {
  if (!filterCourse.value) {
    lessonList.value = []
    return
  }
  
  loading.value = true
  try {
    // 模拟 API 调用
    await new Promise(resolve => setTimeout(resolve, 500))
    lessonList.value = mockLessons.filter(lesson => lesson.course_id === filterCourse.value)
    pagination.total = lessonList.value.length
  } catch (error) {
    ElMessage.error('获取课时列表失败')
  } finally {
    loading.value = false
  }
}

// 获取课程选项
const fetchCourses = async () => {
  try {
    // 模拟课程数据
    courseOptions.value = [
      { id: 1, title: 'Vue.js 3.0 从入门到精通' },
      { id: 2, title: 'React 实战开发' }
    ]
  } catch (error) {
    console.error('获取课程失败:', error)
  }
}

// 课程变更
const handleCourseChange = (courseId) => {
  if (courseId) {
    fetchLessons()
  } else {
    lessonList.value = []
  }
}

// 搜索处理
const handleSearch = () => {
  fetchLessons()
}

// 刷新
const handleRefresh = () => {
  searchQuery.value = ''
  fetchLessons()
}

// 添加课时
const handleAdd = () => {
  resetForm()
  formData.course_id = filterCourse.value
  // 设置默认排序为最后一个
  formData.order = lessonList.value.length + 1
  dialogVisible.value = true
}

// 编辑课时
const handleEdit = (row) => {
  resetForm()
  Object.assign(formData, {
    id: row.id,
    course_id: row.course_id,
    title: row.title,
    description: row.description,
    type: row.type,
    video_url: row.video_url || '',
    audio_url: row.audio_url || '',
    content: row.content || '',
    duration: row.duration,
    order: row.order,
    is_free: row.is_free,
    is_published: row.status === 'published'
  })
  dialogVisible.value = true
}

// 删除课时
const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除课时 "${row.title}" 吗？`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await deleteLesson(row.id)
    ElMessage.success('删除成功')
    fetchLessons()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 切换发布状态
const handleTogglePublish = async (row) => {
  try {
    const isPublished = row.status !== 'published'
    await toggleLessonPublish(row.id, isPublished)
    row.status = isPublished ? 'published' : 'draft'
    ElMessage.success(`课时已${isPublished ? '发布' : '下架'}`)
  } catch (error) {
    ElMessage.error('操作失败')
  }
}

// 排序课时
const handleSortLessons = () => {
  sortLessonList.value = [...lessonList.value].sort((a, b) => a.order - b.order)
  sortDialogVisible.value = true
}

// 保存排序
const handleSaveSort = async () => {
  try {
    const orderData = sortLessonList.value.map((lesson, index) => ({
      id: lesson.id,
      order: index + 1
    }))
    
    await updateLessonOrder({ lessons: orderData })
    ElMessage.success('排序保存成功')
    sortDialogVisible.value = false
    fetchLessons()
  } catch (error) {
    ElMessage.error('排序保存失败')
  }
}

// 选择变更
const handleSelectionChange = (selection) => {
  selectedLessons.value = selection
}

// 分页处理
const handleSizeChange = (size) => {
  pagination.pageSize = size
  fetchLessons()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchLessons()
}

// 提交表单
const handleSubmit = async () => {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitLoading.value = true
    
    const data = { ...formData }
    data.status = data.is_published ? 'published' : 'draft'
    delete data.id
    delete data.is_published
    
    if (formData.id) {
      await updateLesson(formData.id, data)
      ElMessage.success('更新成功')
    } else {
      await createLesson(data)
      ElMessage.success('创建成功')
    }
    
    dialogVisible.value = false
    fetchLessons()
  } catch (error) {
    if (error.message) {
      ElMessage.error(error.message)
    }
  } finally {
    submitLoading.value = false
  }
}

// 对话框关闭
const handleDialogClose = () => {
  resetForm()
}

// 重置表单
const resetForm = () => {
  Object.assign(formData, {
    id: null,
    course_id: null,
    title: '',
    description: '',
    type: 'video',
    video_url: '',
    audio_url: '',
    content: '',
    duration: 0,
    order: 1,
    is_free: false,
    is_published: false
  })
  uploadProgress.value = 0
  formRef.value?.clearValidate()
}

// 文件上传相关
const beforeVideoUpload = (file) => {
  const isVideo = file.type.startsWith('video/')
  const isLt100M = file.size / 1024 / 1024 < 100
  
  if (!isVideo) {
    ElMessage.error('只能上传视频文件!')
    return false
  }
  if (!isLt100M) {
    ElMessage.error('视频大小不能超过 100MB!')
    return false
  }
  uploading.value = true
  return true
}

const beforeAudioUpload = (file) => {
  const isAudio = file.type.startsWith('audio/')
  const isLt50M = file.size / 1024 / 1024 < 50
  
  if (!isAudio) {
    ElMessage.error('只能上传音频文件!')
    return false
  }
  if (!isLt50M) {
    ElMessage.error('音频大小不能超过 50MB!')
    return false
  }
  return true
}

const handleVideoUploadSuccess = (response) => {
  uploading.value = false
  uploadProgress.value = 0
  if (response.success) {
    formData.video_url = response.data.url
    ElMessage.success('视频上传成功')
  } else {
    ElMessage.error(response.message || '视频上传失败')
  }
}

const handleAudioUploadSuccess = (response) => {
  if (response.success) {
    formData.audio_url = response.data.url
    ElMessage.success('音频上传成功')
  } else {
    ElMessage.error(response.message || '音频上传失败')
  }
}

const handleUploadError = () => {
  uploading.value = false
  uploadProgress.value = 0
  ElMessage.error('文件上传失败')
}

const handleUploadProgress = (event) => {
  uploadProgress.value = Math.round((event.loaded / event.total) * 100)
}

const removeVideo = () => {
  formData.video_url = ''
}

const removeAudio = () => {
  formData.audio_url = ''
}

// 工具函数
const getLessonTypeColor = (type) => {
  const colors = {
    video: 'primary',
    audio: 'success',
    document: 'warning',
    live: 'danger'
  }
  return colors[type] || 'info'
}

const getLessonTypeLabel = (type) => {
  const labels = {
    video: '视频',
    audio: '音频',
    document: '文档',
    live: '直播'
  }
  return labels[type] || type
}

const getStatusType = (status) => {
  const types = {
    published: 'success',
    draft: 'info'
  }
  return types[status] || 'info'
}

const getStatusLabel = (status) => {
  const labels = {
    published: '已发布',
    draft: '草稿'
  }
  return labels[status] || status
}

const formatDuration = (minutes) => {
  if (!minutes) return '0分钟'
  const hours = Math.floor(minutes / 60)
  const mins = minutes % 60
  if (hours > 0) {
    return `${hours}小时${mins}分钟`
  }
  return `${mins}分钟`
}

const formatDate = (date) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

// 初始化
onMounted(() => {
  fetchCourses()
})
</script>

<style scoped>
.lesson-list {
  padding: 0;
}

.course-info {
  color: #409eff;
  font-weight: normal;
  font-size: 14px;
}

.upload-container {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.upload-progress {
  width: 200px;
}

.video-info,
.audio-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.editor-container {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
}

.sort-container {
  max-height: 400px;
  overflow-y: auto;
}

.sort-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sort-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: #f5f7fa;
  border-radius: 4px;
  cursor: move;
  transition: background-color 0.2s;
}

.sort-item:hover {
  background: #e6f7ff;
}

.drag-handle {
  color: #909399;
  cursor: grab;
}

.lesson-order {
  font-weight: bold;
  color: #409eff;
  min-width: 20px;
}

.lesson-title {
  flex: 1;
  color: #333;
}
</style>