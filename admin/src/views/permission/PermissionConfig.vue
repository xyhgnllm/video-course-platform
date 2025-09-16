<template>
  <div class="permission-config">
    <div class="admin-card">
      <div class="admin-card-header">
        权限配置管理
      </div>
      <div class="admin-card-body">
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <!-- 权限配置列表 -->
          <el-tab-pane label="权限配置" name="configs">
            <div class="config-section">
              <!-- 搜索和操作栏 -->
              <div class="admin-actions">
                <el-input
                  v-model="searchQuery"
                  placeholder="搜索配置名称"
                  style="width: 300px"
                  clearable
                  @input="handleSearch"
                >
                  <template #prefix>
                    <el-icon><Search /></el-icon>
                  </template>
                </el-input>
                
                <el-select
                  v-model="filterType"
                  placeholder="选择类型"
                  clearable
                  style="width: 150px"
                  @change="handleSearch"
                >
                  <el-option label="课程权限" value="course" />
                  <el-option label="分类权限" value="category" />
                  <el-option label="系统权限" value="system" />
                </el-select>
                
                <el-button type="primary" @click="handleAddConfig">
                  <el-icon><Plus /></el-icon>
                  添加配置
                </el-button>
                
                <el-button @click="handleRefresh">
                  <el-icon><Refresh /></el-icon>
                  刷新
                </el-button>
              </div>
              
              <!-- 配置表格 -->
              <el-table
                v-loading="loading"
                :data="configList"
                class="admin-table"
              >
                <el-table-column prop="id" label="ID" width="80" />
                <el-table-column prop="name" label="配置名称" min-width="150" />
                <el-table-column prop="type" label="类型" width="120">
                  <template #default="{ row }">
                    <el-tag :type="getTypeColor(row.type)">
                      {{ getTypeLabel(row.type) }}
                    </el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="resource" label="资源" min-width="150" />
                <el-table-column prop="target" label="目标" min-width="150">
                  <template #default="{ row }">
                    <el-tag size="small">{{ getTargetLabel(row.target_type) }}</el-tag>
                    <span style="margin-left: 8px">{{ row.target_name }}</span>
                  </template>
                </el-table-column>
                <el-table-column prop="permissions" label="权限" min-width="200">
                  <template #default="{ row }">
                    <el-tag
                      v-for="permission in row.permissions"
                      :key="permission"
                      size="small"
                      style="margin-right: 4px"
                    >
                      {{ permission }}
                    </el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="expires_at" label="过期时间" width="180">
                  <template #default="{ row }">
                    <span v-if="row.expires_at">{{ formatDate(row.expires_at) }}</span>
                    <span v-else class="text-muted">永久</span>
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
                <el-table-column label="操作" width="200" fixed="right">
                  <template #default="{ row }">
                    <el-button size="small" @click="handleEditConfig(row)">
                      编辑
                    </el-button>
                    <el-button size="small" type="danger" @click="handleDeleteConfig(row)">
                      删除
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
            </div>
          </el-tab-pane>
          
          <!-- 角色权限管理 -->
          <el-tab-pane label="角色权限" name="roles">
            <div class="role-section">
              <el-row :gutter="20">
                <el-col :span="8">
                  <div class="role-list">
                    <h4>角色列表</h4>
                    <el-menu
                      :default-active="selectedRole"
                      @select="handleRoleSelect"
                    >
                      <el-menu-item
                        v-for="role in roleList"
                        :key="role.value"
                        :index="role.value"
                      >
                        <el-tag :type="getRoleType(role.value)" size="small">
                          {{ role.label }}
                        </el-tag>
                        <span style="margin-left: 8px">{{ role.description }}</span>
                      </el-menu-item>
                    </el-menu>
                  </div>
                </el-col>
                <el-col :span="16">
                  <div class="permission-tree">
                    <div class="tree-header">
                      <h4>{{ selectedRoleLabel }} 权限配置</h4>
                      <el-button type="primary" size="small" @click="handleSaveRolePermissions">
                        保存权限
                      </el-button>
                    </div>
                    <el-tree
                      ref="rolePermissionTreeRef"
                      :data="allPermissions"
                      :props="{ label: 'name', children: 'children' }"
                      show-checkbox
                      node-key="id"
                      :default-checked-keys="rolePermissions"
                      style="border: 1px solid #dcdfe6; border-radius: 4px; padding: 10px; max-height: 500px; overflow-y: auto"
                    />
                  </div>
                </el-col>
              </el-row>
            </div>
          </el-tab-pane>
          
          <!-- 批量操作 -->
          <el-tab-pane label="批量操作" name="batch">
            <div class="batch-section">
              <el-row :gutter="20">
                <el-col :span="12">
                  <div class="batch-grant">
                    <h4>批量授权</h4>
                    <el-form :model="batchGrantForm" label-width="100px">
                      <el-form-item label="目标类型">
                        <el-select v-model="batchGrantForm.target_type" style="width: 100%">
                          <el-option label="用户" value="user" />
                          <el-option label="用户分组" value="group" />
                          <el-option label="用户标签" value="tag" />
                        </el-select>
                      </el-form-item>
                      <el-form-item label="选择目标">
                        <el-select
                          v-model="batchGrantForm.target_ids"
                          multiple
                          placeholder="请选择目标"
                          style="width: 100%"
                        >
                          <el-option
                            v-for="target in batchTargets"
                            :key="target.id"
                            :label="target.name"
                            :value="target.id"
                          />
                        </el-select>
                      </el-form-item>
                      <el-form-item label="权限类型">
                        <el-select v-model="batchGrantForm.permission_type" style="width: 100%">
                          <el-option label="课程权限" value="course" />
                          <el-option label="分类权限" value="category" />
                        </el-select>
                      </el-form-item>
                      <el-form-item label="资源">
                        <el-select
                          v-model="batchGrantForm.resource_ids"
                          multiple
                          placeholder="请选择资源"
                          style="width: 100%"
                        >
                          <el-option
                            v-for="resource in batchResources"
                            :key="resource.id"
                            :label="resource.name"
                            :value="resource.id"
                          />
                        </el-select>
                      </el-form-item>
                      <el-form-item label="权限">
                        <el-checkbox-group v-model="batchGrantForm.permissions">
                          <el-checkbox label="view">查看</el-checkbox>
                          <el-checkbox label="download">下载</el-checkbox>
                          <el-checkbox label="comment">评论</el-checkbox>
                        </el-checkbox-group>
                      </el-form-item>
                      <el-form-item label="过期时间">
                        <el-date-picker
                          v-model="batchGrantForm.expires_at"
                          type="datetime"
                          placeholder="选择过期时间（可选）"
                          style="width: 100%"
                        />
                      </el-form-item>
                      <el-form-item>
                        <el-button type="primary" @click="handleBatchGrant">
                          批量授权
                        </el-button>
                      </el-form-item>
                    </el-form>
                  </div>
                </el-col>
                <el-col :span="12">
                  <div class="batch-revoke">
                    <h4>批量撤销</h4>
                    <el-form :model="batchRevokeForm" label-width="100px">
                      <el-form-item label="目标类型">
                        <el-select v-model="batchRevokeForm.target_type" style="width: 100%">
                          <el-option label="用户" value="user" />
                          <el-option label="用户分组" value="group" />
                          <el-option label="用户标签" value="tag" />
                        </el-select>
                      </el-form-item>
                      <el-form-item label="选择目标">
                        <el-select
                          v-model="batchRevokeForm.target_ids"
                          multiple
                          placeholder="请选择目标"
                          style="width: 100%"
                        >
                          <el-option
                            v-for="target in batchTargets"
                            :key="target.id"
                            :label="target.name"
                            :value="target.id"
                          />
                        </el-select>
                      </el-form-item>
                      <el-form-item label="权限类型">
                        <el-select v-model="batchRevokeForm.permission_type" style="width: 100%">
                          <el-option label="课程权限" value="course" />
                          <el-option label="分类权限" value="category" />
                        </el-select>
                      </el-form-item>
                      <el-form-item label="资源">
                        <el-select
                          v-model="batchRevokeForm.resource_ids"
                          multiple
                          placeholder="请选择资源"
                          style="width: 100%"
                        >
                          <el-option
                            v-for="resource in batchResources"
                            :key="resource.id"
                            :label="resource.name"
                            :value="resource.id"
                          />
                        </el-select>
                      </el-form-item>
                      <el-form-item>
                        <el-button type="danger" @click="handleBatchRevoke">
                          批量撤销
                        </el-button>
                      </el-form-item>
                    </el-form>
                  </div>
                </el-col>
              </el-row>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Refresh } from '@element-plus/icons-vue'
import dayjs from 'dayjs'

// 响应式数据
const loading = ref(false)
const activeTab = ref('configs')
const configList = ref([])
const allPermissions = ref([])
const roleList = ref([])
const rolePermissions = ref([])
const batchTargets = ref([])
const batchResources = ref([])
const selectedRole = ref('admin')
const searchQuery = ref('')
const filterType = ref('')
const rolePermissionTreeRef = ref()

// 表单数据
const batchGrantForm = reactive({
  target_type: 'user',
  target_ids: [],
  permission_type: 'course',
  resource_ids: [],
  permissions: [],
  expires_at: null
})

const batchRevokeForm = reactive({
  target_type: 'user',
  target_ids: [],
  permission_type: 'course',
  resource_ids: []
})

// 模拟数据
const mockConfigs = [
  {
    id: 1,
    name: 'VIP用户课程权限',
    type: 'course',
    resource: 'Vue.js 实战课程',
    target_type: 'tag',
    target_name: 'VIP',
    permissions: ['view', 'download', 'comment'],
    expires_at: null,
    is_active: true,
    created_at: '2024-01-01T00:00:00Z'
  }
]

const mockRoles = [
  { value: 'admin', label: '管理员', description: '系统管理员角色' },
  { value: 'teacher', label: '教师', description: '教师角色' },
  { value: 'student', label: '学生', description: '学生角色' }
]

// 计算属性
const selectedRoleLabel = computed(() => {
  const role = roleList.value.find(r => r.value === selectedRole.value)
  return role ? role.label : '未选择'
})

// 获取配置列表
const fetchConfigs = async () => {
  loading.value = true
  try {
    await new Promise(resolve => setTimeout(resolve, 500))
    configList.value = mockConfigs
  } catch (error) {
    ElMessage.error('获取配置列表失败')
  } finally {
    loading.value = false
  }
}

// 获取权限数据
const fetchPermissions = async () => {
  try {
    allPermissions.value = [
      {
        id: 1,
        name: '用户管理',
        children: [
          { id: 11, name: '查看用户' },
          { id: 12, name: '创建用户' },
          { id: 13, name: '编辑用户' },
          { id: 14, name: '删除用户' }
        ]
      },
      {
        id: 2,
        name: '课程管理',
        children: [
          { id: 21, name: '查看课程' },
          { id: 22, name: '创建课程' },
          { id: 23, name: '编辑课程' },
          { id: 24, name: '删除课程' }
        ]
      }
    ]
  } catch (error) {
    console.error('获取权限失败:', error)
  }
}

// 获取角色权限
const fetchRolePermissions = async (role) => {
  try {
    // 模拟角色权限数据
    const permissions = {
      admin: [11, 12, 13, 14, 21, 22, 23, 24],
      teacher: [21, 22, 23],
      student: [21]
    }
    rolePermissions.value = permissions[role] || []
  } catch (error) {
    console.error('获取角色权限失败:', error)
  }
}

// 标签页切换
const handleTabChange = (tabName) => {
  if (tabName === 'configs') {
    fetchConfigs()
  } else if (tabName === 'roles') {
    fetchRolePermissions(selectedRole.value)
  }
}

// 搜索处理
const handleSearch = () => {
  fetchConfigs()
}

// 刷新
const handleRefresh = () => {
  searchQuery.value = ''
  filterType.value = ''
  fetchConfigs()
}

// 添加配置
const handleAddConfig = () => {
  ElMessage.info('添加配置功能待实现')
}

// 编辑配置
const handleEditConfig = (row) => {
  ElMessage.info(`编辑配置: ${row.name}`)
}

// 删除配置
const handleDeleteConfig = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除配置 "${row.name}" 吗？`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    ElMessage.success('删除成功')
    fetchConfigs()
  } catch (error) {
    // 用户取消
  }
}

// 状态变更
const handleStatusChange = (row) => {
  ElMessage.success(`配置 ${row.name} 状态已更新`)
}

// 角色选择
const handleRoleSelect = (role) => {
  selectedRole.value = role
  fetchRolePermissions(role)
}

// 保存角色权限
const handleSaveRolePermissions = async () => {
  try {
    const checkedKeys = rolePermissionTreeRef.value?.getCheckedKeys() || []
    ElMessage.success('角色权限保存成功')
  } catch (error) {
    ElMessage.error('角色权限保存失败')
  }
}

// 批量授权
const handleBatchGrant = async () => {
  try {
    ElMessage.success('批量授权成功')
  } catch (error) {
    ElMessage.error('批量授权失败')
  }
}

// 批量撤销
const handleBatchRevoke = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要批量撤销权限吗？',
      '确认撤销',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    ElMessage.success('批量撤销成功')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量撤销失败')
    }
  }
}

// 工具函数
const getTypeColor = (type) => {
  const colors = {
    course: 'primary',
    category: 'success',
    system: 'warning'
  }
  return colors[type] || 'info'
}

const getTypeLabel = (type) => {
  const labels = {
    course: '课程权限',
    category: '分类权限',
    system: '系统权限'
  }
  return labels[type] || type
}

const getTargetLabel = (type) => {
  const labels = {
    user: '用户',
    group: '分组',
    tag: '标签'
  }
  return labels[type] || type
}

const getRoleType = (role) => {
  const types = {
    admin: 'danger',
    teacher: 'warning',
    student: 'info'
  }
  return types[role] || 'info'
}

const formatDate = (date) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

// 初始化
onMounted(() => {
  roleList.value = mockRoles
  fetchConfigs()
  fetchPermissions()
  fetchRolePermissions(selectedRole.value)
})
</script>

<style scoped>
.permission-config {
  padding: 0;
}

.config-section,
.role-section,
.batch-section {
  padding: 20px 0;
}

.role-list h4,
.permission-tree h4,
.batch-grant h4,
.batch-revoke h4 {
  margin: 0 0 16px 0;
  color: #333;
  font-size: 16px;
}

.tree-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.text-muted {
  color: #909399;
  font-size: 12px;
}

:deep(.el-menu) {
  border-right: none;
}

:deep(.el-menu-item) {
  height: auto;
  line-height: 1.5;
  padding: 12px 20px;
}

:deep(.el-tree) {
  background: transparent;
}
</style>