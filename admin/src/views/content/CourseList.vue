<template>
  <div class="course-list">
    <div class="admin-card">
      <div class="admin-card-header">
        课程管理
      </div>
      <div class="admin-card-body">
        <!-- 搜索和操作栏 -->
        <div class="admin-actions">
          <el-input
            v-model="searchQuery"
            placeholder="搜索课程标题、讲师"
            style="width: 300px"
            clearable
            @input="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          
          <el-select
            v-model="filterCategory"
            placeholder="选择分类"
            clearable
            style="width: 150px"
            @change="handleSearch"
          >
            <el-option
              v-for="category in categoryOptions"
              :key="category.id"
              :label="category.name"
              :value="category.id"
            />
          </el-select>
          
          <el-select
            v-model="filterStatus"
            placeholder="选择状态"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option label="已发布" value="published" />
            <el-option label="草稿" value="draft" />
            <el-option label="已下架" value="archived" />
          </el-select>
          
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加课程
          </el-button>
          
          <el-button @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
          
          <el-dropdown @command="handleBatchAction">
            <el-button :disabled="selectedCourses.length === 0">
              批量操作
              <el-icon><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="publish">批量发布</el-dropdown-item>
                <el-dropdown-item command="unpublish">批量下架</el-dropdown-item>
                <el-dropdown-item command="delete" divided>批量删除</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
        
        <!-- 课程表格 -->
        <el-table
          v-loading="loading"
          :data="courseList"
          class="admin-table"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column label="封面" width="100">
            <template #default="{ row }">
              <el-image
                :src="row.cover_image"
                class="course-cover"
                fit="cover"
                :preview-src-list="[row.cover_image]"
                preview-teleported
              >
                <template #error>
                  <div class="image-slot">
                    <el-icon><Picture /></el-icon>
                  </div>
                </template>
              </el-image>
            </template>
          </el-table-column>
          <el-table-column prop="title" label="课程标题" min-width="200" show-overflow-tooltip />
          <el-table-column prop="category" label="分类" width="120">
            <template #default="{ row }">
              <el-tag type="info">{{ row.category?.name }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="instructor" label="讲师" width="120">
            <template #default="{ row }">
              {{ row.instructor?.username }}
            </template>
          </el-table-column>
          <el-table-column prop="price" label="价格" width="100">
            <template #default="{ row }">
              <span v-if="row.price === 0" class="free-tag">免费</span>
              <span v-else class="price-tag">¥{{ row.price }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="student_count" label="学员数" width="80">
            <template #default="{ row }">
              <el-tag type="success">{{ row.student_count || 0 }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="rating" label="评分" width="80">
            <template #default="{ row }">
              <el-rate
                v-model="row.rating"
                disabled
                show-score
                text-color="#ff9900"
                score-template="{value}"
                size="small"
              />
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
          <el-table-column label="操作" width="250" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="handleEdit(row)">
                编辑
              </el-button>
              <el-button size="small" type="info" @click="handleViewLessons(row)">
                课时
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
    
    <!-- 课程编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="800px"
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
          <el-col :span="12">
            <el-form-item label="课程标题" prop="title">
              <el-input
                v-model="formData.title"
                placeholder="请输入课程标题"
                maxlength="100"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="课程分类" prop="category_id">
              <el-tree-select
                v-model="formData.category_id"
                :data="categoryTreeOptions"
                :props="{ label: 'name', value: 'id' }"
                placeholder="请选择课程分类"
                clearable
                check-strictly
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="课程价格" prop="price">
              <el-input-number
                v-model="formData.price"
                :min="0"
                :max="99999"
                :precision="2"
                placeholder="0表示免费"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="难度等级" prop="difficulty">
              <el-select v-model="formData.difficulty" placeholder="请选择难度等级" style="width: 100%">
                <el-option label="初级" value="beginner" />
                <el-option label="中级" value="intermediate" />
                <el-option label="高级" value="advanced" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="课程描述" prop="description">
          <el-input
            v-model="formData.description"
            type="textarea"
            :rows="4"
            placeholder="请输入课程描述"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item label="课程封面" prop="cover_image">
          <div class="upload-container">
            <el-upload
              :action="uploadAction"
              :headers="uploadHeaders"
              :show-file-list="false"
              :before-upload="beforeUpload"
              :on-success="handleUploadSuccess"
              :on-error="handleUploadError"
              accept="image/*"
            >
              <div class="upload-area large">
                <el-image
                  v-if="formData.cover_image"
                  :src="formData.cover_image"
                  class="uploaded-image"
                  fit="cover"
                />
                <div v-else class="upload-placeholder">
                  <el-icon><Plus /></el-icon>
                  <div>点击上传封面</div>
                  <div class="upload-tip">建议尺寸：16:9，不超过2MB</div>
                </div>
              </div>
            </el-upload>
            <el-button
              v-if="formData.cover_image"
              size="small"
              type="danger"
              @click="removeCover"
            >
              删除封面
            </el-button>
          </div>
        </el-form-item>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="课程标签" prop="tags">
              <el-input
                v-model="formData.tags"
                placeholder="多个标签用逗号分隔"
                maxlength="200"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="课程语言" prop="language">
              <el-select v-model="formData.language" placeholder="请选择语言" style="width: 100%">
                <el-option label="中文" value="zh" />
                <el-option label="英文" value="en" />
                <el-option label="日文" value="ja" />
                <el-option label="韩文" value="ko" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="是否推荐" prop="is_featured">
              <el-switch
                v-model="formData.is_featured"
                active-text="是"
                inactive-text="否"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="是否发布" prop="is_published">
              <el-switch
                v-model="formData.is_published"
                active-text="发布"
                inactive-text="草稿"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="排序" prop="sort_order">
              <el-input-number
                v-model="formData.sort_order"
                :min="0"
                :max="9999"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Refresh, ArrowDown, Picture } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import {
  getCourseList,
  createCourse,
  updateCourse,
  deleteCourse,
  toggleCoursePublish,
  batchOperateCourses
} from '@/api/content'
import { getCategoryTree } from '@/api/content'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

// 响应式数据
const loading = ref(false)
const submitLoading = ref(false)
const dialogVisible = ref(false)
const courseList = ref([])
const categoryOptions = ref([])
const categoryTreeOptions = ref([])
const selectedCourses = ref([])
const searchQuery = ref('')
const filterCategory = ref('')
const filterStatus = ref('')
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
  title: '',
  description: '',
  category_id: null,
  price: 0,
  difficulty: 'beginner',
  cover_image: '',
  tags: '',
  language: 'zh',
  is_featured: false,
  is_published: false,
  sort_order: 0
})

// 表单验证规则
const formRules = {
  title: [
    { required: true, message: '请输入课程标题', trigger: 'blur' },
    { min: 2, max: 100, message: '课程标题长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  category_id: [
    { required: true, message: '请选择课程分类', trigger: 'change' }
  ],
  description: [
    { required: true, message: '请输入课程描述', trigger: 'blur' },
    { max: 500, message: '描述不能超过 500 个字符', trigger: 'blur' }
  ],
  price: [
    { type: 'number', min: 0, message: '价格不能小于0', trigger: 'blur' }
  ]
}

// 模拟课程数据
const mockCourses = [
  {
    id: 1,
    title: 'Vue.js 3.0 从入门到精通',
    description: '全面学习Vue.js 3.0的核心概念和实战应用',
    category: { id: 1, name: '前端开发' },
    instructor: { id: 1, username: 'teacher1' },
    price: 199.00,
    student_count: 1234,
    rating: 4.8,
    status: 'published',
    cover_image: 'https://via.placeholder.com/300x200',
    created_at: '2024-01-01T00:00:00Z'
  },
  {
    id: 2,
    title: 'React 实战开发',
    description: 'React框架的深入学习和项目实战',
    category: { id: 1, name: '前端开发' },
    instructor: { id: 2, username: 'teacher2' },
    price: 0,
    student_count: 856,
    rating: 4.6,
    status: 'draft',
    cover_image: 'https://via.placeholder.com/300x200',
    created_at: '2024-01-02T00:00:00Z'
  }
]

// 计算属性
const dialogTitle = computed(() => {
  return formData.id ? '编辑课程' : '添加课程'
})

const uploadAction = computed(() => {
  return '/api/upload/image'
})

const uploadHeaders = computed(() => {
  return {
    Authorization: `Bearer ${authStore.token}`
  }
})

// 获取课程列表
const fetchCourses = async () => {
  loading.value = true
  try {
    // 模拟 API 调用
    await new Promise(resolve => setTimeout(resolve, 500))
    courseList.value = mockCourses
    pagination.total = mockCourses.length
  } catch (error) {
    ElMessage.error('获取课程列表失败')
  } finally {
    loading.value = false
  }
}

// 获取分类选项
const fetchCategories = async () => {
  try {
    const response = await getCategoryTree()
    categoryTreeOptions.value = response.data || []
    // 扁平化分类选项用于筛选
    const flattenCategories = (categories, result = []) => {
      categories.forEach(category => {
        result.push({ id: category.id, name: category.name })
        if (category.children && category.children.length > 0) {
          flattenCategories(category.children, result)
        }
      })
      return result
    }
    categoryOptions.value = flattenCategories(response.data || [])
  } catch (error) {
    console.error('获取分类失败:', error)
  }
}

// 搜索处理
const handleSearch = () => {
  pagination.page = 1
  fetchCourses()
}

// 刷新
const handleRefresh = () => {
  searchQuery.value = ''
  filterCategory.value = ''
  filterStatus.value = ''
  fetchCourses()
}

// 添加课程
const handleAdd = () => {
  resetForm()
  dialogVisible.value = true
}

// 编辑课程
const handleEdit = (row) => {
  resetForm()
  Object.assign(formData, {
    id: row.id,
    title: row.title,
    description: row.description,
    category_id: row.category?.id,
    price: row.price,
    difficulty: row.difficulty || 'beginner',
    cover_image: row.cover_image,
    tags: row.tags || '',
    language: row.language || 'zh',
    is_featured: row.is_featured || false,
    is_published: row.status === 'published',
    sort_order: row.sort_order || 0
  })
  dialogVisible.value = true
}

// 查看课时
const handleViewLessons = (row) => {
  router.push(`/content/lessons?course_id=${row.id}`)
}

// 删除课程
const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除课程 "${row.title}" 吗？删除后该课程下的所有课时也将被删除。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await deleteCourse(row.id)
    ElMessage.success('删除成功')
    fetchCourses()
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
    await toggleCoursePublish(row.id, isPublished)
    row.status = isPublished ? 'published' : 'draft'
    ElMessage.success(`课程已${isPublished ? '发布' : '下架'}`)
  } catch (error) {
    ElMessage.error('操作失败')
  }
}

// 批量操作
const handleBatchAction = async (command) => {
  if (selectedCourses.value.length === 0) {
    ElMessage.warning('请先选择要操作的课程')
    return
  }
  
  try {
    const courseIds = selectedCourses.value.map(course => course.id)
    let confirmText = ''
    
    switch (command) {
      case 'publish':
        confirmText = `确定要批量发布 ${courseIds.length} 个课程吗？`
        break
      case 'unpublish':
        confirmText = `确定要批量下架 ${courseIds.length} 个课程吗？`
        break
      case 'delete':
        confirmText = `确定要批量删除 ${courseIds.length} 个课程吗？删除后无法恢复。`
        break
    }
    
    await ElMessageBox.confirm(confirmText, '确认操作', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await batchOperateCourses({
      action: command,
      course_ids: courseIds
    })
    
    ElMessage.success('批量操作成功')
    fetchCourses()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量操作失败')
    }
  }
}

// 选择变更
const handleSelectionChange = (selection) => {
  selectedCourses.value = selection
}

// 分页处理
const handleSizeChange = (size) => {
  pagination.pageSize = size
  fetchCourses()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchCourses()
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
      await updateCourse(formData.id, data)
      ElMessage.success('更新成功')
    } else {
      await createCourse(data)
      ElMessage.success('创建成功')
    }
    
    dialogVisible.value = false
    fetchCourses()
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
    title: '',
    description: '',
    category_id: null,
    price: 0,
    difficulty: 'beginner',
    cover_image: '',
    tags: '',
    language: 'zh',
    is_featured: false,
    is_published: false,
    sort_order: 0
  })
  formRef.value?.clearValidate()
}

// 文件上传相关
const beforeUpload = (file) => {
  const isImage = file.type.startsWith('image/')
  const isLt2M = file.size / 1024 / 1024 < 2
  
  if (!isImage) {
    ElMessage.error('只能上传图片文件!')
    return false
  }
  if (!isLt2M) {
    ElMessage.error('图片大小不能超过 2MB!')
    return false
  }
  return true
}

const handleUploadSuccess = (response) => {
  if (response.success) {
    formData.cover_image = response.data.url
    ElMessage.success('封面上传成功')
  } else {
    ElMessage.error(response.message || '封面上传失败')
  }
}

const handleUploadError = () => {
  ElMessage.error('封面上传失败')
}

const removeCover = () => {
  formData.cover_image = ''
}

// 工具函数
const getStatusType = (status) => {
  const types = {
    published: 'success',
    draft: 'info',
    archived: 'warning'
  }
  return types[status] || 'info'
}

const getStatusLabel = (status) => {
  const labels = {
    published: '已发布',
    draft: '草稿',
    archived: '已下架'
  }
  return labels[status] || status
}

const formatDate = (date) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

// 初始化
onMounted(() => {
  fetchCourses()
  fetchCategories()
})
</script>

<style scoped>
.course-list {
  padding: 0;
}

.course-cover {
  width: 80px;
  height: 60px;
  border-radius: 4px;
  cursor: pointer;
}

.image-slot {
  display: flex;
  justify-content: center;
  align-items: center;
  width: 100%;
  height: 100%;
  background: #f5f7fa;
  color: #909399;
  font-size: 20px;
}

.free-tag {
  color: #67c23a;
  font-weight: bold;
}

.price-tag {
  color: #e6a23c;
  font-weight: bold;
}

.upload-container {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.upload-area.large {
  width: 200px;
  height: 120px;
  border: 2px dashed #dcdfe6;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: border-color 0.2s;
}

.upload-area.large:hover {
  border-color: #409eff;
}

.uploaded-image {
  width: 100%;
  height: 100%;
}

.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #8c939d;
  font-size: 12px;
}

.upload-placeholder .el-icon {
  font-size: 24px;
  margin-bottom: 4px;
}

.upload-tip {
  font-size: 10px;
  color: #c0c4cc;
  margin-top: 4px;
}
</style>