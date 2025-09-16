<template>
  <div class="category-list">
    <div class="admin-card">
      <div class="admin-card-header">
        分类管理
      </div>
      <div class="admin-card-body">
        <!-- 操作栏 -->
        <div class="admin-actions">
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加分类
          </el-button>
          
          <el-button @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
          
          <el-button @click="expandAll">
            <el-icon><Expand /></el-icon>
            展开全部
          </el-button>
          
          <el-button @click="collapseAll">
            <el-icon><Fold /></el-icon>
            收起全部
          </el-button>
        </div>
        
        <!-- 分类树表格 -->
        <el-table
          ref="tableRef"
          v-loading="loading"
          :data="categoryList"
          row-key="id"
          :tree-props="{ children: 'children', hasChildren: 'hasChildren' }"
          class="admin-table"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="name" label="分类名称" min-width="200">
            <template #default="{ row }">
              <div class="category-name">
                <el-image
                  v-if="row.icon"
                  :src="row.icon"
                  class="category-icon"
                  fit="cover"
                />
                <span>{{ row.name }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
          <el-table-column prop="sort_order" label="排序" width="80" />
          <el-table-column prop="course_count" label="课程数" width="80">
            <template #default="{ row }">
              <el-tag type="info">{{ row.course_count || 0 }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="is_active" label="状态" width="80">
            <template #default="{ row }">
              <el-switch
                v-model="row.is_active"
                @change="handleStatusChange(row)"
              />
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
              <el-button size="small" type="success" @click="handleAddChild(row)">
                添加子分类
              </el-button>
              <el-button size="small" type="danger" @click="handleDelete(row)">
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>
    
    <!-- 分类编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="600px"
      @close="handleDialogClose"
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="formRules"
        label-width="100px"
        class="admin-form"
      >
        <el-form-item label="上级分类" prop="parent_id">
          <el-tree-select
            v-model="formData.parent_id"
            :data="categoryTreeOptions"
            :props="{ label: 'name', value: 'id' }"
            placeholder="请选择上级分类（不选则为顶级分类）"
            clearable
            check-strictly
            style="width: 100%"
          />
        </el-form-item>
        
        <el-form-item label="分类名称" prop="name">
          <el-input
            v-model="formData.name"
            placeholder="请输入分类名称"
            maxlength="50"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item label="分类描述" prop="description">
          <el-input
            v-model="formData.description"
            type="textarea"
            :rows="3"
            placeholder="请输入分类描述"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item label="分类图标" prop="icon">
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
              <div class="upload-area">
                <el-image
                  v-if="formData.icon"
                  :src="formData.icon"
                  class="uploaded-image"
                  fit="cover"
                />
                <div v-else class="upload-placeholder">
                  <el-icon><Plus /></el-icon>
                  <div>点击上传图标</div>
                </div>
              </div>
            </el-upload>
            <el-button
              v-if="formData.icon"
              size="small"
              type="danger"
              @click="removeIcon"
            >
              删除图标
            </el-button>
          </div>
        </el-form-item>
        
        <el-form-item label="排序" prop="sort_order">
          <el-input-number
            v-model="formData.sort_order"
            :min="0"
            :max="9999"
            placeholder="数字越小排序越靠前"
          />
        </el-form-item>
        
        <el-form-item label="状态" prop="is_active">
          <el-switch
            v-model="formData.is_active"
            active-text="启用"
            inactive-text="禁用"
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
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, Expand, Fold } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import {
  getCategoryList,
  getCategoryTree,
  createCategory,
  updateCategory,
  deleteCategory,
  toggleCategoryStatus
} from '@/api/content'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

// 响应式数据
const loading = ref(false)
const submitLoading = ref(false)
const dialogVisible = ref(false)
const categoryList = ref([])
const categoryTreeOptions = ref([])
const selectedCategories = ref([])
const tableRef = ref()
const formRef = ref()

// 表单数据
const formData = reactive({
  id: null,
  parent_id: null,
  name: '',
  description: '',
  icon: '',
  sort_order: 0,
  is_active: true
})

// 表单验证规则
const formRules = {
  name: [
    { required: true, message: '请输入分类名称', trigger: 'blur' },
    { min: 2, max: 50, message: '分类名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  description: [
    { max: 200, message: '描述不能超过 200 个字符', trigger: 'blur' }
  ],
  sort_order: [
    { type: 'number', message: '排序必须是数字', trigger: 'blur' }
  ]
}

// 计算属性
const dialogTitle = computed(() => {
  return formData.id ? '编辑分类' : '添加分类'
})

const uploadAction = computed(() => {
  return '/api/upload/image'
})

const uploadHeaders = computed(() => {
  return {
    Authorization: `Bearer ${authStore.token}`
  }
})

// 获取分类列表
const fetchCategories = async () => {
  loading.value = true
  try {
    const response = await getCategoryList()
    categoryList.value = buildCategoryTree(response.data || [])
  } catch (error) {
    ElMessage.error('获取分类列表失败')
  } finally {
    loading.value = false
  }
}

// 获取分类树选项
const fetchCategoryTree = async () => {
  try {
    const response = await getCategoryTree()
    categoryTreeOptions.value = response.data || []
  } catch (error) {
    console.error('获取分类树失败:', error)
  }
}

// 构建分类树
const buildCategoryTree = (categories) => {
  const map = {}
  const roots = []
  
  // 创建映射
  categories.forEach(category => {
    map[category.id] = { ...category, children: [] }
  })
  
  // 构建树结构
  categories.forEach(category => {
    if (category.parent_id && map[category.parent_id]) {
      map[category.parent_id].children.push(map[category.id])
    } else {
      roots.push(map[category.id])
    }
  })
  
  return roots
}

// 展开全部
const expandAll = () => {
  const expandKeys = []
  const collectKeys = (nodes) => {
    nodes.forEach(node => {
      expandKeys.push(node.id)
      if (node.children && node.children.length > 0) {
        collectKeys(node.children)
      }
    })
  }
  collectKeys(categoryList.value)
  tableRef.value?.store?.states?.expandRows.value = expandKeys
}

// 收起全部
const collapseAll = () => {
  tableRef.value?.store?.states?.expandRows.value = []
}

// 刷新
const handleRefresh = () => {
  fetchCategories()
  fetchCategoryTree()
}

// 添加分类
const handleAdd = () => {
  resetForm()
  dialogVisible.value = true
}

// 添加子分类
const handleAddChild = (row) => {
  resetForm()
  formData.parent_id = row.id
  dialogVisible.value = true
}

// 编辑分类
const handleEdit = (row) => {
  resetForm()
  Object.assign(formData, {
    id: row.id,
    parent_id: row.parent_id,
    name: row.name,
    description: row.description,
    icon: row.icon,
    sort_order: row.sort_order,
    is_active: row.is_active
  })
  dialogVisible.value = true
}

// 删除分类
const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除分类 "${row.name}" 吗？删除后该分类下的所有子分类和课程也将被删除。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await deleteCategory(row.id)
    ElMessage.success('删除成功')
    fetchCategories()
    fetchCategoryTree()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 状态变更
const handleStatusChange = async (row) => {
  try {
    await toggleCategoryStatus(row.id, row.is_active)
    ElMessage.success(`分类 ${row.name} 状态已更新`)
  } catch (error) {
    // 恢复原状态
    row.is_active = !row.is_active
    ElMessage.error('状态更新失败')
  }
}

// 选择变更
const handleSelectionChange = (selection) => {
  selectedCategories.value = selection
}

// 提交表单
const handleSubmit = async () => {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitLoading.value = true
    
    const data = { ...formData }
    delete data.id
    
    if (formData.id) {
      await updateCategory(formData.id, data)
      ElMessage.success('更新成功')
    } else {
      await createCategory(data)
      ElMessage.success('创建成功')
    }
    
    dialogVisible.value = false
    fetchCategories()
    fetchCategoryTree()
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
    parent_id: null,
    name: '',
    description: '',
    icon: '',
    sort_order: 0,
    is_active: true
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
    formData.icon = response.data.url
    ElMessage.success('图片上传成功')
  } else {
    ElMessage.error(response.message || '图片上传失败')
  }
}

const handleUploadError = () => {
  ElMessage.error('图片上传失败')
}

const removeIcon = () => {
  formData.icon = ''
}

// 工具函数
const formatDate = (date) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

// 初始化
onMounted(() => {
  fetchCategories()
  fetchCategoryTree()
})
</script>

<style scoped>
.category-list {
  padding: 0;
}

.category-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.category-icon {
  width: 24px;
  height: 24px;
  border-radius: 4px;
}

.upload-container {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.upload-area {
  width: 100px;
  height: 100px;
  border: 2px dashed #dcdfe6;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: border-color 0.2s;
}

.upload-area:hover {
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
</style>