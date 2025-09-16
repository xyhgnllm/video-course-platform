<template>
  <div class="video-player-container">
    <div class="video-wrapper" :class="{ 'fullscreen-mode': isFullscreen }">
      <video
        ref="videoElement"
        class="video-js vjs-default-skin"
        :poster="poster"
        preload="metadata"
        data-setup="{}"
      >
        <p class="vjs-no-js">
          要观看此视频，请启用 JavaScript，并考虑升级到
          <a href="https://videojs.com/html5-video-support/" target="_blank">
            支持HTML5视频的浏览器
          </a>
        </p>
      </video>
      
      <!-- 权限控制遮罩 -->
      <div v-if="showPermissionOverlay" class="permission-overlay">
        <div class="permission-content">
          <div class="permission-icon">🔒</div>
          <h3 class="permission-title">{{ permissionMessage.title }}</h3>
          <p class="permission-description">{{ permissionMessage.description }}</p>
          <div class="permission-actions">
            <button 
              v-if="permissionMessage.showUpgrade"
              class="btn btn-upgrade"
              @click="handleUpgrade"
            >
              {{ permissionMessage.upgradeText }}
            </button>
            <button 
              v-if="permissionMessage.showLogin"
              class="btn btn-primary"
              @click="handleLogin"
            >
              登录观看
            </button>
          </div>
        </div>
      </div>
      
      <!-- 试看时间提示 -->
      <div v-if="showPreviewNotice && previewTimeLeft > 0" class="preview-notice">
        <span class="preview-text">
          试看剩余时间: {{ formatTime(previewTimeLeft) }}
        </span>
      </div>
    </div>
    
    <!-- 播放器控制信息 -->
    <div v-if="showPlayerInfo" class="player-info">
      <div class="info-row">
        <span class="info-label">当前时间:</span>
        <span class="info-value">{{ formatTime(currentTime) }}</span>
      </div>
      <div class="info-row">
        <span class="info-label">总时长:</span>
        <span class="info-value">{{ formatTime(duration) }}</span>
      </div>
      <div class="info-row">
        <span class="info-label">播放速度:</span>
        <span class="info-value">{{ playbackRate }}x</span>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted, onBeforeUnmount, watch, computed, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import videoPermissionService from '../services/videoPermission'
import learningProgressService from '../services/learningProgress'
import videojs from 'video.js'
import 'video.js/dist/video-js.css'
import '@videojs/themes/dist/sea/index.css'

export default {
  name: 'VideoPlayer',
  props: {
    // 课时ID
    lessonId: {
      type: Number,
      required: true
    },
    // 课程ID
    courseId: {
      type: Number,
      required: true
    },
    // 视频源（可选，如果不提供会自动获取）
    src: {
      type: [String, Array],
      default: null
    },
    // 视频封面
    poster: {
      type: String,
      default: ''
    },
    // 视频类型 (mp4, hls, dash)
    type: {
      type: String,
      default: 'mp4'
    },
    // 用户权限级别
    userRole: {
      type: String,
      default: 'guest'
    },
    // 课程最低权限要求
    minRole: {
      type: String,
      default: 'guest'
    },
    // 试看时长（秒）
    previewDuration: {
      type: Number,
      default: 0
    },
    // 是否免费课程
    isFree: {
      type: Boolean,
      default: false
    },
    // 自动播放
    autoplay: {
      type: Boolean,
      default: false
    },
    // 是否显示播放器信息
    showPlayerInfo: {
      type: Boolean,
      default: false
    },
    // 播放器配置
    options: {
      type: Object,
      default: () => ({})
    }
  },
  emits: [
    'ready',
    'play',
    'pause',
    'ended',
    'timeupdate',
    'progress-update',
    'permission-blocked',
    'upgrade-required'
  ],
  setup(props, { emit }) {
    const router = useRouter()
    const authStore = useAuthStore()
    const videoElement = ref(null)
    const player = ref(null)
    const isReady = ref(false)
    const isPlaying = ref(false)
    const isFullscreen = ref(false)
    const currentTime = ref(0)
    const duration = ref(0)
    const playbackRate = ref(1)
    const previewTimeLeft = ref(0)
    const accessResult = ref(null)
    const playToken = ref(null)
    const secureVideoUrl = ref(null)
    
    // 权限检查
    const roleHierarchy = {
      'guest': 0,
      'registered': 1,
      'vip': 2,
      'private_tutor': 3
    }
    
    const userLevel = computed(() => roleHierarchy[props.userRole] || 0)
    const requiredLevel = computed(() => roleHierarchy[props.minRole] || 0)
    const hasPermission = computed(() => props.isFree || userLevel.value >= requiredLevel.value)
    const isGuest = computed(() => !authStore.isAuthenticated)
    
    // 显示权限遮罩
    const showPermissionOverlay = computed(() => {
      if (!accessResult.value) return false
      
      if (!accessResult.value.has_access) {
        return true
      }
      
      if (accessResult.value.access_type === 'preview' && 
          accessResult.value.preview_duration > 0 && 
          currentTime.value >= accessResult.value.preview_duration) {
        return true
      }
      
      return false
    })
    
    // 显示试看提示
    const showPreviewNotice = computed(() => {
      if (!accessResult.value) return false
      
      return accessResult.value.access_type === 'preview' && 
             accessResult.value.preview_duration > 0 && 
             currentTime.value < accessResult.value.preview_duration
    })
    
    // 权限提示信息
    const permissionMessage = computed(() => {
      if (!accessResult.value) {
        return {
          title: '加载中...',
          description: '正在检查访问权限',
          showLogin: false,
          showUpgrade: false,
          upgradeText: ''
        }
      }
      
      if (isGuest.value) {
        return {
          title: '请先登录',
          description: '登录后即可观看更多内容',
          showLogin: true,
          showUpgrade: false,
          upgradeText: ''
        }
      }
      
      return {
        title: '权限不足',
        description: accessResult.value.reason || '此课程需要更高权限才能观看',
        showLogin: false,
        showUpgrade: true,
        upgradeText: '升级会员'
      }
    })
    
    // 初始化播放器
    const initPlayer = async () => {
      if (!videoElement.value) return
      
      await nextTick()
      
      try {
        // 首先检查权限
        await checkPermissionAndSetupVideo()
        
        const defaultOptions = {
          controls: true,
          responsive: true,
          fluid: true,
          playbackRates: getPlaybackRates(),
          poster: props.poster,
          preload: 'metadata',
          html5: {
            vhs: {
              overrideNative: true
            }
          },
          techOrder: ['html5'],
          sources: await getVideoSources()
        }
        
        const playerOptions = { ...defaultOptions, ...props.options }
        
        player.value = videojs(videoElement.value, playerOptions)
        
        // 等待播放器准备就绪
        player.value.ready(() => {
          isReady.value = true
          setupEventListeners()
          setupPermissionMonitoring()
          setupProgressTracking()
          loadResumePosition()
          emit('ready', player.value)
        })
        
      } catch (error) {
        console.error('Failed to initialize video player:', error)
      }
    }
    
    // 检查权限并设置视频
    const checkPermissionAndSetupVideo = async () => {
      try {
        // 检查课时访问权限
        accessResult.value = await videoPermissionService.checkLessonAccess(props.lessonId)
        
        if (!accessResult.value.has_access) {
          return // 权限不足，显示遮罩
        }
        
        // 如果需要令牌，获取播放令牌
        if (accessResult.value.access_type === 'full') {
          playToken.value = await videoPermissionService.getValidPlayToken(props.lessonId)
        }
        
        // 设置安全视频URL
        if (props.src && playToken.value) {
          secureVideoUrl.value = videoPermissionService.createSecureVideoUrl(props.src, playToken.value)
        } else {
          secureVideoUrl.value = props.src
        }
        
      } catch (error) {
        console.error('Permission check failed:', error)
        throw error
      }
    }
    
    // 获取视频源
    const getVideoSources = async () => {
      if (!secureVideoUrl.value && !props.src) {
        throw new Error('No video source available')
      }
      
      const videoUrl = secureVideoUrl.value || props.src
      
      if (Array.isArray(videoUrl)) {
        return videoUrl
      }
      
      return [{
        src: videoUrl,
        type: getVideoType(videoUrl)
      }]
    }
    
    // 获取播放速度选项
    const getPlaybackRates = () => {
      if (!accessResult.value) {
        return [1] // 默认只允许正常速度
      }
      
      // 根据权限返回不同的播放速度选项
      switch (accessResult.value.access_type) {
        case 'preview':
          return [1] // 试看模式只允许正常速度
        case 'full':
          return [0.5, 0.75, 1, 1.25, 1.5, 2]
        default:
          return [1]
      }
    }
    
    // 设置权限监控
    const setupPermissionMonitoring = () => {
      if (!player.value || !accessResult.value) return
      
      // 使用权限服务监控播放行为
      videoPermissionService.monitorPlayback(player.value, props.lessonId, accessResult.value)
    }
    
    // 设置学习进度追踪
    const setupProgressTracking = () => {
      if (!player.value || !isAuthenticated.value) return
      
      // 使用学习进度服务追踪进度
      learningProgressService.trackProgress(player.value, props.lessonId, props.courseId)
    }
    
    // 加载断点续播位置
    const loadResumePosition = async () => {
      if (!isAuthenticated.value) return
      
      try {
        const position = await learningProgressService.getResumePosition(props.lessonId)
        if (position > 0 && player.value) {
          // 询问用户是否从上次位置继续播放
          const shouldResume = await showResumeDialog(position)
          if (shouldResume) {
            player.value.currentTime(position)
          }
        }
      } catch (error) {
        console.error('加载续播位置失败:', error)
      }
    }
    
    // 显示续播对话框
    const showResumeDialog = (position) => {
      return new Promise((resolve) => {
        const formattedTime = formatTime(position)
        const shouldResume = confirm(`检测到上次观看进度 ${formattedTime}，是否从此处继续播放？`)
        resolve(shouldResume)
      })
    }
    
    // 获取视频类型
    const getVideoType = (url = null) => {
      const videoUrl = url || props.src
      
      if (props.type === 'hls' || (videoUrl && videoUrl.includes('.m3u8'))) {
        return 'application/x-mpegURL'
      } else if (props.type === 'dash' || (videoUrl && videoUrl.includes('.mpd'))) {
        return 'application/dash+xml'
      }
      return 'video/mp4'
    }
    
    // 设置事件监听器
    const setupEventListeners = () => {
      if (!player.value) return
      
      // 播放事件
      player.value.on('play', () => {
        isPlaying.value = true
        emit('play')
      })
      
      // 暂停事件
      player.value.on('pause', () => {
        isPlaying.value = false
        emit('pause')
      })
      
      // 结束事件
      player.value.on('ended', () => {
        isPlaying.value = false
        emit('ended')
      })
      
      // 时间更新
      player.value.on('timeupdate', () => {
        currentTime.value = player.value.currentTime()
        duration.value = player.value.duration() || 0
        playbackRate.value = player.value.playbackRate()
        
        // 更新试看剩余时间
        if (accessResult.value && 
            accessResult.value.access_type === 'preview' && 
            accessResult.value.preview_duration > 0) {
          previewTimeLeft.value = Math.max(0, accessResult.value.preview_duration - currentTime.value)
        }
        
        // 权限控制（由权限服务处理）
        // videoPermissionService.monitorPlayback 会处理权限控制逻辑
        
        emit('timeupdate', {
          currentTime: currentTime.value,
          duration: duration.value
        })
        
        // 发送进度更新事件
        if (duration.value > 0) {
          const progress = (currentTime.value / duration.value) * 100
          emit('progress-update', {
            currentTime: currentTime.value,
            duration: duration.value,
            progress: progress
          })
        }
      })
      
      // 全屏事件
      player.value.on('fullscreenchange', () => {
        isFullscreen.value = player.value.isFullscreen()
      })
      
      // 播放速度变化
      player.value.on('ratechange', () => {
        playbackRate.value = player.value.playbackRate()
      })
      
      // 错误处理
      player.value.on('error', (error) => {
        console.error('Video player error:', error)
      })
    }
    
    // 格式化时间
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
    
    // 处理升级
    const handleUpgrade = () => {
      emit('upgrade-required', {
        currentRole: props.userRole,
        requiredRole: props.minRole
      })
      // 这里可以跳转到升级页面
      router.push('/upgrade')
    }
    
    // 处理登录
    const handleLogin = () => {
      router.push('/login')
    }
    
    // 播放控制方法
    const play = () => {
      if (player.value && accessResult.value?.has_access) {
        player.value.play()
      }
    }
    
    const pause = () => {
      if (player.value) {
        player.value.pause()
      }
    }
    
    const seek = (time) => {
      if (!player.value || !accessResult.value?.has_access) return
      
      // 权限控制：试看模式限制跳转
      if (accessResult.value.access_type === 'preview' && 
          accessResult.value.preview_duration > 0) {
        const seekTime = Math.min(time, accessResult.value.preview_duration)
        player.value.currentTime(seekTime)
      } else {
        player.value.currentTime(time)
      }
    }
    
    const setVolume = (volume) => {
      if (player.value) {
        player.value.volume(volume)
      }
    }
    
    const setPlaybackRate = (rate) => {
      if (player.value) {
        player.value.playbackRate(rate)
      }
    }
    
    const toggleFullscreen = () => {
      if (player.value) {
        if (player.value.isFullscreen()) {
          player.value.exitFullscreen()
        } else {
          player.value.requestFullscreen()
        }
      }
    }
    
    // 监听课时ID变化
    watch(() => props.lessonId, async (newLessonId) => {
      if (newLessonId && player.value) {
        try {
          await checkPermissionAndSetupVideo()
          const sources = await getVideoSources()
          player.value.src(sources)
        } catch (error) {
          console.error('Failed to update video source:', error)
        }
      }
    })
    
    // 监听权限变化
    watch(() => props.userRole, async () => {
      // 权限变化时重新检查
      try {
        await checkPermissionAndSetupVideo()
        if (!accessResult.value?.has_access && isPlaying.value) {
          pause()
        }
      } catch (error) {
        console.error('Failed to recheck permissions:', error)
      }
    })
    
    onMounted(() => {
      initPlayer()
    })
    
    onBeforeUnmount(() => {
      if (player.value) {
        player.value.dispose()
      }
    })
    
    return {
      videoElement,
      player,
      isReady,
      isPlaying,
      isFullscreen,
      currentTime,
      duration,
      playbackRate,
      previewTimeLeft,
      accessResult,
      showPermissionOverlay,
      showPreviewNotice,
      permissionMessage,
      formatTime,
      handleUpgrade,
      handleLogin,
      play,
      pause,
      seek,
      setVolume,
      setPlaybackRate,
      toggleFullscreen
    }
  }
}
</script>

<style scoped>
.video-player-container {
  position: relative;
  width: 100%;
  background: #000;
  border-radius: 8px;
  overflow: hidden;
}

.video-wrapper {
  position: relative;
  width: 100%;
  background: #000;
}

.video-wrapper.fullscreen-mode {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  z-index: 9999;
}

.video-js {
  width: 100%;
  height: auto;
  font-family: inherit;
}

/* 权限控制遮罩 */
.permission-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.9);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.permission-content {
  text-align: center;
  color: white;
  padding: 2rem;
  max-width: 400px;
}

.permission-icon {
  font-size: 4rem;
  margin-bottom: 1rem;
}

.permission-title {
  font-size: 1.5rem;
  font-weight: 600;
  margin-bottom: 1rem;
  color: white;
}

.permission-description {
  font-size: 1rem;
  margin-bottom: 2rem;
  color: #ccc;
  line-height: 1.5;
}

.permission-actions {
  display: flex;
  gap: 1rem;
  justify-content: center;
  flex-wrap: wrap;
}

/* 试看提示 */
.preview-notice {
  position: absolute;
  top: 1rem;
  right: 1rem;
  background: rgba(0, 0, 0, 0.8);
  color: white;
  padding: 0.5rem 1rem;
  border-radius: 20px;
  font-size: 0.9rem;
  z-index: 100;
}

.preview-text {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

/* 播放器信息 */
.player-info {
  background: #f8f9fa;
  padding: 1rem;
  border-top: 1px solid #e9ecef;
}

.info-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.25rem 0;
}

.info-label {
  font-weight: 500;
  color: #6c757d;
}

.info-value {
  font-weight: 600;
  color: #2c3e50;
}

/* 按钮样式 */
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

.btn-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(102, 126, 234, 0.3);
}

.btn-upgrade {
  background: linear-gradient(135deg, #f39c12 0%, #e67e22 100%);
  color: white;
}

.btn-upgrade:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(243, 156, 18, 0.3);
}

/* Video.js 主题定制 */
:deep(.video-js) {
  font-size: 14px;
}

:deep(.vjs-big-play-button) {
  background: rgba(102, 126, 234, 0.9);
  border: none;
  border-radius: 50%;
  width: 80px;
  height: 80px;
  line-height: 80px;
  margin-top: -40px;
  margin-left: -40px;
}

:deep(.vjs-big-play-button:hover) {
  background: rgba(102, 126, 234, 1);
}

:deep(.vjs-control-bar) {
  background: linear-gradient(to top, rgba(0,0,0,0.8) 0%, rgba(0,0,0,0.4) 50%, transparent 100%);
  height: 60px;
}

:deep(.vjs-progress-control) {
  height: 6px;
}

:deep(.vjs-play-progress) {
  background: #667eea;
}

:deep(.vjs-volume-level) {
  background: #667eea;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .permission-content {
    padding: 1.5rem;
  }
  
  .permission-icon {
    font-size: 3rem;
  }
  
  .permission-title {
    font-size: 1.2rem;
  }
  
  .permission-actions {
    flex-direction: column;
  }
  
  .preview-notice {
    top: 0.5rem;
    right: 0.5rem;
    font-size: 0.8rem;
    padding: 0.4rem 0.8rem;
  }
  
  .player-info {
    padding: 0.75rem;
  }
  
  :deep(.vjs-big-play-button) {
    width: 60px;
    height: 60px;
    line-height: 60px;
    margin-top: -30px;
    margin-left: -30px;
  }
}

@media (max-width: 480px) {
  .permission-content {
    padding: 1rem;
  }
  
  .permission-title {
    font-size: 1.1rem;
  }
  
  .permission-description {
    font-size: 0.9rem;
  }
  
  .btn {
    padding: 0.6rem 1.2rem;
    font-size: 0.8rem;
  }
}
</style>