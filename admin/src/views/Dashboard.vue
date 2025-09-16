<template>
  <div class="dashboard">
    <div class="dashboard-header">
      <h2>数据看板</h2>
      <div class="header-actions">
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          format="YYYY-MM-DD"
          value-format="YYYY-MM-DD"
          @change="handleDateChange"
        />
        <el-button @click="handleRefresh">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
        <el-button type="primary" @click="handleExport">
          <el-icon><Download /></el-icon>
          导出报告
        </el-button>
      </div>
    </div>
    
    <!-- 实时统计卡片 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stats-card primary">
          <div class="stats-icon">
            <el-icon><User /></el-icon>
          </div>
          <div class="stats-content">
            <div class="stats-number">{{ formatNumber(stats.totalUsers) }}</div>
            <div class="stats-label">总用户数</div>
            <div class="stats-change" :class="{ positive: stats.userGrowth > 0, negative: stats.userGrowth < 0 }">
              <el-icon v-if="stats.userGrowth > 0"><TrendCharts /></el-icon>
              <el-icon v-else><Bottom /></el-icon>
              {{ Math.abs(stats.userGrowth) }}%
            </div>
          </div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stats-card success">
          <div class="stats-icon">
            <el-icon><Reading /></el-icon>
          </div>
          <div class="stats-content">
            <div class="stats-number">{{ formatNumber(stats.totalCourses) }}</div>
            <div class="stats-label">总课程数</div>
            <div class="stats-change" :class="{ positive: stats.courseGrowth > 0, negative: stats.courseGrowth < 0 }">
              <el-icon v-if="stats.courseGrowth > 0"><TrendCharts /></el-icon>
              <el-icon v-else><Bottom /></el-icon>
              {{ Math.abs(stats.courseGrowth) }}%
            </div>
          </div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stats-card warning">
          <div class="stats-icon">
            <el-icon><VideoPlay /></el-icon>
          </div>
          <div class="stats-content">
            <div class="stats-number">{{ formatNumber(stats.totalLessons) }}</div>
            <div class="stats-label">总课时数</div>
            <div class="stats-change" :class="{ positive: stats.lessonGrowth > 0, negative: stats.lessonGrowth < 0 }">
              <el-icon v-if="stats.lessonGrowth > 0"><TrendCharts /></el-icon>
              <el-icon v-else><Bottom /></el-icon>
              {{ Math.abs(stats.lessonGrowth) }}%
            </div>
          </div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stats-card danger">
          <div class="stats-icon">
            <el-icon><View /></el-icon>
          </div>
          <div class="stats-content">
            <div class="stats-number">{{ formatNumber(stats.todayViews) }}</div>
            <div class="stats-label">今日访问</div>
            <div class="stats-change" :class="{ positive: stats.viewGrowth > 0, negative: stats.viewGrowth < 0 }">
              <el-icon v-if="stats.viewGrowth > 0"><TrendCharts /></el-icon>
              <el-icon v-else><Bottom /></el-icon>
              {{ Math.abs(stats.viewGrowth) }}%
            </div>
          </div>
        </div>
      </el-col>
    </el-row>
    
    <!-- 实时数据 -->
    <el-row :gutter="20" class="realtime-row">
      <el-col :span="24">
        <div class="admin-card">
          <div class="admin-card-header">
            <span>实时数据</span>
            <el-tag :type="realTimeData.status === 'online' ? 'success' : 'danger'">
              {{ realTimeData.status === 'online' ? '在线' : '离线' }}
            </el-tag>
          </div>
          <div class="admin-card-body">
            <el-row :gutter="20">
              <el-col :span="6">
                <div class="realtime-item">
                  <div class="realtime-number">{{ realTimeData.onlineUsers }}</div>
                  <div class="realtime-label">在线用户</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="realtime-item">
                  <div class="realtime-number">{{ realTimeData.activeConnections }}</div>
                  <div class="realtime-label">活跃连接</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="realtime-item">
                  <div class="realtime-number">{{ realTimeData.requestsPerSecond }}</div>
                  <div class="realtime-label">请求/秒</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="realtime-item">
                  <div class="realtime-number">{{ realTimeData.responseTime }}ms</div>
                  <div class="realtime-label">响应时间</div>
                </div>
              </el-col>
            </el-row>
          </div>
        </div>
      </el-col>
    </el-row>
    
    <!-- 图表区域 -->
    <el-row :gutter="20" class="charts-row">
      <el-col :xs="24" :lg="12">
        <div class="admin-card">
          <div class="admin-card-header">
            用户增长趋势
          </div>
          <div class="admin-card-body">
            <v-chart
              class="chart"
              :option="userGrowthOption"
              autoresize
            />
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :lg="12">
        <div class="admin-card">
          <div class="admin-card-header">
            课程分类分布
          </div>
          <div class="admin-card-body">
            <v-chart
              class="chart"
              :option="categoryDistributionOption"
              autoresize
            />
          </div>
        </div>
      </el-col>
    </el-row>
    
    <el-row :gutter="20" class="charts-row">
      <el-col :xs="24" :lg="16">
        <div class="admin-card">
          <div class="admin-card-header">
            访问量统计
          </div>
          <div class="admin-card-body">
            <v-chart
              class="chart"
              :option="visitStatsOption"
              autoresize
            />
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :lg="8">
        <div class="admin-card">
          <div class="admin-card-header">
            设备类型分布
          </div>
          <div class="admin-card-body">
            <v-chart
              class="chart"
              :option="deviceDistributionOption"
              autoresize
            />
          </div>
        </div>
      </el-col>
    </el-row>
    
    <!-- 热门内容和最近活动 -->
    <el-row :gutter="20">
      <el-col :xs="24" :lg="12">
        <div class="admin-card">
          <div class="admin-card-header">
            热门课程
          </div>
          <div class="admin-card-body">
            <div class="popular-list">
              <div
                v-for="(course, index) in popularCourses"
                :key="course.id"
                class="popular-item"
              >
                <div class="popular-rank">{{ index + 1 }}</div>
                <div class="popular-info">
                  <div class="popular-title">{{ course.title }}</div>
                  <div class="popular-stats">
                    <span>{{ course.views }} 次观看</span>
                    <span>{{ course.students }} 学员</span>
                  </div>
                </div>
                <div class="popular-trend">
                  <el-icon v-if="course.trend > 0" class="trend-up"><TrendCharts /></el-icon>
                  <el-icon v-else class="trend-down"><Bottom /></el-icon>
                </div>
              </div>
            </div>
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :lg="12">
        <div class="admin-card">
          <div class="admin-card-header">
            最近活动
          </div>
          <div class="admin-card-body">
            <el-timeline>
              <el-timeline-item
                v-for="activity in recentActivities"
                :key="activity.id"
                :timestamp="activity.time"
                :type="activity.type"
              >
                <div class="activity-content">
                  <div class="activity-title">{{ activity.title }}</div>
                  <div class="activity-description">{{ activity.description }}</div>
                </div>
              </el-timeline-item>
            </el-timeline>
          </div>
        </div>
      </el-col>
    </el-row>
    
    <!-- 系统状态 -->
    <el-row :gutter="20" class="system-status-row">
      <el-col :span="24">
        <div class="admin-card">
          <div class="admin-card-header">
            系统状态监控
          </div>
          <div class="admin-card-body">
            <el-row :gutter="20">
              <el-col :span="6">
                <div class="status-item">
                  <div class="status-header">
                    <span>CPU使用率</span>
                    <el-tag :type="getStatusType(systemStatus.cpu)">{{ systemStatus.cpu }}%</el-tag>
                  </div>
                  <el-progress :percentage="systemStatus.cpu" :status="getProgressStatus(systemStatus.cpu)" />
                </div>
              </el-col>
              <el-col :span="6">
                <div class="status-item">
                  <div class="status-header">
                    <span>内存使用率</span>
                    <el-tag :type="getStatusType(systemStatus.memory)">{{ systemStatus.memory }}%</el-tag>
                  </div>
                  <el-progress :percentage="systemStatus.memory" :status="getProgressStatus(systemStatus.memory)" />
                </div>
              </el-col>
              <el-col :span="6">
                <div class="status-item">
                  <div class="status-header">
                    <span>磁盘使用率</span>
                    <el-tag :type="getStatusType(systemStatus.disk)">{{ systemStatus.disk }}%</el-tag>
                  </div>
                  <el-progress :percentage="systemStatus.disk" :status="getProgressStatus(systemStatus.disk)" />
                </div>
              </el-col>
              <el-col :span="6">
                <div class="status-item">
                  <div class="status-header">
                    <span>网络负载</span>
                    <el-tag :type="getStatusType(systemStatus.network)">{{ systemStatus.network }}%</el-tag>
                  </div>
                  <el-progress :percentage="systemStatus.network" :status="getProgressStatus(systemStatus.network)" />
                </div>
              </el-col>
            </el-row>
          </div>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, PieChart, BarChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import {
  User,
  Reading,
  VideoPlay,
  View,
  Refresh,
  Download,
  TrendCharts,
  Bottom
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import {
  getDashboardStats,
  getRealTimeStats,
  getSystemStatus,
  exportReport
} from '@/api/analytics'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'

// 注册 ECharts 组件
use([
  CanvasRenderer,
  LineChart,
  PieChart,
  BarChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
])

const authStore = useAuthStore()

// 响应式数据
const dateRange = ref([
  dayjs().subtract(7, 'day').format('YYYY-MM-DD'),
  dayjs().format('YYYY-MM-DD')
])
const stats = ref({
  totalUsers: 1234,
  totalCourses: 89,
  totalLessons: 456,
  todayViews: 2345,
  userGrowth: 12.5,
  courseGrowth: 8.3,
  lessonGrowth: 15.2,
  viewGrowth: -3.1
})
const realTimeData = ref({
  status: 'online',
  onlineUsers: 156,
  activeConnections: 89,
  requestsPerSecond: 23,
  responseTime: 120
})
const systemStatus = ref({
  cpu: 45,
  memory: 68,
  disk: 32,
  network: 25
})
const popularCourses = ref([
  { id: 1, title: 'Vue.js 3.0 从入门到精通', views: 12345, students: 890, trend: 1 },
  { id: 2, title: 'React 实战开发', views: 9876, students: 567, trend: 1 },
  { id: 3, title: 'Node.js 后端开发', views: 8765, students: 432, trend: -1 },
  { id: 4, title: 'Python 数据分析', views: 7654, students: 321, trend: 1 },
  { id: 5, title: 'Java Spring Boot', views: 6543, students: 234, trend: 1 }
])
const recentActivities = ref([
  {
    id: 1,
    title: '新用户注册',
    description: '用户 张三 注册了账号',
    time: '2024-01-15 10:30',
    type: 'primary'
  },
  {
    id: 2,
    title: '课程发布',
    description: '课程《Vue.js 实战》发布成功',
    time: '2024-01-15 09:15',
    type: 'success'
  },
  {
    id: 3,
    title: '系统更新',
    description: '系统进行了安全更新',
    time: '2024-01-15 08:00',
    type: 'warning'
  },
  {
    id: 4,
    title: '数据备份',
    description: '数据库备份完成',
    time: '2024-01-14 23:00',
    type: 'info'
  }
])

let realTimeTimer = null

// 计算属性
const user = computed(() => authStore.user)

// 图表配置
const userGrowthOption = ref({
  tooltip: {
    trigger: 'axis'
  },
  xAxis: {
    type: 'category',
    data: ['1月', '2月', '3月', '4月', '5月', '6月', '7月']
  },
  yAxis: {
    type: 'value'
  },
  series: [
    {
      name: '新增用户',
      data: [120, 200, 150, 80, 70, 110, 130],
      type: 'line',
      smooth: true,
      itemStyle: {
        color: '#1890ff'
      }
    }
  ]
})

const categoryDistributionOption = ref({
  tooltip: {
    trigger: 'item'
  },
  legend: {
    orient: 'vertical',
    left: 'left'
  },
  series: [
    {
      type: 'pie',
      radius: '50%',
      data: [
        { value: 35, name: '编程开发' },
        { value: 25, name: '设计创意' },
        { value: 20, name: '产品运营' },
        { value: 15, name: '职业技能' },
        { value: 5, name: '其他' }
      ],
      emphasis: {
        itemStyle: {
          shadowBlur: 10,
          shadowOffsetX: 0,
          shadowColor: 'rgba(0, 0, 0, 0.5)'
        }
      }
    }
  ]
})

const visitStatsOption = ref({
  tooltip: {
    trigger: 'axis'
  },
  legend: {
    data: ['页面访问量', '独立访客']
  },
  xAxis: {
    type: 'category',
    data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
  },
  yAxis: {
    type: 'value'
  },
  series: [
    {
      name: '页面访问量',
      type: 'bar',
      data: [2340, 1890, 2450, 2100, 3200, 2800, 2600],
      itemStyle: {
        color: '#1890ff'
      }
    },
    {
      name: '独立访客',
      type: 'bar',
      data: [1200, 980, 1300, 1100, 1600, 1400, 1300],
      itemStyle: {
        color: '#52c41a'
      }
    }
  ]
})

const deviceDistributionOption = ref({
  tooltip: {
    trigger: 'item'
  },
  series: [
    {
      type: 'pie',
      radius: ['40%', '70%'],
      data: [
        { value: 60, name: '桌面端' },
        { value: 30, name: '移动端' },
        { value: 10, name: '平板端' }
      ],
      emphasis: {
        itemStyle: {
          shadowBlur: 10,
          shadowOffsetX: 0,
          shadowColor: 'rgba(0, 0, 0, 0.5)'
        }
      }
    }
  ]
})

// 加载数据
const loadData = async () => {
  try {
    // 这里可以调用 API 获取实际数据
    // const response = await getDashboardStats()
    // stats.value = response.data
  } catch (error) {
    console.error('Load dashboard data error:', error)
  }
}

// 加载实时数据
const loadRealTimeData = async () => {
  try {
    // const response = await getRealTimeStats()
    // realTimeData.value = response.data
  } catch (error) {
    console.error('Load real-time data error:', error)
  }
}

// 加载系统状态
const loadSystemStatus = async () => {
  try {
    // const response = await getSystemStatus()
    // systemStatus.value = response.data
  } catch (error) {
    console.error('Load system status error:', error)
  }
}

// 日期范围变更
const handleDateChange = (dates) => {
  if (dates && dates.length === 2) {
    loadData()
  }
}

// 刷新数据
const handleRefresh = () => {
  loadData()
  loadRealTimeData()
  loadSystemStatus()
  ElMessage.success('数据已刷新')
}

// 导出报告
const handleExport = async () => {
  try {
    const params = {
      start_date: dateRange.value[0],
      end_date: dateRange.value[1],
      type: 'dashboard'
    }
    await exportReport(params)
    ElMessage.success('报告导出成功')
  } catch (error) {
    ElMessage.error('报告导出失败')
  }
}

// 工具函数
const formatNumber = (num) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const getStatusType = (value) => {
  if (value >= 80) return 'danger'
  if (value >= 60) return 'warning'
  return 'success'
}

const getProgressStatus = (value) => {
  if (value >= 80) return 'exception'
  if (value >= 60) return 'warning'
  return 'success'
}

// 生命周期
onMounted(() => {
  loadData()
  loadRealTimeData()
  loadSystemStatus()
  
  // 启动实时数据更新
  realTimeTimer = setInterval(() => {
    loadRealTimeData()
    loadSystemStatus()
  }, 30000) // 30秒更新一次
})

onUnmounted(() => {
  if (realTimeTimer) {
    clearInterval(realTimeTimer)
  }
})
</script>

<style scoped>
.dashboard {
  padding: 0;
}

.dashboard-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.dashboard-header h2 {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  color: #333;
}

.header-actions {
  display: flex;
  gap: 12px;
  align-items: center;
}

.stats-row,
.realtime-row,
.charts-row,
.system-status-row {
  margin-bottom: 24px;
}

.stats-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 12px;
  padding: 24px;
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.stats-card.primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.stats-card.success {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.stats-card.warning {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
}

.stats-card.danger {
  background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
}

.stats-icon {
  font-size: 48px;
  opacity: 0.8;
}

.stats-content {
  flex: 1;
}

.stats-number {
  font-size: 32px;
  font-weight: bold;
  margin-bottom: 4px;
}

.stats-label {
  font-size: 14px;
  opacity: 0.9;
  margin-bottom: 8px;
}

.stats-change {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 500;
}

.stats-change.positive {
  color: #52c41a;
}

.stats-change.negative {
  color: #ff4d4f;
}

.realtime-item {
  text-align: center;
  padding: 16px;
  border-radius: 8px;
  background: #f8f9fa;
}

.realtime-number {
  font-size: 24px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 8px;
}

.realtime-label {
  font-size: 14px;
  color: #666;
}

.chart {
  height: 300px;
  width: 100%;
}

.popular-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.popular-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border-radius: 8px;
  background: #f8f9fa;
  transition: background-color 0.2s;
}

.popular-item:hover {
  background: #e6f7ff;
}

.popular-rank {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: #1890ff;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: bold;
}

.popular-info {
  flex: 1;
}

.popular-title {
  font-weight: 500;
  color: #333;
  margin-bottom: 4px;
}

.popular-stats {
  font-size: 12px;
  color: #666;
  display: flex;
  gap: 16px;
}

.popular-trend {
  font-size: 16px;
}

.trend-up {
  color: #52c41a;
}

.trend-down {
  color: #ff4d4f;
}

.activity-content {
  margin-left: 8px;
}

.activity-title {
  font-weight: 500;
  color: #333;
  margin-bottom: 4px;
}

.activity-description {
  font-size: 12px;
  color: #666;
}

.status-item {
  padding: 16px;
  border-radius: 8px;
  background: #f8f9fa;
}

.status-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.status-header span {
  font-size: 14px;
  color: #333;
  font-weight: 500;
}

@media (max-width: 768px) {
  .dashboard-header {
    flex-direction: column;
    gap: 16px;
    align-items: stretch;
  }
  
  .header-actions {
    justify-content: center;
  }
  
  .stats-card {
    margin-bottom: 12px;
  }
  
  .chart {
    height: 250px;
  }
}
</style>