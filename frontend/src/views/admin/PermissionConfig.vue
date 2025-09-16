<template>
  <div class="permission-config-page">
    <div class="page-header">
      <h1 class="page-title">权限配置管理</h1>
      <div class="page-actions">
        <button @click="showCreateModal = true" class="btn btn-primary">
          <span class="icon">➕</span>
          创建权限配置
        </button>
        <button @click="showBatchModal = true" class="btn btn-secondary">
          <span class="icon">📋</span>
          批量操作
        </button>
        <button @click="showTemplateModal = true" class="btn btn-info">
          <span class="icon">📄</span>
          权限模板
        </button>
      </div>
    </div>

    <!-- 筛选器 -->
    <div class="filters-section">
      <div class="filters-grid">
        <div class="filter-group">
          <label>资源类型</label>
          <select v-model="filters.resourceType" @change="loadPermissions">
            <option value="">全部</option>
            <option value="course">课程</option>
            <option value="category">分类</option>
          </select>
        </div>
        
        <div class="filter-group">
          <label>目标类型</label>
          <select v-model="filters.targetType" @change="loadPermissions">
            <option value="">全部</option>
            <option value="user">用户</option>
            <option value="group">用户组</option>
            <option value="tag">用户标签</option>
          </select>
        </div>
        
        <div class="filter-group">
          <label>状态</label>
          <select v-model="filters.isActive" @change="loadPermissions">
            <option value="">全部</option>
            <option value="true">活跃</option>
            <option value="false">非活跃</option>
          </select>
        </div>
        
        <div class="filter-group">
          <label>时间限制</label>
          <select v-model="filters.timeFilter" @change="loadPermissions">
            <option value="">全部</option>
            <option value="active">当前有效</option>
            <option value="expired">已过期</option>
            <option value="future">未来生效</option>
          </select>
        </div>
      </div>
    </div>

    <!-- 权限配置列表 -->
    <div class="permissions-table">
      <div class="table-header">
        <div class="table-actions">
          <button @click="expireTimeBasedPermissions" class="btn btn-warning btn-sm">
            <span class="icon">⏰</span>
            清理过期权限
          </button>
          <button @click="refreshPermissions" class="btn btn-outline btn-sm">
            <span class="icon">🔄</span>
            刷新
          </button>
        </div>
      </div>

      <div class="table-container">
        <table class="permissions-table">
          <thead>
            <tr>
              <th>
                <input type="checkbox" v-model="selectAll" @change="toggleSelectAll">
              </th>
              <th>资源</th>
              <th>目标</th>
              <th>权限</th>
              <th>时间限制</th>
              <th>状态</th>
              <th>优先级</th>
              <th>创建时间</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="permission in permissions" :key="permission.id" 
                :class="{ 'expired': isExpired(permission), 'future': isFuture(permission) }">
              <td>
                <input type="checkbox" v-model="selectedPermissions" :value="permission.id">
              </td>
              <td>
                <div class="resource-info">
                  <span class="resource-type">{{ getResourceTypeLabel(permission.resource_type) }}</span>
                  <span class="resource-name">{{ permission.resource_name }}</span>
                </div>
              </td>
              <td>
                <div class="target-info">
                  <span class="target-type">{{ getTargetTypeLabel(permission.target_type) }}</span>
                  <span class="target-name">{{ permission.target_name }}</span>
                </div>
              </td>
              <td>
                <div class="permissions-list">
                  <span v-for="perm in permission.permissions" :key="perm" class="permission-tag">
                    {{ getPermissionLabel(perm) }}
                  </span>
                </div>
              </td>
              <td>
                <div class="time-info" v-if="permission.start_time || permission.end_time">
                  <div v-if="permission.start_time" class="time-start">
                    开始: {{ formatDateTime(permission.start_time) }}
                  </div>
                  <div v-if="permission.end_time" class="time-end">
                    结束: {{ formatDateTime(permission.end_time) }}
                  </div>
                  <div class="time-status">
                    <span :class="getTimeStatusClass(permission)">
                      {{ getTimeStatusLabel(permission) }}
                    </span>
                  </div>
                </div>
                <span v-else class="no-time-limit">无时间限制</span>
              </td>
              <td>
                <span :class="['status-badge', permission.is_active ? 'active' : 'inactive']">
                  {{ permission.is_active ? '活跃' : '非活跃' }}
                </span>
              </td>
              <td>
                <span class="priority-badge" :class="getPriorityClass(permission.priority)">
                  {{ permission.priority }}
                </span>
              </td>
              <td>{{ formatDateTime(permission.created_at) }}</td>
              <td>
                <div class="action-buttons">
                  <button @click="editPermission(permission)" class="btn-icon" title="编辑">
                    ✏️
                  </button>
                  <button @click="togglePermissionStatus(permission)" class="btn-icon" 
                          :title="permission.is_active ? '停用' : '启用'">
                    {{ permission.is_active ? '⏸️' : '▶️' }}
                  </button>
                  <button @click="deletePermission(permission)" class="btn-icon" title="删除">
                    🗑️
                  </button>
                  <button @click="viewPermissionDetails(permission)" class="btn-icon" title="详情">
                    👁️
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 分页 -->
      <div class="pagination" v-if="totalPages > 1">
        <button @click="changePage(currentPage - 1)" :disabled="currentPage <= 1" class="btn btn-sm">
          上一页
        </button>
        <span class="page-info">
          第 {{ currentPage }} 页，共 {{ totalPages }} 页
        </span>
        <button @click="changePage(currentPage + 1)" :disabled="currentPage >= totalPages" class="btn btn-sm">
          下一页
        </button>
      </div>
    </div>
  </div>
</template>
<sc
ript>
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import api from '@/api/client'

export default {
  name: 'PermissionConfig',
  setup() {
    const router = useRouter()
    
    // 响应式数据
    const permissions = ref([])
    const selectedPermissions = ref([])
    const currentPage = ref(1)
    const totalPages = ref(1)
    const loading = ref(false)
    const saving = ref(false)
    
    // 模态框状态
    const showCreateModal = ref(false)
    const showBatchModal = ref(false)
    const showTemplateModal = ref(false)
    const editingPermission = ref(null)
    
    // 筛选器
    const filters = reactive({
      resourceType: '',
      targetType: '',
      isActive: '',
      timeFilter: ''
    })
    
    // 计算属性
    const selectAll = computed({
      get: () => selectedPermissions.value.length === permissions.value.length && permissions.value.length > 0,
      set: (value) => {
        if (value) {
          selectedPermissions.value = permissions.value.map(p => p.id)
        } else {
          selectedPermissions.value = []
        }
      }
    })
    
    // 方法
    const loadPermissions = async () => {
      loading.value = true
      try {
        const params = {
          page: currentPage.value,
          page_size: 20,
          ...filters
        }
        
        const response = await api.get('/admin/permissions/configs', { params })
        permissions.value = response.data.data
        totalPages.value = response.data.total_pages
      } catch (error) {
        console.error('Failed to load permissions:', error)
      } finally {
        loading.value = false
      }
    }
    
    const editPermission = (permission) => {
      editingPermission.value = permission
      showCreateModal.value = true
    }
    
    const deletePermission = async (permission) => {
      if (!confirm('确定要删除这个权限配置吗？')) return
      
      try {
        await api.delete(`/admin/permissions/configs/${permission.id}`)
        loadPermissions()
      } catch (error) {
        console.error('Failed to delete permission:', error)
      }
    }
    
    const togglePermissionStatus = async (permission) => {
      try {
        await api.put(`/admin/permissions/configs/${permission.id}`, {
          is_active: !permission.is_active
        })
        loadPermissions()
      } catch (error) {
        console.error('Failed to toggle permission status:', error)
      }
    }
    
    const expireTimeBasedPermissions = async () => {
      if (!confirm('确定要清理所有过期的时间限制权限吗？')) return
      
      try {
        const response = await api.post('/admin/permissions/time-based/expire')
        alert(`成功清理了 ${response.data.successful} 个过期权限`)
        loadPermissions()
      } catch (error) {
        console.error('Failed to expire permissions:', error)
      }
    }
    
    // 工具方法
    const getResourceTypeLabel = (type) => {
      const labels = { course: '课程', category: '分类' }
      return labels[type] || type
    }
    
    const getTargetTypeLabel = (type) => {
      const labels = { user: '用户', group: '用户组', tag: '用户标签' }
      return labels[type] || type
    }
    
    const getPermissionLabel = (permission) => {
      const labels = { view: '查看', download: '下载' }
      return labels[permission] || permission
    }
    
    const formatDateTime = (dateTime) => {
      return new Date(dateTime).toLocaleString('zh-CN')
    }
    
    const isExpired = (permission) => {
      if (!permission.end_time) return false
      return new Date(permission.end_time) < new Date()
    }
    
    const isFuture = (permission) => {
      if (!permission.start_time) return false
      return new Date(permission.start_time) > new Date()
    }
    
    const getTimeStatusClass = (permission) => {
      if (isExpired(permission)) return 'expired'
      if (isFuture(permission)) return 'future'
      return 'active'
    }
    
    const getTimeStatusLabel = (permission) => {
      if (isExpired(permission)) return '已过期'
      if (isFuture(permission)) return '未来生效'
      return '当前有效'
    }
    
    const getPriorityClass = (priority) => {
      if (priority >= 80) return 'high'
      if (priority >= 50) return 'medium'
      return 'low'
    }
    
    const toggleSelectAll = () => {
      // selectAll 计算属性会自动处理
    }
    
    const changePage = (page) => {
      currentPage.value = page
      loadPermissions()
    }
    
    const refreshPermissions = () => {
      loadPermissions()
    }
    
    const viewPermissionDetails = (permission) => {
      // 显示权限详情
      console.log('View permission details:', permission)
    }
    
    // 生命周期
    onMounted(() => {
      loadPermissions()
    })
    
    return {
      // 数据
      permissions,
      selectedPermissions,
      currentPage,
      totalPages,
      loading,
      saving,
      
      // 模态框状态
      showCreateModal,
      showBatchModal,
      showTemplateModal,
      editingPermission,
      
      // 表单数据
      filters,
      
      // 计算属性
      selectAll,
      
      // 方法
      loadPermissions,
      editPermission,
      deletePermission,
      togglePermissionStatus,
      expireTimeBasedPermissions,
      
      // 工具方法
      getResourceTypeLabel,
      getTargetTypeLabel,
      getPermissionLabel,
      formatDateTime,
      isExpired,
      isFuture,
      getTimeStatusClass,
      getTimeStatusLabel,
      getPriorityClass,
      toggleSelectAll,
      changePage,
      refreshPermissions,
      viewPermissionDetails
    }
  }
}
</script><
style scoped>
.permission-config-page {
  padding: 2rem;
  max-width: 1400px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
  padding-bottom: 1rem;
  border-bottom: 2px solid #e5e7eb;
}

.page-title {
  font-size: 2rem;
  font-weight: 700;
  color: #1f2937;
  margin: 0;
}

.page-actions {
  display: flex;
  gap: 1rem;
}

.btn {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 8px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s ease;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.btn-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.btn-secondary {
  background: #6b7280;
  color: white;
}

.btn-info {
  background: #06b6d4;
  color: white;
}

.btn-warning {
  background: #f59e0b;
  color: white;
}

.btn-outline {
  background: transparent;
  border: 2px solid #d1d5db;
  color: #374151;
}

.btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none;
}

.filters-section {
  background: white;
  padding: 1.5rem;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  margin-bottom: 2rem;
}

.filters-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.filter-group {
  display: flex;
  flex-direction: column;
}

.filter-group label {
  font-weight: 600;
  color: #374151;
  margin-bottom: 0.5rem;
}

.filter-group select {
  padding: 0.75rem;
  border: 2px solid #d1d5db;
  border-radius: 8px;
  font-size: 0.875rem;
}

.permissions-table {
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.table-header {
  padding: 1rem 1.5rem;
  background: #f9fafb;
  border-bottom: 1px solid #e5e7eb;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.table-actions {
  display: flex;
  gap: 0.5rem;
}

.btn-sm {
  padding: 0.5rem 1rem;
  font-size: 0.875rem;
}

.table-container {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th, td {
  padding: 1rem;
  text-align: left;
  border-bottom: 1px solid #e5e7eb;
}

th {
  background: #f9fafb;
  font-weight: 600;
  color: #374151;
}

tr:hover {
  background: #f9fafb;
}

tr.expired {
  background: #fef2f2;
}

tr.future {
  background: #f0f9ff;
}

.resource-info, .target-info {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.resource-type, .target-type {
  font-size: 0.75rem;
  color: #6b7280;
  text-transform: uppercase;
  font-weight: 600;
}

.resource-name, .target-name {
  font-weight: 500;
  color: #1f2937;
}

.permissions-list {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.permission-tag {
  padding: 0.25rem 0.75rem;
  background: #dbeafe;
  color: #1e40af;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 600;
}

.time-info {
  font-size: 0.875rem;
}

.time-start, .time-end {
  margin-bottom: 0.25rem;
}

.time-status {
  margin-top: 0.5rem;
}

.time-status .active {
  color: #059669;
  font-weight: 600;
}

.time-status .expired {
  color: #dc2626;
  font-weight: 600;
}

.time-status .future {
  color: #0284c7;
  font-weight: 600;
}

.no-time-limit {
  color: #6b7280;
  font-style: italic;
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 600;
}

.status-badge.active {
  background: #d1fae5;
  color: #065f46;
}

.status-badge.inactive {
  background: #fee2e2;
  color: #991b1b;
}

.priority-badge {
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 600;
}

.priority-badge.high {
  background: #fecaca;
  color: #991b1b;
}

.priority-badge.medium {
  background: #fed7aa;
  color: #9a3412;
}

.priority-badge.low {
  background: #d1fae5;
  color: #065f46;
}

.action-buttons {
  display: flex;
  gap: 0.5rem;
}

.btn-icon {
  padding: 0.5rem;
  border: none;
  background: transparent;
  cursor: pointer;
  border-radius: 4px;
  transition: background 0.2s ease;
}

.btn-icon:hover {
  background: #f3f4f6;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 1rem;
  padding: 1rem;
  background: #f9fafb;
}

.page-info {
  color: #6b7280;
  font-size: 0.875rem;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .permission-config-page {
    padding: 1rem;
  }
  
  .page-header {
    flex-direction: column;
    gap: 1rem;
    align-items: stretch;
  }
  
  .page-actions {
    justify-content: center;
  }
  
  .filters-grid {
    grid-template-columns: 1fr;
  }
  
  .table-container {
    font-size: 0.875rem;
  }
  
  th, td {
    padding: 0.5rem;
  }
}
</style>