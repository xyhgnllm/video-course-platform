/**
 * Video.js 播放器配置工具
 */

// HLS 配置
export const hlsConfig = {
  html5: {
    vhs: {
      overrideNative: true,
      enableLowInitialPlaylist: true,
      smoothQualityChange: true,
      handlePartialData: true,
      experimentalBufferBasedABR: true
    }
  },
  techOrder: ['html5'],
  sources: []
}

// 播放器默认配置
export const defaultPlayerConfig = {
  controls: true,
  responsive: true,
  fluid: true,
  playbackRates: [0.5, 0.75, 1, 1.25, 1.5, 2],
  preload: 'metadata',
  language: 'zh-CN',
  languages: {
    'zh-CN': {
      'Play': '播放',
      'Pause': '暂停',
      'Mute': '静音',
      'Unmute': '取消静音',
      'Fullscreen': '全屏',
      'Exit Fullscreen': '退出全屏',
      'Picture-in-Picture': '画中画',
      'Exit Picture-in-Picture': '退出画中画',
      'Captions': '字幕',
      'Subtitles': '字幕',
      'Audio Track': '音轨',
      'Quality': '画质',
      'Speed': '速度',
      'Volume Level': '音量',
      'Progress Bar': '进度条',
      'progress bar timing: currentTime={1} duration={2}': '当前时间 {1} 总时长 {2}',
      'The media is encrypted and we do not have the keys to decrypt it.': '媒体已加密，无法解密播放。',
      'The media could not be loaded, either because the server or network failed or because the format is not supported.': '无法加载媒体，可能是网络问题或格式不支持。'
    }
  }
}

// 质量选择器配置
export const qualityConfig = {
  default: 'auto',
  options: [
    { label: '自动', value: 'auto' },
    { label: '1080p', value: '1080' },
    { label: '720p', value: '720' },
    { label: '480p', value: '480' },
    { label: '360p', value: '360' }
  ]
}

// 播放速度配置
export const playbackRateConfig = {
  rates: [0.25, 0.5, 0.75, 1, 1.25, 1.5, 1.75, 2],
  default: 1
}

// 权限级别映射
export const permissionLevels = {
  'guest': 0,
  'registered': 1,
  'vip': 2,
  'private_tutor': 3
}

// 根据用户权限获取播放器配置
export function getPlayerConfigForUser(userRole, courseConfig = {}) {
  const baseConfig = { ...defaultPlayerConfig }
  
  // 根据用户权限调整配置
  switch (userRole) {
    case 'guest':
      // 游客限制功能
      baseConfig.playbackRates = [1] // 只允许正常速度
      baseConfig.contextMenu = false // 禁用右键菜单
      break
      
    case 'registered':
      // 注册用户基础功能
      baseConfig.playbackRates = [0.75, 1, 1.25]
      break
      
    case 'vip':
      // VIP 用户完整功能
      baseConfig.playbackRates = playbackRateConfig.rates
      break
      
    case 'private_tutor':
      // 私教用户所有功能
      baseConfig.playbackRates = playbackRateConfig.rates
      baseConfig.download = true // 允许下载
      break
  }
  
  // 合并课程特定配置
  return { ...baseConfig, ...courseConfig }
}

// 创建 HLS 源配置
export function createHLSSource(url, label = 'auto') {
  return {
    src: url,
    type: 'application/x-mpegURL',
    label: label
  }
}

// 创建 MP4 源配置
export function createMP4Source(url, quality = 'auto') {
  return {
    src: url,
    type: 'video/mp4',
    label: quality
  }
}

// 创建多质量源配置
export function createMultiQualitySources(sources) {
  return sources.map(source => ({
    src: source.url,
    type: source.type || 'video/mp4',
    label: source.quality || 'auto',
    res: source.resolution
  }))
}

// 检查浏览器支持
export function checkBrowserSupport() {
  const support = {
    hls: false,
    dash: false,
    mp4: true,
    webm: false
  }
  
  const video = document.createElement('video')
  
  // 检查 HLS 支持
  if (video.canPlayType('application/vnd.apple.mpegurl') || 
      video.canPlayType('application/x-mpegURL')) {
    support.hls = true
  }
  
  // 检查 DASH 支持
  if (video.canPlayType('application/dash+xml')) {
    support.dash = true
  }
  
  // 检查 WebM 支持
  if (video.canPlayType('video/webm')) {
    support.webm = true
  }
  
  return support
}

// 获取推荐的视频格式
export function getRecommendedFormat() {
  const support = checkBrowserSupport()
  
  if (support.hls) {
    return 'hls'
  } else if (support.dash) {
    return 'dash'
  } else {
    return 'mp4'
  }
}

// 错误处理配置
export const errorMessages = {
  'zh-CN': {
    1: '视频加载被中止',
    2: '网络错误导致视频下载失败',
    3: '视频解码失败',
    4: '不支持的视频格式',
    5: '视频加密，无法播放',
    default: '播放出现未知错误'
  }
}

// 获取错误信息
export function getErrorMessage(errorCode, language = 'zh-CN') {
  const messages = errorMessages[language] || errorMessages['zh-CN']
  return messages[errorCode] || messages.default
}

// 播放器事件配置
export const playerEvents = {
  // 基础事件
  ready: 'ready',
  play: 'play',
  pause: 'pause',
  ended: 'ended',
  error: 'error',
  
  // 时间事件
  timeupdate: 'timeupdate',
  durationchange: 'durationchange',
  progress: 'progress',
  
  // 音量事件
  volumechange: 'volumechange',
  
  // 全屏事件
  fullscreenchange: 'fullscreenchange',
  
  // 质量变化
  qualitychange: 'qualitychange',
  
  // 速度变化
  ratechange: 'ratechange',
  
  // 缓冲事件
  waiting: 'waiting',
  canplay: 'canplay',
  canplaythrough: 'canplaythrough'
}

// 键盘快捷键配置
export const keyboardShortcuts = {
  space: 'togglePlay',      // 空格键播放/暂停
  left: 'seekBackward',     // 左箭头后退
  right: 'seekForward',     // 右箭头前进
  up: 'volumeUp',          // 上箭头音量+
  down: 'volumeDown',      // 下箭头音量-
  f: 'toggleFullscreen',   // F键全屏
  m: 'toggleMute',         // M键静音
  k: 'togglePlay'          // K键播放/暂停
}

export default {
  hlsConfig,
  defaultPlayerConfig,
  qualityConfig,
  playbackRateConfig,
  permissionLevels,
  getPlayerConfigForUser,
  createHLSSource,
  createMP4Source,
  createMultiQualitySources,
  checkBrowserSupport,
  getRecommendedFormat,
  getErrorMessage,
  playerEvents,
  keyboardShortcuts
}