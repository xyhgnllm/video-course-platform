<template>
  <div class="video-test-page">
    <div class="container">
      <h1>视频播放器测试</h1>
      
      <div class="test-controls">
        <div class="control-group">
          <label>视频源:</label>
          <select v-model="selectedVideo" @change="changeVideo">
            <option v-for="video in testVideos" :key="video.id" :value="video">
              {{ video.title }}
            </option>
          </select>
        </div>
        
        <div class="control-group">
          <label>用户角色:</label>
          <select v-model="userRole">
            <option value="guest">游客</option>
            <option value="registered">注册用户</option>
            <option value="vip">VIP用户</option>
            <option value="private_tutor">私教用户</option>
          </select>
        </div>
        
        <div class="control-group">
          <label>课程权限要求:</label>
          <select v-model="minRole">
            <option value="guest">游客</option>
            <option value="registered">注册用户</option>
            <option value="vip">VIP用户</option>
            <option value="private_tutor">私教用户</option>
          </select>
        </div>
        
        <div class="control-group">
          <label>
            <input type="checkbox" v-model="isFree" />
            免费课程
          </label>
        </div>
        
        <div class="control-group">
          <label>试看时长 (秒):</label>
          <input type="number" v-model="previewDuration" min="0" max="600" />
        </div>
      </div>
      
      <div class="video-container">
        <VideoPlayer
          v-if="selectedVideo"
          :key="playerKey"
          :src="selectedVideo.url"
          :poster="selectedVideo.poster"
          :type="selectedVideo.type"
          :user-role="userRole"
          :min-role="minRole"
          :preview-duration="previewDuration"
          :is-free="isFree"
          :show-player-info="true"
          @ready="onPlayerReady"
          @play="onPlay"
          @pause="onPause"
          @timeupdate="onTimeUpdate"
          @progress-update="onProgressUpdate"
          @permission-blocked="onPermissionBlocked"
          @upgrade-required="onUpgradeRequired"
        />
      </div>
      
      <div class="test-info">
        <h3>播放器状态</h3>
        <div class="info-grid">
          <div class="info-item">
            <span class="label">当前时间:</span>
            <span class="value">{{ formatTime(currentTime) }}</span>
          </div>
          <div class="info-item">
            <span class="label">总时长:</span>
            <span class="value">{{ formatTime(duration) }}</span>
          </div>
          <div class="info-item">
            <span class="label">播放进度:</span>
            <span class="value">{{ Math.round(progress) }}%</span>
          </div>
          <div class="info-item">
            <span class="label">权限状态:</span>
            <span class="value" :class="{ 'has-permission': hasPermission, 'no-permission': !hasPermission }">
              {{ hasPermission ? '有权限' : '无权限' }}
            </span>
          </div>
        </div>
      </div>
      
      <div class="event-log">
        <h3>事件日志</h3>
        <div class="log-container">
          <div v-for="(event, index) in eventLog" :key="index" class="log-item">
            <span class="log-time">{{ event.time }}</span>
            <span class="log-type">{{ event.type }}</span>
            <span class="log-message">{{ event.message }}</span>
          </div>
        </div>
        <button @click="clearLog" class="btn btn-secondary">清除日志</button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, watch } from 'vue'
import VideoPlayer from '../components/VideoPlayer.vue'

export default {
  name: 'VideoTest',
  components: {
    VideoPlayer
  },
  setup() {
    const selectedVideo = ref(null)
    const userRole = ref('guest')
    const minRole = ref('registered')
    const isFree = ref(false)
    const previewDuration = ref(180)
    const playerKey = ref(0)
    
    const currentTime = ref(0)
    const duration = ref(0)
    const progress = ref(0)
    const eventLog = ref([])
    
    // 测试视频列表
    const testVideos = [
      {
        id: 1,
        title: 'MP4 测试视频',
        url: 'https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/BigBuckBunny.mp4',
        poster: 'https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/images/BigBuckBunny.jpg',
        type: 'mp4'
      },
      {
        id: 2,
        title: 'HLS 测试视频',
        url: 'https://d2zihajmogu5jn.cloudfront.net/bipbop-advanced/bipbop_16x9_variant.m3u8',
        poster: '',
        type: 'hls'
      },
      {
        id: 3,
        title: '本地测试视频',
        url: '/test-video.mp4',
        poster: '/test-poster.jpg',
        type: 'mp4'
      }
    ]
    
    // 权限检查
    const roleHierarchy = {
      'guest': 0,
      'registered': 1,
      'vip': 2,
      'private_tutor': 3
    }
    
    const hasPermission = computed(() => {
      if (isFree.value) return true
      
      const userLevel = roleHierarchy[userRole.value] || 0
      const requiredLevel = roleHierarchy[minRole.value] || 0
      
      return userLevel >= requiredLevel
    })
    
    // 初始化
    selectedVideo.value = testVideos[0]
    
    // 方法
    const changeVideo = () => {
      playerKey.value++
      addLog('info', `切换视频: ${selectedVideo.value.title}`)
    }
    
    const formatTime = (seconds) => {
      if (!seconds || isNaN(seconds)) return '00:00'
      
      const hours = Math.floor(seconds / 3600)
      const minutes = Math.floor((seconds % 3600) / 60)
      const secs = Math.floor(seconds % 60)
      
      if (hours > 0) {
        return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
      }
      return `${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
    }
    
    const addLog = (type, message) => {
      const now = new Date()
      eventLog.value.unshift({
        time: now.toLocaleTimeString(),
        type: type.toUpperCase(),
        message
      })
      
      // 限制日志数量
      if (eventLog.value.length > 50) {
        eventLog.value = eventLog.value.slice(0, 50)
      }
    }
    
    const clearLog = () => {
      eventLog.value = []
    }
    
    // 播放器事件处理
    const onPlayerReady = (player) => {
      addLog('success', '播放器初始化完成')
    }
    
    const onPlay = () => {
      addLog('info', '开始播放')
    }
    
    const onPause = () => {
      addLog('info', '暂停播放')
    }
    
    const onTimeUpdate = (data) => {
      currentTime.value = data.currentTime
      duration.value = data.duration
    }
    
    const onProgressUpdate = (data) => {
      progress.value = data.progress
      
      // 每10%记录一次进度
      const progressMilestone = Math.floor(data.progress / 10) * 10
      if (progressMilestone > 0 && progressMilestone % 10 === 0) {
        const lastProgressLog = eventLog.value.find(log => 
          log.message.includes(`观看进度: ${progressMilestone}%`)
        )
        if (!lastProgressLog) {
          addLog('info', `观看进度: ${progressMilestone}%`)
        }
      }
    }
    
    const onPermissionBlocked = (data) => {
      addLog('warning', `权限阻止播放 - 当前时间: ${formatTime(data.currentTime)}, 试看时长: ${formatTime(data.previewDuration)}`)
    }
    
    const onUpgradeRequired = (data) => {
      addLog('error', `需要升级权限 - 当前角色: ${data.currentRole}, 需要角色: ${data.requiredRole}`)
    }
    
    // 监听权限变化
    watch([userRole, minRole, isFree], () => {
      addLog('info', `权限状态变更: ${hasPermission.value ? '有权限' : '无权限'}`)
    })
    
    return {
      selectedVideo,
      userRole,
      minRole,
      isFree,
      previewDuration,
      playerKey,
      testVideos,
      currentTime,
      duration,
      progress,
      hasPermission,
      eventLog,
      changeVideo,
      formatTime,
      addLog,
      clearLog,
      onPlayerReady,
      onPlay,
      onPause,
      onTimeUpdate,
      onProgressUpdate,
      onPermissionBlocked,
      onUpgradeRequired
    }
  }
}
</script>

<style scoped>
.video-test-page {
  padding: 2rem 0;
  min-height: 100vh;
  background: #f8f9fa;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 1rem;
}

h1 {
  text-align: center;
  color: #2c3e50;
  margin-bottom: 2rem;
}

.test-controls {
  background: white;
  border-radius: 12px;
  padding: 2rem;
  margin-bottom: 2rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 1.5rem;
}

.control-group {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.control-group label {
  font-weight: 600;
  color: #2c3e50;
  font-size: 0.9rem;
}

.control-group select,
.control-group input[type="number"] {
  padding: 0.75rem;
  border: 2px solid #e9ecef;
  border-radius: 8px;
  font-size: 0.9rem;
  transition: border-color 0.3s ease;
}

.control-group select:focus,
.control-group input[type="number"]:focus {
  outline: none;
  border-color: #667eea;
}

.control-group input[type="checkbox"] {
  margin-right: 0.5rem;
}

.video-container {
  background: white;
  border-radius: 12px;
  padding: 1rem;
  margin-bottom: 2rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.test-info {
  background: white;
  border-radius: 12px;
  padding: 2rem;
  margin-bottom: 2rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.test-info h3 {
  color: #2c3e50;
  margin-bottom: 1.5rem;
  font-size: 1.2rem;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.info-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem;
  background: #f8f9fa;
  border-radius: 8px;
}

.label {
  font-weight: 600;
  color: #6c757d;
}

.value {
  font-weight: 600;
  color: #2c3e50;
}

.value.has-permission {
  color: #28a745;
}

.value.no-permission {
  color: #dc3545;
}

.event-log {
  background: white;
  border-radius: 12px;
  padding: 2rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.event-log h3 {
  color: #2c3e50;
  margin-bottom: 1.5rem;
  font-size: 1.2rem;
}

.log-container {
  max-height: 300px;
  overflow-y: auto;
  border: 1px solid #e9ecef;
  border-radius: 8px;
  margin-bottom: 1rem;
}

.log-item {
  display: grid;
  grid-template-columns: 80px 80px 1fr;
  gap: 1rem;
  padding: 0.75rem;
  border-bottom: 1px solid #f1f3f4;
  font-size: 0.9rem;
}

.log-item:last-child {
  border-bottom: none;
}

.log-time {
  color: #6c757d;
  font-family: monospace;
}

.log-type {
  font-weight: 600;
  padding: 0.2rem 0.5rem;
  border-radius: 4px;
  text-align: center;
  font-size: 0.8rem;
}

.log-item:has(.log-type:contains("SUCCESS")) .log-type {
  background: #d4edda;
  color: #155724;
}

.log-item:has(.log-type:contains("INFO")) .log-type {
  background: #d1ecf1;
  color: #0c5460;
}

.log-item:has(.log-type:contains("WARNING")) .log-type {
  background: #fff3cd;
  color: #856404;
}

.log-item:has(.log-type:contains("ERROR")) .log-type {
  background: #f8d7da;
  color: #721c24;
}

.log-message {
  color: #2c3e50;
}

.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 8px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: all 0.3s ease;
  font-size: 0.9rem;
}

.btn-secondary {
  background: white;
  border: 2px solid #e9ecef;
  color: #2c3e50;
}

.btn-secondary:hover {
  border-color: #667eea;
  color: #667eea;
}

/* 滚动条样式 */
.log-container::-webkit-scrollbar {
  width: 6px;
}

.log-container::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.log-container::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.log-container::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .test-controls {
    grid-template-columns: 1fr;
    padding: 1.5rem;
  }
  
  .info-grid {
    grid-template-columns: 1fr;
  }
  
  .log-item {
    grid-template-columns: 1fr;
    gap: 0.5rem;
  }
  
  .log-time,
  .log-type {
    font-size: 0.8rem;
  }
}
</style>