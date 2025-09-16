<template>
  <div class="system-logs">
    <div class="admin-card">
      <div class="admin-card-header">
        系统日志管理
      </div>
      <div class="admin-card-body">
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <!-- 系统日志 -->
          <el-tab-pane label="系统日志" name="system">
            <div class="log-section">
              <div class="log-filters">
                <el-row :gutter="20">
                  <el-col :span="6">
                    <el-select v-model="filters.level" placeholder="日志级别" clearable @change="handleFilter">
                      <el-option label="DEBUG" value="debug" />
                      <el-option label="INFO" value="info" />
                      <el-option label="WARN" value="warn" />
                      <el-option label="ERROR" value="error" />
                      <el-option label="FATAL" value="fatal" />
                    </el-select>
                  </el-col>
                  <el-col :span="6">
                    <el-input
                      v-model="filters.keyword"
                      placeholder="搜索关键词"
                      clearable
                      @input="handleFilter"
                    >
                      <template #prefix>
                        <el-icon><Search /></el-icon>
                      </template>
                    </el-input>
                  </el-col>
                  <el-col :span="8">
                    <el-date-picker
                      v-model="filters.dateRange"
                      type="datetimerange"
                      range-separator="至"
                      start-placeholder="开始时间"
                      end-placeholder="结束时间"
                      format="YYYY-MM-DD HH:mm:ss"
                      value-format="YYYY-MM-DD HH:mm:ss"
                      @change="handleFilter"
                    />
                  </el-col>
                  <el-col :span="4">
                    <el-button type="primary" @click="handleRefresh">
                      <el-icon><Refresh /></el-icon>
                      刷新
                    </el-button>
                  </el-col>
                </el-row>
              </div>
              
              <div class="log-actions">
                <el-button @click="handleExport">
                  <el-icon><Download /></el-icon>
                  导出日志
                </el-button>
                <el-button type="danger" @click="handleClean">
                  <el-icon><Delete /></el-icon>
                  清理日志
                </el-button>
                <el-switch
                  v-model="autoRefresh"
                  active-text="自动刷新"
                  @change="handleAutoRefresh"
                />
              </div>
              
              <div class="log-table">
                <el-table
                  v-loading="loading"
                  :data="logList"
                  :height="600"
                  stripe
                  size="small"
                >
                  <el-table-column prop="timestamp" label="时间" width="180" />
                  <el-table-column prop="level" label="级别" width="80">
                    <template #default="{ row }">
                      <el-tag :type="getLevelType(row.level)" size="small">
                        {{ row.level }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column prop="module" label="模块" width="120" />
                  <el-table-column prop="message" label="消息" min-width="300" show-overflow-tooltip />
                  <el-table-column prop="source" label="来源" width="150" show-overflow-tooltip />
                  <el-table-column label="操作" width="100">
                    <template #default="{ row }">
                      <el-button size="small" @click="handleViewDetail(row)">
                        详情
                      </el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </div>
              
              <el-pagination
                v-model:current-page="pagination.page"
                v-model:page-size="pagination.pageSize"
                :total="pagination.total"
                :page-sizes="[50, 100, 200, 500]"
                layout="total, sizes, prev, pager, next, jumper"
                @size-change="handleSizeChange"
                @current-change="handleCurrentChange"
                style="margin-top: 20px; justify-content: center"
              />
            </div>
          </el-tab-pane>
          
          <!-- 操作日志 -->
          <el-tab-pane label="操作日志" name="operation">
            <div class="log-section">
              <div class="log-filters">
                <el-row :gutter="20">
                  <el-col :span="6">
                    <el-select v-model="operationFilters.action" placeholder="操作类型" clearable @change="handleOperationFilter">
                      <el-option label="创建" value="create" />
                      <el-option label="更新" value="update" />
                      <el-option label="删除" value="delete" />
                      <el-option label="登录" value="login" />
                      <el-option label="登出" value="logout" />
                    </el-select>
                  </el-col>
                  <el-col :span="6">
                    <el-input
                      v-model="operationFilters.user"
                      placeholder="用户名"
                      clearable
                      @input="handleOperationFilter"
                    />
                  </el-col>
                  <el-col :span="8">
                    <el-date-picker
                      v-model="operationFilters.dateRange"
                      type="datetimerange"
                      range-separator="至"
                      start-placeholder="开始时间"
                      end-placeholder="结束时间"
                      format="YYYY-MM-DD HH:mm:ss"
                      value-format="YYYY-MM-DD HH:mm:ss"
                      @change="handleOperationFilter"
                    />
                  </el-col>
                  <el-col :span="4">
                    <el-button type="primary" @click="handleRefreshOperation">
                      <el-icon><Refresh /></el-icon>
                      刷新
                    </el-button>
                  </el-col>
                </el-row>
              </div>
              
              <div class="log-table">
                <el-table
                  v-loading="operationLoading"
                  :data="operationLogList"
                  :height="600"
                  stripe
                  size="small"
                >
                  <el-table-column prop="timestamp" label="时间" width="180" />
                  <el-table-column prop="user" label="用户" width="120" />
                  <el-table-column prop="action" label="操作" width="100">
                    <template #default="{ row }">
                      <el-tag :type="getActionType(row.action)" size="small">
                        {{ getActionLabel(row.action) }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column prop="resource" label="资源" width="150" />
                  <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
                  <el-table-column prop="ip" label="IP地址" width="120" />
                  <el-table-column prop="status" label="状态" width="80">
                    <template #default="{ row }">
                      <el-tag :type="row.status === 'success' ? 'success' : 'danger'" size="small">
                        {{ row.status === 'success' ? '成功' : '失败' }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column label="操作" width="100">
                    <template #default="{ row }">
                      <el-button size="small" @click="handleViewOperationDetail(row)">
                        详情
                      </el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </div>
            </div>
          </el-tab-pane>
          
          <!-- 错误日志 -->
          <el-tab-pane label="错误日志" name="error">
            <div class="log-section">
              <div class="log-table">
                <el-table
                  v-loading="errorLoading"
                  :data="errorLogList"
                  :height="600"
                  stripe
                  size="small"
                >
                  <el-table-column prop="timestamp" label="时间" width="180" />
                  <el-table-column prop="level" label="级别" width="80">
                    <template #default="{ row }">
                      <el-tag type="danger" size="small">
                        {{ row.level }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column prop="error_type" label="错误类型" width="150" />
                  <el-table-column prop="message" label="错误信息" min-width="300" show-overflow-tooltip />
                  <el-table-column prop="file" label="文件" width="200" show-overflow-tooltip />
                  <el-table-column prop="line" label="行号" width="80" />
                  <el-table-column label="操作" width="100">
                    <template #default="{ row }">
                      <el-button size="small" @click="handleViewErrorDetail(row)">
                        详情
                      </el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </div>
            </div>
          </el-tab-pane>
          
          <!-- 访问日志 -->
          <el-tab-pane label="访问日志" name="access">
            <div class="log-section">
              <div class="log-table">
                <el-table
                  v-loading="accessLoading"
                  :data="accessLogList"
                  :height="600"
                  stripe
                  size="small"
                >
                  <el-table-column prop="timestamp" label="时间" width="180" />
                  <el-table-column prop="method" label="方法" width="80">
                    <template #default="{ row }">
                      <el-tag :type="getMethodType(row.method)" size="small">
                        {{ row.method }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column prop="url" label="URL" min-width="200" show-overflow-tooltip />
                  <el-table-column prop="status" label="状态码" width="100">
                    <template #default="{ row }">
                      <el-tag :type="getStatusType(row.status)" size="small">
                        {{ row.status }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column prop="response_time" label="响应时间" width="100">
                    <template #default="{ row }">
                      {{ row.response_time }}ms
                    </template>
                  </el-table-column>
                  <el-table-column prop="ip" label="IP地址" width="120" />
                  <el-table-column prop="user_agent" label="User Agent" min-width="200" show-overflow-tooltip />
                </el-table>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </div>
    
    <!-- 日志详情对话框 -->
    <el-dialog
      v-model="detailDialogVisible"
      title="日志详情"
      width="800px"
    >
      <div class="log-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="时间">{{ currentLog?.timestamp }}</el-descriptions-item>
          <el-descriptions-item label="级别">
            <el-tag :type="getLevelType(currentLog?.level)" size="small">
              {{ currentLog?.level }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="模块">{{ currentLog?.module }}</el-descriptions-item>
          <el-descriptions-item label="来源">{{ currentLog?.source }}</el-descriptions-item>
          <el-descriptions-item label="消息" :span="2">
            <div class="log-message">{{ currentLog?.message }}</div>
          </el-descriptions-item>
          <el-descriptions-item v-if="currentLog?.stack_trace" label="堆栈跟踪" :span="2">
            <pre class="stack-trace">{{ currentLog?.stack_trace }}</pre>
          </el-descriptions-item>
          <el-descriptions-item v-if="currentLog?.context" label="上下文" :span="2">
            <pre class="context">{{ JSON.stringify(currentLog?.context, null, 2) }}</pre>
          </el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Refresh, Download, Delete } from '@element-plus/icons-vue'
import {
  getSystemLogs,
  getOperationLogs,
  getErrorLogs,
  getAccessLogs,
  exportLogs,
  cleanLogs
} from '@/api/analytics'

// 响应式数据
const loading = ref(false)
const operationLoading = ref(false)
const errorLoading = ref(false)
const accessLoading = ref(false)
const detailDialogVisible = ref(false)
const activeTab = ref('system')
const autoRefresh = ref(false)
const currentLog = ref(null)
const logList = ref([])
const operationLogList = ref([])
const errorLogList = ref([])
const accessLogList = ref([])

let refreshTimer = null

// 分页数据
const pagination = reactive({
  page: 1,
  pageSize: 100,
  total: 0
})

// 过滤器
const filters = reactive({
  level: '',
  keyword: '',
  dateRange: []
})

const operationFilters = reactive({
  action: '',
  user: '',
  dateRange: []
})

// 模拟日志数据
const mockSystemLogs = [
  {
    id: 1,
    timestamp: '2024-01-15 10:30:25',
    level: 'INFO',
    module: 'auth',
    message: '用户登录成功',
    source: 'AuthController.login',
    context: { user_id: 123, ip: '192.168.1.100' }
  },
  {
    id: 2,
    timestamp: '2024-01-15 10:25:15',
    level: 'ERROR',
    module: 'database',
    message: '数据库连接超时',
    source: 'DatabaseConnection.connect',
    stack_trace: 'Error: Connection timeout\n  at Database.connect (db.js:45)\n  at async main (app.js:12)'
  },
  {
    id: 3,
    timestamp: '2024-01-15 10:20:10',
    level: 'WARN',
    module: 'cache',
    message: '缓存命中率低于阈值',
    source: 'CacheManager.checkHitRate'
  }
]

const mockOperationLogs = [
  {
    id: 1,
    timestamp: '2024-01-15 10:30:25',
    user: 'admin',
    action: 'create',
    resource: 'course',
    description: '创建课程《Vue.js 实战》',
    ip: '192.168.1.100',
    status: 'success'
  },
  {
    id: 2,
    timestamp: '2024-01-15 10:25:15',
    user: 'teacher1',
    action: 'update',
    resource: 'lesson',
    description: '更新课时内容',
    ip: '192.168.1.101',
    status: 'success'
  }
]

const mockErrorLogs = [
  {
    id: 1,
    timestamp: '2024-01-15 10:25:15',
    level: 'ERROR',
    error_type: 'DatabaseError',
    message: '数据库连接失败',
    file: '/app/database/connection.js',
    line: 45,
    stack_trace: 'DatabaseError: Connection failed\n  at connect (connection.js:45)'
  }
]

const mockAccessLogs = [
  {
    id: 1,
    timestamp: '2024-01-15 10:30:25',
    method: 'GET',
    url: '/api/courses',
    status: 200,
    response_time: 120,
    ip: '192.168.1.100',
    user_agent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36'
  },
  {
    id: 2,
    timestamp: '2024-01-15 10:30:20',
    method: 'POST',
    url: '/api/auth/login',
    status: 401,
    response_time: 50,
    ip: '192.168.1.101',
    user_agent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36'
  }
]

// 获取系统日志
const fetchSystemLogs = async () => {
  loading.value = true
  try {
    // 模拟 API 调用
    await new Promise(resolve => setTimeout(resolve, 500))
    logList.value = mockSystemLogs
    pagination.total = mockSystemLogs.length
  } catch (error) {
    ElMessage.error('获取系统日志失败')
  } finally {
    loading.value = false
  }
}

// 获取操作日志
const fetchOperationLogs = async () => {
  operationLoading.value = true
  try {
    await new Promise(resolve => setTimeout(resolve, 500))
    operationLogList.value = mockOperationLogs
  } catch (error) {
    ElMessage.error('获取操作日志失败')
  } finally {
    operationLoading.value = false
  }
}

// 获取错误日志
const fetchErrorLogs = async () => {
  errorLoading.value = true
  try {
    await new Promise(resolve => setTimeout(resolve, 500))
    errorLogList.value = mockErrorLogs
  } catch (error) {
    ElMessage.error('获取错误日志失败')
  } finally {
    errorLoading.value = false
  }
}

// 获取访问日志
const fetchAccessLogs = async () => {
  accessLoading.value = true
  try {
    await new Promise(resolve => setTimeout(resolve, 500))
    accessLogList.value = mockAccessLogs
  } catch (error) {
    ElMessage.error('获取访问日志失败')
  } finally {
    accessLoading.value = false
  }
}

// 标签页切换
const handleTabChange = (tabName) => {
  switch (tabName) {
    case 'system':
      fetchSystemLogs()
      break
    case 'operation':
      fetchOperationLogs()
      break
    case 'error':
      fetchErrorLogs()
      break
    case 'access':
      fetchAccessLogs()
      break
  }
}

// 过滤处理
const handleFilter = () => {
  fetchSystemLogs()
}

const handleOperationFilter = () => {
  fetchOperationLogs()
}

// 刷新
const handleRefresh = () => {
  fetchSystemLogs()
}

const handleRefreshOperation = () => {
  fetchOperationLogs()
}

// 自动刷新
const handleAutoRefresh = (enabled) => {
  if (enabled) {
    refreshTimer = setInterval(() => {
      switch (activeTab.value) {
        case 'system':
          fetchSystemLogs()
          break
        case 'operation':
          fetchOperationLogs()
          break
        case 'error':
          fetchErrorLogs()
          break
        case 'access':
          fetchAccessLogs()
          break
      }
    }, 30000) // 30秒刷新一次
  } else {
    if (refreshTimer) {
      clearInterval(refreshTimer)
      refreshTimer = null
    }
  }
}

// 导出日志
const handleExport = async () => {
  try {
    const params = {
      type: activeTab.value,
      filters: activeTab.value === 'system' ? filters : operationFilters
    }
    await exportLogs(params)
    ElMessage.success('日志导出成功')
  } catch (error) {
    ElMessage.error('日志导出失败')
  }
}

// 清理日志
const handleClean = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要清理日志吗？此操作不可恢复。',
      '确认清理',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await cleanLogs({ type: activeTab.value })
    ElMessage.success('日志清理成功')
    handleRefresh()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('日志清理失败')
    }
  }
}

// 查看详情
const handleViewDetail = (row) => {
  currentLog.value = row
  detailDialogVisible.value = true
}

const handleViewOperationDetail = (row) => {
  currentLog.value = row
  detailDialogVisible.value = true
}

const handleViewErrorDetail = (row) => {
  currentLog.value = row
  detailDialogVisible.value = true
}

// 分页处理
const handleSizeChange = (size) => {
  pagination.pageSize = size
  fetchSystemLogs()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchSystemLogs()
}

// 工具函数
const getLevelType = (level) => {
  const types = {
    DEBUG: 'info',
    INFO: 'success',
    WARN: 'warning',
    ERROR: 'danger',
    FATAL: 'danger'
  }
  return types[level] || 'info'
}

const getActionType = (action) => {
  const types = {
    create: 'success',
    update: 'warning',
    delete: 'danger',
    login: 'primary',
    logout: 'info'
  }
  return types[action] || 'info'
}

const getActionLabel = (action) => {
  const labels = {
    create: '创建',
    update: '更新',
    delete: '删除',
    login: '登录',
    logout: '登出'
  }
  return labels[action] || action
}

const getMethodType = (method) => {
  const types = {
    GET: 'success',
    POST: 'primary',
    PUT: 'warning',
    DELETE: 'danger'
  }
  return types[method] || 'info'
}

const getStatusType = (status) => {
  if (status >= 200 && status < 300) return 'success'
  if (status >= 300 && status < 400) return 'warning'
  if (status >= 400 && status < 500) return 'danger'
  if (status >= 500) return 'danger'
  return 'info'
}

// 生命周期
onMounted(() => {
  fetchSystemLogs()
})

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
  }
})
</script>

<style scoped>
.system-logs {
  padding: 0;
}

.log-section {
  padding: 20px 0;
}

.log-filters {
  margin-bottom: 20px;
}

.log-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.log-table {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: hidden;
}

.log-detail {
  max-height: 600px;
  overflow-y: auto;
}

.log-message {
  word-break: break-all;
  white-space: pre-wrap;
}

.stack-trace,
.context {
  background: #f5f7fa;
  padding: 12px;
  border-radius: 4px;
  font-size: 12px;
  line-height: 1.4;
  overflow-x: auto;
  max-height: 300px;
  overflow-y: auto;
}

:deep(.el-table .cell) {
  word-break: break-all;
}

:deep(.el-descriptions__body .el-descriptions__table .el-descriptions__cell) {
  vertical-align: top;
}
</style>