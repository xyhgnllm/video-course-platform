import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useAuthStore } from '../stores/auth'
import { 
  getPlayerConfigForUser, 
  permissionLevels,
  playerEvents,
  getErrorMessage
} from '../utils/videoPlayerConfig'

/**
 * 视频播放器 Composable
 * @param {Object} options 配置选项
 * @returns {Object} 播放器状态和方法
 */
export function useVideoPlayer(options = {}) {
  const authStore = useAuthStore()
  
  // 播放器状态
  const player = ref(null)
  const isReady = ref(false)
  const isPlaying = ref(false)
  const isLoading = ref(false)
  const isFullscreen = ref(false)
  const isMuted = ref(false)
  const currentTime = ref(0)
  const duration = ref(0)
  const volume = ref(1)
  const playbackRate = ref(1)
  const buffered = ref(0)
  const error = ref(null)
  
  // 权限相关状态
  const hasPermission = ref(true)
  const previewTimeLeft = ref(0)
  const isPreviewMode = ref(false)
  
  // 播放统计
  const watchTime = ref(0)
  const lastUpdateTime = ref(0)
  
  // 计算属性
  const progress = computed(() => {
    return duration.value > 0 ? (currentTime.value / duration.value) * 100 : 0
  })
  
  const bufferedProgress = computed(() => {
    return duration.value > 0 ? (buffered.value / duration.value) * 100 : 0
  })
  
  const remainingTime = computed(() => {
    return Math.max(0, duration.value - currentTime.value)
  })
  
  const isNearEnd = computed(() => {
    return remainingTime.value <= 30 // 剩余30秒认为接近结束
  })
  
  // 权限检查
  const checkPermission = (userRole, minRole, isFree = false) => {
    if (isFree) return true
    
    const userLevel = permissionLevels[userRole] || 0
    const requiredLevel = permissionLevels[minRole] || 0
    
    return userLevel >= requiredLevel
  }
  
  // 更新权限状态
  const updatePermissionStatus = (userRole, minRole, isFree, previewDuration = 0) => {
    hasPermission.value = checkPermission(userRole, minRole, isFree)
    isPreviewMode.value = !hasPermission.value && previewDuration > 0
    
    if (isPreviewMode.value) {
      previewTimeLeft.value = Math.max(0, previewDuration - currentTime.value)
    }
  }
  
  // 播放控制方法
  const play = async () => {
    if (!player.value || !hasPermission.value) return false
    
    try {
      await player.value.play()
      return true
    } catch (err) {
      console.error('Play failed:', err)
      error.value = err
      return false
    }
  }
  
  const pause = () => {
    if (!player.value) return
    
    player.value.pause()
  }
  
  const togglePlay = async () => {
    if (isPlaying.value) {
      pause()
    } else {
      await play()
    }
  }
  
  const seek = (time) => {
    if (!player.value) return
    
    // 权限检查：如果是预览模式，限制跳转范围
    if (isPreviewMode.value && options.previewDuration) {
      time = Math.min(time, options.previewDuration)
    }
    
    player.value.currentTime(time)
  }
  
  const seekBy = (seconds) => {
    const newTime = Math.max(0, Math.min(duration.value, currentTime.value + seconds))
    seek(newTime)
  }
  
  const setVolume = (vol) => {
    if (!player.value) return
    
    const newVolume = Math.max(0, Math.min(1, vol))
    player.value.volume(newVolume)
    volume.value = newVolume
  }
  
  const toggleMute = () => {
    if (!player.value) return
    
    const newMutedState = !isMuted.value
    player.value.muted(newMutedState)
    isMuted.value = newMutedState
  }
  
  const setPlaybackRate = (rate) => {
    if (!player.value) return
    
    player.value.playbackRate(rate)
    playbackRate.value = rate
  }
  
  const toggleFullscreen = () => {
    if (!player.value) return
    
    if (isFullscreen.value) {
      player.value.exitFullscreen()
    } else {
      player.value.requestFullscreen()
    }
  }
  
  // 质量控制
  const changeQuality = (qualityLevel) => {
    if (!player.value) return
    
    // 这里需要根据实际的质量切换插件实现
    // 例如使用 videojs-contrib-quality-levels
    console.log('Changing quality to:', qualityLevel)
  }
  
  // 字幕控制
  const toggleSubtitles = () => {
    if (!player.value) return
    
    const tracks = player.value.textTracks()
    for (let i = 0; i < tracks.length; i++) {
      const track = tracks[i]
      if (track.kind === 'subtitles' || track.kind === 'captions') {
        track.mode = track.mode === 'showing' ? 'hidden' : 'showing'
        break
      }
    }
  }
  
  // 事件处理器
  const setupEventListeners = () => {
    if (!player.value) return
    
    // 播放状态事件
    player.value.on(playerEvents.play, () => {
      isPlaying.value = true
      lastUpdateTime.value = Date.now()
    })
    
    player.value.on(playerEvents.pause, () => {
      isPlaying.value = false
      updateWatchTime()
    })
    
    player.value.on(playerEvents.ended, () => {
      isPlaying.value = false
      updateWatchTime()
    })
    
    // 时间更新事件
    player.value.on(playerEvents.timeupdate, () => {
      currentTime.value = player.value.currentTime()
      duration.value = player.value.duration() || 0
      
      // 更新观看时间
      updateWatchTime()
      
      // 更新预览剩余时间
      if (isPreviewMode.value && options.previewDuration) {
        previewTimeLeft.value = Math.max(0, options.previewDuration - currentTime.value)
        
        // 预览时间到达限制
        if (currentTime.value >= options.previewDuration) {
          pause()
          // 触发权限阻止事件
          if (options.onPermissionBlocked) {
            options.onPermissionBlocked({
              currentTime: currentTime.value,
              previewDuration: options.previewDuration
            })
          }
        }
      }
    })
    
    // 缓冲进度事件
    player.value.on(playerEvents.progress, () => {
      const bufferedEnd = player.value.buffered().length > 0 
        ? player.value.buffered().end(player.value.buffered().length - 1)
        : 0
      buffered.value = bufferedEnd
    })
    
    // 音量变化事件
    player.value.on(playerEvents.volumechange, () => {
      volume.value = player.value.volume()
      isMuted.value = player.value.muted()
    })
    
    // 播放速度变化事件
    player.value.on(playerEvents.ratechange, () => {
      playbackRate.value = player.value.playbackRate()
    })
    
    // 全屏变化事件
    player.value.on(playerEvents.fullscreenchange, () => {
      isFullscreen.value = player.value.isFullscreen()
    })
    
    // 加载状态事件
    player.value.on(playerEvents.waiting, () => {
      isLoading.value = true
    })
    
    player.value.on(playerEvents.canplay, () => {
      isLoading.value = false
    })
    
    // 错误事件
    player.value.on(playerEvents.error, (err) => {
      error.value = {
        code: err.code,
        message: getErrorMessage(err.code)
      }
      isLoading.value = false
    })
  }
  
  // 更新观看时间
  const updateWatchTime = () => {
    if (isPlaying.value && lastUpdateTime.value > 0) {
      const now = Date.now()
      const elapsed = (now - lastUpdateTime.value) / 1000
      watchTime.value += elapsed
      lastUpdateTime.value = now
    }
  }
  
  // 获取播放统计
  const getPlaybackStats = () => {
    return {
      watchTime: watchTime.value,
      progress: progress.value,
      currentTime: currentTime.value,
      duration: duration.value,
      completionRate: duration.value > 0 ? (currentTime.value / duration.value) : 0
    }
  }
  
  // 重置播放器状态
  const reset = () => {
    currentTime.value = 0
    duration.value = 0
    watchTime.value = 0
    lastUpdateTime.value = 0
    error.value = null
    isPlaying.value = false
    isLoading.value = false
  }
  
  // 键盘快捷键处理
  const handleKeyboard = (event) => {
    if (!player.value || !isReady.value) return
    
    // 防止在输入框中触发
    if (event.target.tagName === 'INPUT' || event.target.tagName === 'TEXTAREA') {
      return
    }
    
    switch (event.code) {
      case 'Space':
      case 'KeyK':
        event.preventDefault()
        togglePlay()
        break
        
      case 'ArrowLeft':
        event.preventDefault()
        seekBy(-10)
        break
        
      case 'ArrowRight':
        event.preventDefault()
        seekBy(10)
        break
        
      case 'ArrowUp':
        event.preventDefault()
        setVolume(volume.value + 0.1)
        break
        
      case 'ArrowDown':
        event.preventDefault()
        setVolume(volume.value - 0.1)
        break
        
      case 'KeyF':
        event.preventDefault()
        toggleFullscreen()
        break
        
      case 'KeyM':
        event.preventDefault()
        toggleMute()
        break
        
      case 'Comma':
        if (event.shiftKey) {
          event.preventDefault()
          setPlaybackRate(Math.max(0.25, playbackRate.value - 0.25))
        }
        break
        
      case 'Period':
        if (event.shiftKey) {
          event.preventDefault()
          setPlaybackRate(Math.min(2, playbackRate.value + 0.25))
        }
        break
    }
  }
  
  // 监听器设置
  const setupKeyboardListeners = () => {
    document.addEventListener('keydown', handleKeyboard)
  }
  
  const removeKeyboardListeners = () => {
    document.removeEventListener('keydown', handleKeyboard)
  }
  
  // 生命周期
  onMounted(() => {
    if (options.enableKeyboard !== false) {
      setupKeyboardListeners()
    }
  })
  
  onBeforeUnmount(() => {
    removeKeyboardListeners()
    updateWatchTime()
  })
  
  // 监听用户权限变化
  watch(() => authStore.user?.role, (newRole) => {
    if (options.minRole) {
      updatePermissionStatus(
        newRole || 'guest',
        options.minRole,
        options.isFree,
        options.previewDuration
      )
    }
  })
  
  return {
    // 播放器实例
    player,
    
    // 状态
    isReady,
    isPlaying,
    isLoading,
    isFullscreen,
    isMuted,
    currentTime,
    duration,
    volume,
    playbackRate,
    buffered,
    error,
    
    // 权限状态
    hasPermission,
    previewTimeLeft,
    isPreviewMode,
    
    // 计算属性
    progress,
    bufferedProgress,
    remainingTime,
    isNearEnd,
    
    // 播放控制方法
    play,
    pause,
    togglePlay,
    seek,
    seekBy,
    setVolume,
    toggleMute,
    setPlaybackRate,
    toggleFullscreen,
    changeQuality,
    toggleSubtitles,
    
    // 工具方法
    updatePermissionStatus,
    setupEventListeners,
    getPlaybackStats,
    reset,
    
    // 统计数据
    watchTime
  }
}