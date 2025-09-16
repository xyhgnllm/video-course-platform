<template>
  <div class="user-list">
    <div class="admin-card">
      <div class="admin-card-header">
        用户管理
      </div>
      <div class="admin-card-body">
        <!-- 搜索和操作栏 -->
        <div class="admin-actions">
          <el-input
            v-model="searchQuery"
            placeholder="搜索用户名、邮箱、手机号"
            style="width: 300px"
            clearable
            @input="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          
          <el-select
            v-model="filterRole"
            placeholder="选择角色"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option label="管理员" value="admin" />
            <el-option label="教师" value="teacher" />
            <el-option label="学生" value="student" />
          </el-select>
          
          <el-select
            v-model="filterStatus"
            placeholder="选择状态"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option label="正常" value="active" />
            <el-option label="禁用" value="inactive" />
          </el-select>
          
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加用户
          </el-button>
          
          <el-button @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
          
          <el-dropdown @command="handleBatchAction">
            <el-button :disabled="selectedUsers.length === 0">
              批量操作
              <el-icon><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="activate">批量启用</el-dropdown-item>
                <el-dropdown-item command="deactivate">批量禁用</el-dropdown-item>
                <el-dropdown-item command="resetPassword">批量重置密码</el-dropdown-item>
                <el-dropdown-item command="delete" divided>批量删除</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
        
        <!-- 用户表格 -->
        <el-table
          v-loading="loading"
          :data="userList"
          class="admin-table"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column label="头像" width="80">
            <template #default="{ row }">
              <el-avatar :size="40" :src="row.avatar">
                {{ row.username?.charAt(0)?.toUpperCase() }}
              </el-avatar>
            </template>
          </el-table-column>
          <el-table-column prop="username" label="用户名" min-width="120" />
          <el-table-column prop="full_name" label="姓名" min-width="120" />
          <el-table-column prop="email" label="邮箱" min-width="180" show-overflow-tooltip />
          <el-table-column prop="phone" label="手机号" width="120" />
          <el-table-column prop="role" label="角色" width="100">
            <template #default="{ row }">
              <el-tag :type="getRoleType(row.role)">
                {{ getRoleLabel(row.role) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="分组" width="120">
            <template #default="{ row }">
              <el-tag
                v-for="group in row.groups"
                :key="group.id"
                size="small"
                style="margin-right: 4px"
              >
                {{ group.name }}
              </el-tag>
              <span v-if="!row.groups || row.groups.length === 0" class="text-muted">无</span>
            </template>
          </el-table-column>
          <el-table-column label="标签" width="150">
            <template #default="{ row }">
              <el-tag
                v-for="tag in row.tags"
                :key="tag.id"
                size="small"
                type="info"
                style="margin-right: 4px"
              >
                {{ tag.name }}
              </el-tag>
              <span v-if="!row.tags || row.tags.length === 0" class="text-muted">无</span>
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
          <el-table-column prop="last_login_at" label="最后登录" width="180">
            <template #default="{ row }">
              <span v-if="row.last_login_at">{{ formatDate(row.last_login_at) }}</span>
              <span v-else class="text-muted">从未登录</span>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="注册时间" width="180">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="250" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="handleEdit(row)">
                编辑
              </el-button>
              <el-button size="small" type="info" @click="handleManagePermissions(row)">
                权限
              </el-button>
              <el-button size="small" type="warning" @click="handleResetPassword(row)">
                重置密码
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
    
    <!-- 用户编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="700px"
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
            <el-form-item label="用户名" prop="username">
              <el-input
                v-model="formData.username"
                placeholder="请输入用户名"
                :disabled="!!formData.id"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="邮箱" prop="email">
              <el-input
                v-model="formData.email"
                placeholder="请输入邮箱"
                type="email"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="姓名" prop="full_name">
              <el-input
                v-model="formData.full_name"
                placeholder="请输入真实姓名"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="手机号" prop="phone">
              <el-input
                v-model="formData.phone"
                placeholder="请输入手机号"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="角色" prop="role">
              <el-select v-model="formData.role" placeholder="请选择角色" style="width: 100%">
                <el-option label="管理员" value="admin" />
                <el-option label="教师" value="teacher" />
                <el-option label="学生" value="student" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态" prop="is_active">
              <el-switch
                v-model="formData.is_active"
                active-text="正常"
                inactive-text="禁用"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item v-if="!formData.id" label="密码" prop="password">
          <el-input
            v-model="formData.password"
            type="password"
            placeholder="请输入密码"
            show-password
          />
        </el-form-item>
        
        <el-form-item label="用户分组" prop="group_ids">
          <el-select
            v-model="formData.group_ids"
            multiple
            placeholder="请选择用户分组"
            style="width: 100%"
          >
            <el-option
              v-for="group in groupOptions"
              :key="group.id"
              :label="group.name"
              :value="group.id"
            />
          </el-select>
        </el-form-item>
        
        <el-form-item label="用户标签" prop="tag_ids">
          <el-select
            v-model="formData.tag_ids"
            multiple
            placeholder="请选择用户标签"
            style="width: 100%"
          >
            <el-option
              v-for="tag in tagOptions"
              :key="tag.id"
              :label="tag.name"
              :value="tag.id"
            />
          </el-select>
        </el-form-item>
        
        <el-form-item label="头像" prop="avatar">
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
                  v-if="formData.avatar"
                  :src="formData.avatar"
                  class="uploaded-image"
                  fit="cover"
                />
                <div v-else class="upload-placeholder">
                  <el-icon><Plus /></el-icon>
                  <div>点击上传头像</div>
                </div>
              </div>
            </el-upload>
            <el-button
              v-if="formData.avatar"
              size="small"
              type="danger"
              @click="removeAvatar"
            >
              删除头像
            </el-button>
          </div>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">
          确定
        </el-button>
      </template>
    </el-dialog>
    
    <!-- 权限管理对话框 -->
    <el-dialog
      v-model="permissionDialogVisible"
      title="权限管理"
      width="800px"
    >
      <div class="permission-container">
        <el-alert
          title="权限说明"
          description="用户的最终权限 = 角色权限 + 分组权限 + 标签权限 + 个人权限"
          type="info"
          :closable="false"
          style="margin-bottom: 20px"
        />
        
        <el-tabs v-model="activePermissionTab">
          <el-tab-pane label="角色权限" name="role">
            <div class="permission-section">
              <h4>当前角色：{{ getRoleLabel(currentUser?.role) }}</h4>
              <el-tree
                :data="rolePermissions"
                :props="{ label: 'name', children: 'children' }"
                show-checkbox
                node-key="id"
                :default-checked-keys="currentUser?.rolePermissionIds || []"
                disabled
              />
            </div>
          </el-tab-pane>
          
          <el-tab-pane label="个人权限" name="user">
            <div class="permission-section">
              <el-tree
                ref="userPermissionTreeRef"
                :data="allPermissions"
                :props="{ label: 'name', children: 'children' }"
                show-checkbox
                node-key="id"
                :default-checked-keys="currentUser?.userPermissionIds || []"
              />
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
      
      <template #footer>
        <el-button @click="permissionDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSavePermissions">
          保存权限
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Refresh, ArrowDown } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import {
  getUserList,
  createUser,
  updateUser,
  deleteUser,
  batchOperateUsers,
  resetUserPassword,
  toggleUserStatus,
  getUserPermissions,
  updateUserPermissions,
  getPermissionList,
  getRolePermissions
} from '@/api/user'
import { getUserGroupList, getUserTagList } from '@/api/user'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

// 响应式数据
const loading = ref(false)
const submitLoading = ref(false)
const dialogVisible = ref(false)
const permissionDialogVisible = ref(false)
const userList = ref([])
const selectedUsers = ref([])
const groupOptions = ref([])
const tagOptions = ref([])
const allPermissions = ref([])
const rolePermissions = ref([])
const currentUser = ref(null)
const searchQuery = ref('')
const filterRole = ref('')
const filterStatus = ref('')
const activePermissionTab = ref('role')
const formRef = ref()
const userPermissionTreeRef = ref()

// 分页数据
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 表单数据
const formData = reactive({
  id: null,
  username: '',
  email: '',
  full_name: '',
  phone: '',
  role: 'student',
  password: '',
  avatar: '',
  is_active: true,
  group_ids: [],
  tag_ids: []
})

// 表单验证规则
const formRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名长度在 3 到 20 个字符', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '用户名只能包含字母、数字和下划线', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  full_name: [
    { required: true, message: '请输入姓名', trigger: 'blur' },
    { min: 2, max: 20, message: '姓名长度在 2 到 20 个字符', trigger: 'blur' }
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ],
  role: [
    { required: true, message: '请选择角色', trigger: 'change' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度在 6 到 20 个字符', trigger: 'blur' }
  ]
}

// 模拟用户数据
const mockUsers = [
  {
    id: 1,
    username: 'admin',
    full_name: '系统管理员',
    email: 'admin@example.com',
    phone: '13800138000',
    role: 'admin',
    is_active: true,
    avatar: '',
    groups: [{ id: 1, name: '管理员组' }],
    tags: [{ id: 1, name: 'VIP' }],
    last_login_at: '2024-01-15T10:30:00Z',
    created_at: '2024-01-01T00:00:00Z'
  },
  {
    id: 2,
    username: 'teacher1',
    full_name: '张老师',
    email: 'teacher1@example.com',
    phone: '13800138001',
    role: 'teacher',
    is_active: true,
    avatar: '',
    groups: [{ id: 2, name: '教师组' }],
    tags: [{ id: 2, name: '认证教师' }],
    last_login_at: '2024-01-14T15:20:00Z',
    created_at: '2024-01-02T00:00:00Z'
  },
  {
    id: 3,
    username: 'student1',
    full_name: '李同学',
    email: 'student1@example.com',
    phone: '13800138002',
    role: 'student',
    is_active: true,
    avatar: '',
    groups: [{ id: 3, name: '学生组' }],
    tags: [],
    last_login_at: null,
    created_at: '2024-01-03T00:00:00Z'
  }
]

// 计算属性
const dialogTitle = computed(() => {
  return formData.id ? '编辑用户' : '添加用户'
})

const uploadAction = computed(() => {
  return '/api/upload/image'
})

const uploadHeaders = computed(() => {
  return {
    Authorization: `Bearer ${authStore.token}`
  }
})

// 获取用户列表
const fetchUsers = async () => {
  loading.value = true
  try {
    // 模拟 API 调用
    await new Promise(resolve => setTimeout(resolve, 500))
    userList.value = mockUsers
    pagination.total = mockUsers.length
  } catch (error) {
    ElMessage.error('获取用户列表失败')
  } finally {
    loading.value = false
  }
}

// 获取分组和标签选项
const fetchOptions = async () => {
  try {
    // 模拟分组数据
    groupOptions.value = [
      { id: 1, name: '管理员组' },
      { id: 2, name: '教师组' },
      { id: 3, name: '学生组' }
    ]
    
    // 模拟标签数据
    tagOptions.value = [
      { id: 1, name: 'VIP' },
      { id: 2, name: '认证教师' },
      { id: 3, name: '活跃用户' }
    ]
  } catch (error) {
    console.error('获取选项失败:', error)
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

// 搜索处理
const handleSearch = () => {
  pagination.page = 1
  fetchUsers()
}

// 刷新
const handleRefresh = () => {
  searchQuery.value = ''
  filterRole.value = ''
  filterStatus.value = ''
  fetchUsers()
}

// 添加用户
const handleAdd = () => {
  resetForm()
  dialogVisible.value = true
}

// 编辑用户
const handleEdit = (row) => {
  resetForm()
  Object.assign(formData, {
    id: row.id,
    username: row.username,
    email: row.email,
    full_name: row.full_name,
    phone: row.phone,
    role: row.role,
    avatar: row.avatar,
    is_active: row.is_active,
    group_ids: row.groups?.map(g => g.id) || [],
    tag_ids: row.tags?.map(t => t.id) || []
  })
  dialogVisible.value = true
}

// 管理权限
const handleManagePermissions = async (row) => {
  currentUser.value = row
  try {
    // 获取用户权限
    const userPermissions = await getUserPermissions(row.id)
    currentUser.value.userPermissionIds = userPermissions.data || []
    
    // 获取角色权限
    const rolePerms = await getRolePermissions(row.role)
    rolePermissions.value = rolePerms.data || []
    currentUser.value.rolePermissionIds = rolePerms.data?.map(p => p.id) || []
    
    permissionDialogVisible.value = true
  } catch (error) {
    ElMessage.error('获取权限信息失败')
  }
}

// 重置密码
const handleResetPassword = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要重置用户 "${row.username}" 的密码吗？新密码将发送到用户邮箱。`,
      '确认重置密码',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await resetUserPassword(row.id, { send_email: true })
    ElMessage.success('密码重置成功，新密码已发送到用户邮箱')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('密码重置失败')
    }
  }
}

// 删除用户
const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除用户 "${row.username}" 吗？删除后无法恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await deleteUser(row.id)
    ElMessage.success('删除成功')
    fetchUsers()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 状态变更
const handleStatusChange = async (row) => {
  try {
    await toggleUserStatus(row.id, row.is_active)
    ElMessage.success(`用户 ${row.username} 状态已更新`)
  } catch (error) {
    // 恢复原状态
    row.is_active = !row.is_active
    ElMessage.error('状态更新失败')
  }
}

// 批量操作
const handleBatchAction = async (command) => {
  if (selectedUsers.value.length === 0) {
    ElMessage.warning('请先选择要操作的用户')
    return
  }
  
  try {
    const userIds = selectedUsers.value.map(user => user.id)
    let confirmText = ''
    
    switch (command) {
      case 'activate':
        confirmText = `确定要批量启用 ${userIds.length} 个用户吗？`
        break
      case 'deactivate':
        confirmText = `确定要批量禁用 ${userIds.length} 个用户吗？`
        break
      case 'resetPassword':
        confirmText = `确定要批量重置 ${userIds.length} 个用户的密码吗？`
        break
      case 'delete':
        confirmText = `确定要批量删除 ${userIds.length} 个用户吗？删除后无法恢复。`
        break
    }
    
    await ElMessageBox.confirm(confirmText, '确认操作', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await batchOperateUsers({
      action: command,
      user_ids: userIds
    })
    
    ElMessage.success('批量操作成功')
    fetchUsers()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量操作失败')
    }
  }
}

// 选择变更
const handleSelectionChange = (selection) => {
  selectedUsers.value = selection
}

// 分页处理
const handleSizeChange = (size) => {
  pagination.pageSize = size
  fetchUsers()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchUsers()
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
      await updateUser(formData.id, data)
      ElMessage.success('更新成功')
    } else {
      await createUser(data)
      ElMessage.success('创建成功')
    }
    
    dialogVisible.value = false
    fetchUsers()
  } catch (error) {
    if (error.message) {
      ElMessage.error(error.message)
    }
  } finally {
    submitLoading.value = false
  }
}

// 保存权限
const handleSavePermissions = async () => {
  try {
    const checkedKeys = userPermissionTreeRef.value?.getCheckedKeys() || []
    await updateUserPermissions(currentUser.value.id, {
      permission_ids: checkedKeys
    })
    ElMessage.success('权限保存成功')
    permissionDialogVisible.value = false
  } catch (error) {
    ElMessage.error('权限保存失败')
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
    username: '',
    email: '',
    full_name: '',
    phone: '',
    role: 'student',
    password: '',
    avatar: '',
    is_active: true,
    group_ids: [],
    tag_ids: []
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
    formData.avatar = response.data.url
    ElMessage.success('头像上传成功')
  } else {
    ElMessage.error(response.message || '头像上传失败')
  }
}

const handleUploadError = () => {
  ElMessage.error('头像上传失败')
}

const removeAvatar = () => {
  formData.avatar = ''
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
  fetchUsers()
  fetchOptions()
  fetchPermissions()
})
</script>

<style scoped>
.user-list {
  padding: 0;
}

.text-muted {
  color: #909399;
  font-size: 12px;
}

.upload-container {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.upload-area {
  width: 80px;
  height: 80px;
  border: 2px dashed #dcdfe6;
  border-radius: 50%;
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
  border-radius: 50%;
}

.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #8c939d;
  font-size: 10px;
}

.upload-placeholder .el-icon {
  font-size: 20px;
  margin-bottom: 2px;
}

.permission-container {
  max-height: 500px;
  overflow-y: auto;
}

.permission-section h4 {
  margin: 0 0 16px 0;
  color: #333;
  font-size: 14px;
}

:deep(.el-tree) {
  background: transparent;
}

:deep(.el-tree-node__content) {
  height: 32px;
}
</style>