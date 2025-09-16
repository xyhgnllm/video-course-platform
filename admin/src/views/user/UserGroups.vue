<template>
  <div class="user-groups">
    <div class="admin-card">
      <div class="admin-card-header">
        用户分组管理
      </div>
      <div class="admin-card-body">
        <!-- 搜索和操作栏 -->
        <div class="admin-actions">
          <el-input
            v-model="searchQuery"
            placeholder="搜索分组名称、描述"
            style="width: 300px"
            clearable
            @input="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          
          <el-select
            v-model="filterStatus"
            placeholder="选择状态"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option label="启用" value="active" />
            <el-option label="禁用" value="inactive" />
          </el-select>
          
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加分组
          </el-button>
          
          <el-button @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
        
        <!-- 分组表格 -->
        <el-table
          v-loading="loading"
          :data="groupList"
          class="admin-table"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="name" label="分组名称" min-width="150" />
          <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
          <el-table-column prop="member_count" label="成员数量" width="100">
            <template #default="{ row }">
              <el-tag type="info">{{ row.member_count || 0 }}</el-tag>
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
              <el-button size="small" type="info" @click="handleManageMembers(row)">
                成员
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
    
    <!-- 分组编辑对话框 -->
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
        <el-form-item label="分组名称" prop="name">
          <el-input
            v-model="formData.name"
            placeholder="请输入分组名称"
            maxlength="50"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item label="分组描述" prop="description">
          <el-input
            v-model="formData.description"
            type="textarea"
            :rows="3"
            placeholder="请输入分组描述"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item label="分组权限" prop="permission_ids">
          <el-tree
            ref="permissionTreeRef"
            :data="allPermissions"
            :props="{ label: 'name', children: 'children' }"
            show-checkbox
            node-key="id"
            :default-checked-keys="formData.permission_ids"
            style="border: 1px solid #dcdfe6; border-radius: 4px; padding: 10px; max-height: 300px; overflow-y: auto"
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
    
    <!-- 成员管理对话框 -->
    <el-dialog
      v-model="memberDialogVisible"
      title="成员管理"
      width="800px"
    >
      <div class="member-container">
        <div class="member-actions">
          <el-input
            v-model="memberSearchQuery"
            placeholder="搜索用户"
            style="width: 200px"
            clearable
            @input="handleMemberSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          
          <el-button type="primary" @click="handleAddMembers">
            <el-icon><Plus /></el-icon>
            添加成员
          </el-button>
        </div>
        
        <el-table
          v-loading="memberLoading"
          :data="memberList"
          class="member-table"
          @selection-change="handleMemberSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column label="头像" width="80">
            <template #default="{ row }">
              <el-avatar :size="40" :src="row.avatar">
                {{ row.username?.charAt(0)?.toUpperCase() }}
              </el-avatar>
            </template>
          </el-table-column>
          <el-table-column prop="username" label="用户名" />
          <el-table-column prop="full_name" label="姓名" />
          <el-table-column prop="email" label="邮箱" />
          <el-table-column prop="role" label="角色">
            <template #default="{ row }">
              <el-tag :type="getRoleType(row.role)">
                {{ getRoleLabel(row.role) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button size="small" type="danger" @click="handleRemoveMember(row)">
                移除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      
      <template #footer>
        <el-button @click="memberDialogVisible = false">关闭</el-button>
        <el-button
          type="danger"
          :disabled="selectedMembers.length === 0"
          @click="handleBatchRemoveMembers"
        >
          批量移除
        </el-button>
      </template>
    </el-dialog>
    
    <!-- 添加成员对话框 -->
    <el-dialog
      v-model="addMemberDialogVisible"
      title="添加成员"
      width="600px"
    >
      <div class="add-member-container">
        <el-input
          v-model="userSearchQuery"
          placeholder="搜索用户"
          style="margin-bottom: 20px"
          clearable
          @input="handleUserSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        
        <el-table
          v-loading="userLoading"
          :data="availableUsers"
          class="user-table"
          @selection-change="handleUserSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column label="头像" width="80">
            <template #default="{ row }">
              <el-avatar :size="40" :src="row.avatar">
                {{ row.username?.charAt(0)?.toUpperCase() }}
              </el-avatar>
            </template>
          </el-table-column>
          <el-table-column prop="username" label="用户名" />
          <el-table-column prop="full_name" label="姓名" />
          <el-table-column prop="email" label="邮箱" />
          <el-table-column prop="role" label="角色">
            <template #default="{ row }">
              <el-tag :type="getRoleType(row.role)">
                {{ getRoleLabel(row.role) }}
              </el-tag>
            </template>
          </el-table-column>
        </el-table>
      </div>
      
      <template #footer>
        <el-button @click="addMemberDialogVisible = false">取消</el-button>
        <el-button
          type="primary"
          :disabled="selectedUsers.length === 0"
          @click="handleConfirmAddMembers"
        >
          确定添加
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Refresh } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import {
  getUserGroupList,
  createUserGroup,
  updateUserGroup,
  deleteUserGroup,
  getGroupMembers,
  addUserToGroup,
  removeUserFromGroup,
  batchAddUsersToGroup,
  batchRemoveUsersFromGroup
} from '@/api/user'
import { getUserList, getPermissionList } from '@/api/user'

// 响应式数据
const loading = ref(false)
const memberLoading = ref(false)
const userLoading = ref(false)
const submitLoading = ref(false)
const dialogVisible = ref(false)
const memberDialogVisible = ref(false)
const addMemberDialogVisible = ref(false)
const groupList = ref([])
const memberList = ref([])
const availableUsers = ref([])
const allPermissions = ref([])
const selectedGroups = ref([])
const selectedMembers = ref([])
const selectedUsers = ref([])
const currentGroup = ref(null)
const searchQuery = ref('')
const memberSearchQuery = ref('')
const userSearchQuery = ref('')
const filterStatus = ref('')
const formRef = ref()
const permissionTreeRef = ref()

// 分页数据
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 表单数据
const formData = reactive({
  id: null,
  name: '',
  description: '',
  permission_ids: [],
  is_active: true
})

// 表单验证规则
const formRules = {
  name: [
    { required: true, message: '请输入分组名称', trigger: 'blur' },
    { min: 2, max: 50, message: '分组名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  description: [
    { max: 200, message: '描述不能超过 200 个字符', trigger: 'blur' }
  ]
}

// 模拟分组数据
const mockGroups = [
  {
    id: 1,
    name: '管理员组',
    description: '系统管理员分组，拥有所有权限',
    member_count: 2,
    permissions: [1, 2, 3, 4],
    is_active: true,
    created_at: '2024-01-01T00:00:00Z'
  },
  {
    id: 2,
    name: '教师组',
    description: '教师用户分组，拥有课程管理权限',
    member_count: 5,
    permissions: [2, 3],
    is_active: true,
    created_at: '2024-01-02T00:00:00Z'
  },
  {
    id: 3,
    name: '学生组',
    description: '学生用户分组，拥有基础学习权限',
    member_count: 100,
    permissions: [1],
    is_active: true,
    created_at: '2024-01-03T00:00:00Z'
  }
]

// 计算属性
const dialogTitle = computed(() => {
  return formData.id ? '编辑分组' : '添加分组'
})

// 获取分组列表
const fetchGroups = async () => {
  loading.value = true
  try {
    // 模拟 API 调用
    await new Promise(resolve => setTimeout(resolve, 500))
    groupList.value = mockGroups
    pagination.total = mockGroups.length
  } catch (error) {
    ElMessage.error('获取分组列表失败')
  } finally {
    loading.value = false
  }
}

// 获取权限数据
const fetchPermissions = async () => {
  try {
    // 模拟权限数据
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

// 获取分组成员
const fetchMembers = async (groupId) => {
  memberLoading.value = true
  try {
    // 模拟成员数据
    await new Promise(resolve => setTimeout(resolve, 300))
    memberList.value = [
      {
        id: 1,
        username: 'admin',
        full_name: '系统管理员',
        email: 'admin@example.com',
        role: 'admin',
        avatar: ''
      },
      {
        id: 2,
        username: 'teacher1',
        full_name: '张老师',
        email: 'teacher1@example.com',
        role: 'teacher',
        avatar: ''
      }
    ]
  } catch (error) {
    ElMessage.error('获取成员列表失败')
  } finally {
    memberLoading.value = false
  }
}

// 获取可用用户
const fetchAvailableUsers = async () => {
  userLoading.value = true
  try {
    // 模拟用户数据
    await new Promise(resolve => setTimeout(resolve, 300))
    availableUsers.value = [
      {
        id: 3,
        username: 'student1',
        full_name: '李同学',
        email: 'student1@example.com',
        role: 'student',
        avatar: ''
      },
      {
        id: 4,
        username: 'student2',
        full_name: '王同学',
        email: 'student2@example.com',
        role: 'student',
        avatar: ''
      }
    ]
  } catch (error) {
    ElMessage.error('获取用户列表失败')
  } finally {
    userLoading.value = false
  }
}

// 搜索处理
const handleSearch = () => {
  pagination.page = 1
  fetchGroups()
}

const handleMemberSearch = () => {
  // 实现成员搜索逻辑
}

const handleUserSearch = () => {
  // 实现用户搜索逻辑
}

// 刷新
const handleRefresh = () => {
  searchQuery.value = ''
  filterStatus.value = ''
  fetchGroups()
}

// 添加分组
const handleAdd = () => {
  resetForm()
  dialogVisible.value = true
}

// 编辑分组
const handleEdit = (row) => {
  resetForm()
  Object.assign(formData, {
    id: row.id,
    name: row.name,
    description: row.description,
    permission_ids: row.permissions || [],
    is_active: row.is_active
  })
  dialogVisible.value = true
}

// 管理成员
const handleManageMembers = (row) => {
  currentGroup.value = row
  fetchMembers(row.id)
  memberDialogVisible.value = true
}

// 管理权限
const handleManagePermissions = (row) => {
  handleEdit(row)
}

// 删除分组
const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除分组 "${row.name}" 吗？删除后该分组下的所有成员将失去分组权限。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await deleteUserGroup(row.id)
    ElMessage.success('删除成功')
    fetchGroups()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 状态变更
const handleStatusChange = async (row) => {
  try {
    await updateUserGroup(row.id, { is_active: row.is_active })
    ElMessage.success(`分组 ${row.name} 状态已更新`)
  } catch (error) {
    // 恢复原状态
    row.is_active = !row.is_active
    ElMessage.error('状态更新失败')
  }
}

// 添加成员
const handleAddMembers = () => {
  fetchAvailableUsers()
  addMemberDialogVisible.value = true
}

// 确认添加成员
const handleConfirmAddMembers = async () => {
  try {
    await batchAddUsersToGroup({
      group_id: currentGroup.value.id,
      user_ids: selectedUsers.value.map(u => u.id)
    })
    ElMessage.success('成员添加成功')
    addMemberDialogVisible.value = false
    fetchMembers(currentGroup.value.id)
    fetchGroups() // 刷新成员数量
  } catch (error) {
    ElMessage.error('成员添加失败')
  }
}

// 移除成员
const handleRemoveMember = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要将用户 "${row.username}" 从分组中移除吗？`,
      '确认移除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await removeUserFromGroup({
      group_id: currentGroup.value.id,
      user_id: row.id
    })
    ElMessage.success('移除成功')
    fetchMembers(currentGroup.value.id)
    fetchGroups() // 刷新成员数量
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('移除失败')
    }
  }
}

// 批量移除成员
const handleBatchRemoveMembers = async () => {
  try {
    await ElMessageBox.confirm(
      `确定要批量移除 ${selectedMembers.value.length} 个成员吗？`,
      '确认移除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await batchRemoveUsersFromGroup({
      group_id: currentGroup.value.id,
      user_ids: selectedMembers.value.map(u => u.id)
    })
    ElMessage.success('批量移除成功')
    fetchMembers(currentGroup.value.id)
    fetchGroups() // 刷新成员数量
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量移除失败')
    }
  }
}

// 选择变更
const handleSelectionChange = (selection) => {
  selectedGroups.value = selection
}

const handleMemberSelectionChange = (selection) => {
  selectedMembers.value = selection
}

const handleUserSelectionChange = (selection) => {
  selectedUsers.value = selection
}

// 分页处理
const handleSizeChange = (size) => {
  pagination.pageSize = size
  fetchGroups()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchGroups()
}

// 提交表单
const handleSubmit = async () => {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitLoading.value = true
    
    // 获取选中的权限
    const checkedKeys = permissionTreeRef.value?.getCheckedKeys() || []
    const data = {
      ...formData,
      permission_ids: checkedKeys
    }
    delete data.id
    
    if (formData.id) {
      await updateUserGroup(formData.id, data)
      ElMessage.success('更新成功')
    } else {
      await createUserGroup(data)
      ElMessage.success('创建成功')
    }
    
    dialogVisible.value = false
    fetchGroups()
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
    name: '',
    description: '',
    permission_ids: [],
    is_active: true
  })
  formRef.value?.clearValidate()
}

// 工具函数
const getRoleType = (role) => {
  const types = {
    admin: 'danger',
    teacher: 'warning',
    student: 'info'
  }
  return types[role] || 'info'
}

const getRoleLabel = (role) => {
  const labels = {
    admin: '管理员',
    teacher: '教师',
    student: '学生'
  }
  return labels[role] || role
}

const formatDate = (date) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

// 初始化
onMounted(() => {
  fetchGroups()
  fetchPermissions()
})
</script>

<style scoped>
.user-groups {
  padding: 0;
}

.member-container,
.add-member-container {
  max-height: 500px;
  overflow-y: auto;
}

.member-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.member-table,
.user-table {
  margin-top: 10px;
}
</style>