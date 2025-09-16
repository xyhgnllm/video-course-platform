<template>
  <div class="user-tags">
    <div class="admin-card">
      <div class="admin-card-header">
        用户标签管理
      </div>
      <div class="admin-card-body">
        <!-- 搜索和操作栏 -->
        <div class="admin-actions">
          <el-input
            v-model="searchQuery"
            placeholder="搜索标签名称、描述"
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
            <el-option label="系统标签" value="system" />
            <el-option label="业务标签" value="business" />
            <el-option label="自定义标签" value="custom" />
          </el-select>
          
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加标签
          </el-button>
          
          <el-button @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
        
        <!-- 标签表格 -->
        <el-table
          v-loading="loading"
          :data="tagList"
          class="admin-table"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column label="标签" min-width="150">
            <template #default="{ row }">
              <el-tag :color="row.color" :style="{ color: getTextColor(row.color) }">
                {{ row.name }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
          <el-table-column prop="category" label="分类" width="120">
            <template #default="{ row }">
              <el-tag :type="getCategoryType(row.category)" size="small">
                {{ getCategoryLabel(row.category) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="user_count" label="用户数量" width="100">
            <template #default="{ row }">
              <el-tag type="info">{{ row.user_count || 0 }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="permissions" label="权限数量" width="100">
            <template #default="{ row }">
              <el-tag type="success">{{ row.permissions?.length || 0 }}</el-tag>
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
          <el-table-column label="操作" width="280" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="handleEdit(row)">
                编辑
              </el-button>
              <el-button size="small" type="info" @click="handleManageUsers(row)">
                用户
              </el-button>
              <el-button size="small" type="warning" @click="handleManagePermissions(row)">
                权限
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
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Refresh } from '@element-plus/icons-vue'
import dayjs from 'dayjs'

// 响应式数据
const loading = ref(false)
const tagList = ref([])
const selectedTags = ref([])
const searchQuery = ref('')
const filterCategory = ref('')

// 分页数据
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 模拟标签数据
const mockTags = [
  {
    id: 1,
    name: 'VIP',
    description: 'VIP用户标签',
    category: 'business',
    color: '#f56c6c',
    user_count: 50,
    permissions: [1, 2],
    is_active: true,
    created_at: '2024-01-01T00:00:00Z'
  },
  {
    id: 2,
    name: '认证教师',
    description: '通过认证的教师用户',
    category: 'system',
    color: '#67c23a',
    user_count: 20,
    permissions: [3, 4],
    is_active: true,
    created_at: '2024-01-02T00:00:00Z'
  }
]

// 获取标签列表
const fetchTags = async () => {
  loading.value = true
  try {
    await new Promise(resolve => setTimeout(resolve, 500))
    tagList.value = mockTags
    pagination.total = mockTags.length
  } catch (error) {
    ElMessage.error('获取标签列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索处理
const handleSearch = () => {
  pagination.page = 1
  fetchTags()
}

// 刷新
const handleRefresh = () => {
  searchQuery.value = ''
  filterCategory.value = ''
  fetchTags()
}

// 添加标签
const handleAdd = () => {
  ElMessage.info('添加标签功能待实现')
}

// 编辑标签
const handleEdit = (row) => {
  ElMessage.info(`编辑标签: ${row.name}`)
}

// 管理用户
const handleManageUsers = (row) => {
  ElMessage.info(`管理标签用户: ${row.name}`)
}

// 管理权限
const handleManagePermissions = (row) => {
  ElMessage.info(`管理标签权限: ${row.name}`)
}

// 删除标签
const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除标签 "${row.name}" 吗？`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    ElMessage.success('删除成功')
    fetchTags()
  } catch (error) {
    // 用户取消
  }
}

// 状态变更
const handleStatusChange = (row) => {
  ElMessage.success(`标签 ${row.name} 状态已更新`)
}

// 选择变更
const handleSelectionChange = (selection) => {
  selectedTags.value = selection
}

// 分页处理
const handleSizeChange = (size) => {
  pagination.pageSize = size
  fetchTags()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchTags()
}

// 工具函数
const getCategoryType = (category) => {
  const types = {
    system: 'danger',
    business: 'warning',
    custom: 'info'
  }
  return types[category] || 'info'
}

const getCategoryLabel = (category) => {
  const labels = {
    system: '系统标签',
    business: '业务标签',
    custom: '自定义标签'
  }
  return labels[category] || category
}

const getTextColor = (bgColor) => {
  // 简单的颜色对比度计算
  if (!bgColor) return '#333'
  const hex = bgColor.replace('#', '')
  const r = parseInt(hex.substr(0, 2), 16)
  const g = parseInt(hex.substr(2, 2), 16)
  const b = parseInt(hex.substr(4, 2), 16)
  const brightness = (r * 299 + g * 587 + b * 114) / 1000
  return brightness > 128 ? '#333' : '#fff'
}

const formatDate = (date) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

// 初始化
onMounted(() => {
  fetchTags()
})
</script>

<style scoped>
.user-tags {
  padding: 0;
}
</style>