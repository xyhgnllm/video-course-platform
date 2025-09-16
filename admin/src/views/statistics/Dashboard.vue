<template>
  <div class="dashboard-container">
    <el-row :gutter="20" class="mb-4">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ dashboardStats.total_users }}</div>
            <div class="stat-label">总用户数</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ dashboardStats.active_users }}</div>
            <div class="stat-label">活跃用户</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ dashboardStats.total_courses }}</div>
            <div class="stat-label">总课程数</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ dashboardStats.total_views }}</div>
            <div class="stat-label">总观看次数</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" class="mb-4">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ dashboardStats.today_views }}</div>
            <div class="stat-label">今日观看</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ dashboardStats.total_lessons }}</div>
            <div class="stat-label">总课时数</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ dashboardStats.total_comments }}</div>
            <div class="stat-label">总评论数</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ dashboardStats.total_favorites }}</div>
            <div class="stat-label">总收藏数</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20">
      <el-col :span="12">
        <el-card title="用户注册趋势">
          <template #header>
            <div class="card-header">
              <span>用户注册趋势</span>
              <el-select v-model="userStatsDays" @change="loadUserStats" size="small">
                <el-option label="最近7天" :value="7" />
                <el-option label="最近30天" :value="30" />
                <el-option label="最近90天" :value="90" />
              </el-select>
            </div>
          </template>
          <div ref="userRegistrationChart" style="height: 300px;"></div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card title="课程观看趋势">
          <template #header>
            <div class="card-header">
              <span>课程观看趋势</span>
              <el-select v-model="courseStatsDays" @change="loadCourseStats" size="small">
                <el-option label="最近7天" :value="7" />
                <el-option label="最近30天" :value="30" />
                <el-option label="最近90天" :value="90" />
              </el-select>
            </div>
          </template>
          <div ref="courseViewChart" style="height: 300px;"></div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" class="mt-4">
      <el-col :span="8">
        <el-card title="用户角色分布">
          <div ref="userRoleChart" style="height: 300px;"></div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card title="热门课程">
          <div class="popular-courses">
            <div 
              v-for="(course, index) in popularCourses" 
              :key="course.course_id"
              class="course-item"
            >
              <span class="rank">{{ index + 1 }}</span>
              <span class="title">{{ course.course_title }}</span>
              <span class="count">{{ course.view_count }}次观看</span>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card title="系统状态">
          <div class="system-stats">
            <div class="system-item">
              <span class="label">内存使用:</span>
              <span class="value">{{ systemStats.memory_usage?.toFixed(2) || 0 }} MB</span>
            </div>
            <div class="system-item">
              <span class="label">CPU使用率:</span>
              <span class="value">{{ systemStats.cpu_usage?.toFixed(1) || 0 }}%</span>
            </div>
            <div class="system-item">
              <span class="label">磁盘使用率:</span>
              <span class="value">{{ systemStats.disk_usage?.toFixed(1) || 0 }}%</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script>
import * as echarts from 'echarts'
import { getDashboardStats, getUserStats, getCourseStats, getSystemStats } from '@/api/statistics'

export default {
  name: 'Dashboard',
  data() {
    return {
      dashboardStats: {},
      userStats: {},
      courseStats: {},
      systemStats: {},
      popularCourses: [],
      userStatsDays: 30,
      courseStatsDays: 30,
      userRegistrationChart: null,
      courseViewChart: null,
      userRoleChart: null
    }
  },
  mounted() {
    this.loadAllStats()
    this.initCharts()
  },
  beforeUnmount() {
    if (this.userRegistrationChart) {
      this.userRegistrationChart.dispose()
    }
    if (this.courseViewChart) {
      this.courseViewChart.dispose()
    }
    if (this.userRoleChart) {
      this.userRoleChart.dispose()
    }
  },
  methods: {
    async loadAllStats() {
      await Promise.all([
        this.loadDashboardStats(),
        this.loadUserStats(),
        this.loadCourseStats(),
        this.loadSystemStats()
      ])
    },

    async loadDashboardStats() {
      try {
        const response = await getDashboardStats()
        this.dashboardStats = response.data
      } catch (error) {
        this.$message.error('获取仪表板数据失败')
      }
    },

    async loadUserStats() {
      try {
        const response = await getUserStats(this.userStatsDays)
        this.userStats = response.data
        this.updateUserRegistrationChart()
        this.updateUserRoleChart()
      } catch (error) {
        this.$message.error('获取用户统计失败')
      }
    },

    async loadCourseStats() {
      try {
        const response = await getCourseStats(this.courseStatsDays)
        this.courseStats = response.data
        this.popularCourses = response.data.popular_courses || []
        this.updateCourseViewChart()
      } catch (error) {
        this.$message.error('获取课程统计失败')
      }
    },

    async loadSystemStats() {
      try {
        const response = await getSystemStats()
        this.systemStats = response.data
      } catch (error) {
        this.$message.error('获取系统统计失败')
      }
    },

    initCharts() {
      this.userRegistrationChart = echarts.init(this.$refs.userRegistrationChart)
      this.courseViewChart = echarts.init(this.$refs.courseViewChart)
      this.userRoleChart = echarts.init(this.$refs.userRoleChart)
    },

    updateUserRegistrationChart() {
      if (!this.userRegistrationChart || !this.userStats.user_registrations) return

      const data = this.userStats.user_registrations
      const option = {
        tooltip: {
          trigger: 'axis'
        },
        xAxis: {
          type: 'category',
          data: data.map(item => item.date)
        },
        yAxis: {
          type: 'value'
        },
        series: [{
          data: data.map(item => item.count),
          type: 'line',
          smooth: true,
          areaStyle: {}
        }]
      }
      this.userRegistrationChart.setOption(option)
    },

    updateCourseViewChart() {
      if (!this.courseViewChart || !this.courseStats.course_views) return

      const data = this.courseStats.course_views
      const option = {
        tooltip: {
          trigger: 'axis'
        },
        xAxis: {
          type: 'category',
          data: data.map(item => item.date)
        },
        yAxis: {
          type: 'value'
        },
        series: [{
          data: data.map(item => item.count),
          type: 'bar',
          itemStyle: {
            color: '#409EFF'
          }
        }]
      }
      this.courseViewChart.setOption(option)
    },

    updateUserRoleChart() {
      if (!this.userRoleChart || !this.userStats.user_role_stats) return

      const data = this.userStats.user_role_stats
      const roleNames = {
        'guest': '游客',
        'registered': '注册用户',
        'vip': 'VIP用户',
        'private_tutor': '私教用户'
      }

      const option = {
        tooltip: {
          trigger: 'item'
        },
        series: [{
          type: 'pie',
          radius: '60%',
          data: data.map(item => ({
            value: item.count,
            name: roleNames[item.role] || item.role
          }))
        }]
      }
      this.userRoleChart.setOption(option)
    }
  }
}
</script>

<style scoped>
.dashboard-container {
  padding: 20px;
}

.stat-card {
  text-align: center;
}

.stat-item {
  padding: 20px 0;
}

.stat-value {
  font-size: 32px;
  font-weight: bold;
  color: #409EFF;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.popular-courses {
  max-height: 300px;
  overflow-y: auto;
}

.course-item {
  display: flex;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #f0f0f0;
}

.course-item:last-child {
  border-bottom: none;
}

.rank {
  width: 24px;
  height: 24px;
  background: #409EFF;
  color: white;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  margin-right: 12px;
}

.title {
  flex: 1;
  font-size: 14px;
  margin-right: 12px;
}

.count {
  font-size: 12px;
  color: #666;
}

.system-stats {
  padding: 20px 0;
}

.system-item {
  display: flex;
  justify-content: space-between;
  margin-bottom: 16px;
}

.system-item:last-child {
  margin-bottom: 0;
}

.label {
  color: #666;
}

.value {
  font-weight: bold;
  color: #409EFF;
}
</style>