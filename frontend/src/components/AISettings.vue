<template>
  <div class="ai-settings-modal" v-if="visible" @click.self="close">
    <div class="settings-panel">
      <div class="settings-header">
        <h3>AI助手设置</h3>
        <button class="close-btn" @click="close">
          <i class="fas fa-times"></i>
        </button>
      </div>

      <div class="settings-content">
        <!-- 基本设置 -->
        <div class="setting-section">
          <h4>基本设置</h4>
          
          <div class="setting-item">
            <label>对话风格</label>
            <select v-model="settings.chatStyle" @change="updateSettings">
              <option value="friendly">友好</option>
              <option value="professional">专业</option>
              <option value="casual">随意</option>
            </select>
          </div>

          <div class="setting-item">
            <label>语言偏好</label>
            <select v-model="settings.language" @change="updateSettings">
              <option value="zh-CN">中文</option>
              <option value="en-US">English</option>
              <option value="ja-JP">日本語</option>
            </select>
          </div>

          <div class="setting-item">
            <label>首选AI模型</label>
            <select v-model="settings.preferredModel" @change="updateSettings">
              <option value="anthropic/claude-3-haiku">Claude 3 Haiku (快速)</option>
              <option value="anthropic/claude-3-sonnet">Claude 3 Sonnet (平衡)</option>
              <option value="openai/gpt-3.5-turbo">GPT-3.5 Turbo</option>
              <option value="openai/gpt-4">GPT-4 (高级)</option>
            </select>
          </div>
        </div>

        <!-- 功能设置 -->
        <div class="setting-section">
          <h4>功能设置</h4>
          
          <div class="setting-item">
            <label class="checkbox-label">
              <input 
                type="checkbox" 
                v-model="settings.autoSuggestions" 
                @change="updateSettings"
              >
              <span class="checkmark"></span>
              自动显示建议
            </label>
            <p class="setting-description">在对话中自动显示相关建议</p>
          </div>

          <div class="setting-item">
            <label class="checkbox-label">
              <input 
                type="checkbox" 
                v-model="settings.contextAware" 
                @change="updateSettings"
              >
              <span class="checkmark"></span>
              上下文感知
            </label>
            <p class="setting-description">根据当前页面内容提供相关帮助</p>
          </div>

          <div class="setting-item">
            <label class="checkbox-label">
              <input 
                type="checkbox" 
                v-model="settings.notifications" 
                @change="updateSettings"
              >
              <span class="checkmark"></span>
              消息通知
            </label>
            <p class="setting-description">接收AI助手的消息通知</p>
          </div>
        </div>

        <!-- 隐私设置 -->
        <div class="setting-section">
          <h4>隐私设置</h4>
          
          <div class="setting-item">
            <label class="checkbox-label">
              <input 
                type="checkbox" 
                v-model="settings.dataCollection" 
                @change="updateSettings"
              >
              <span class="checkmark"></span>
              数据收集
            </label>
            <p class="setting-description">允许收集使用数据以改进服务</p>
          </div>

          <div class="setting-item">
            <label>历史记录保留天数</label>
            <select v-model="settings.maxHistoryDays" @change="updateSettings">
              <option value="7">7天</option>
              <option value="30">30天</option>
              <option value="90">90天</option>
              <option value="365">1年</option>
            </select>
          </div>
        </div>

        <!-- 使用统计 -->
        <div class="setting-section">
          <h4>使用统计</h4>
          <div class="stats-grid">
            <div class="stat-item">
              <div class="stat-value">{{ stats.totalMessages || 0 }}</div>
              <div class="stat-label">总消息数</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ stats.todayMessages || 0 }}</div>
              <div class="stat-label">今日消息</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ stats.activeSessions || 0 }}</div>
              <div class="stat-label">活跃会话</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">${{ (stats.totalCost || 0).toFixed(4) }}</div>
              <div class="stat-label">总费用</div>
            </div>
          </div>
        </div>
      </div>

      <div class="settings-footer">
        <button class="btn-secondary" @click="resetSettings">重置设置</button>
        <button class="btn-primary" @click="saveSettings">保存设置</button>
      </div>
    </div>
  </div>
</template>

<script>
import aiAssistantService from '@/services/aiAssistant'

export default {
  name: 'AISettings',
  props: {
    visible: {
      type: Boolean,
      default: false
    }
  },
  data() {
    return {
      settings: {
        chatStyle: 'friendly',
        language: 'zh-CN',
        preferredModel: 'anthropic/claude-3-haiku',
        autoSuggestions: true,
        contextAware: true,
        notifications: true,
        dataCollection: true,
        maxHistoryDays: 30
      },
      stats: {
        totalMessages: 0,
        todayMessages: 0,
        activeSessions: 0,
        totalCost: 0
      },
      originalSettings: {}
    }
  },
  mounted() {
    this.loadSettings()
    this.loadStats()
  },
  watch: {
    visible(newVal) {
      if (newVal) {
        this.loadSettings()
        this.loadStats()
      }
    }
  },
  methods: {
    async loadSettings() {
      try {
        // 从本地存储加载设置
        const savedSettings = localStorage.getItem('ai-assistant-settings')
        if (savedSettings) {
          this.settings = { ...this.settings, ...JSON.parse(savedSettings) }
        }
        this.originalSettings = { ...this.settings }
      } catch (error) {
        console.error('加载设置失败:', error)
      }
    },

    async loadStats() {
      try {
        // 这里应该从API加载统计数据
        // 暂时使用模拟数据
        this.stats = {
          totalMessages: 156,
          todayMessages: 12,
          activeSessions: 3,
          totalCost: 0.0234
        }
      } catch (error) {
        console.error('加载统计数据失败:', error)
      }
    },

    updateSettings() {
      // 实时更新设置
      this.saveSettingsToLocal()
    },

    saveSettingsToLocal() {
      try {
        localStorage.setItem('ai-assistant-settings', JSON.stringify(this.settings))
      } catch (error) {
        console.error('保存设置到本地失败:', error)
      }
    },

    async saveSettings() {
      try {
        // 保存到服务器
        await this.saveSettingsToServer()
        this.saveSettingsToLocal()
        this.$emit('settings-updated', this.settings)
        this.$message.success('设置已保存')
        this.close()
      } catch (error) {
        console.error('保存设置失败:', error)
        this.$message.error('保存设置失败')
      }
    },

    async saveSettingsToServer() {
      // 这里应该调用API保存设置到服务器
      // 暂时只保存到本地
      return Promise.resolve()
    },

    resetSettings() {
      this.settings = {
        chatStyle: 'friendly',
        language: 'zh-CN',
        preferredModel: 'anthropic/claude-3-haiku',
        autoSuggestions: true,
        contextAware: true,
        notifications: true,
        dataCollection: true,
        maxHistoryDays: 30
      }
      this.updateSettings()
    },

    close() {
      this.$emit('close')
    }
  }
}
</script>

<style scoped>
.ai-settings-modal {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 2000;
}

.settings-panel {
  background: white;
  border-radius: 12px;
  width: 90%;
  max-width: 500px;
  max-height: 80vh;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
}

.settings-header {
  padding: 20px;
  border-bottom: 1px solid #f0f0f0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.settings-header h3 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.close-btn {
  background: none;
  border: none;
  color: white;
  font-size: 18px;
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  transition: background 0.2s;
}

.close-btn:hover {
  background: rgba(255, 255, 255, 0.2);
}

.settings-content {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
}

.setting-section {
  margin-bottom: 24px;
}

.setting-section h4 {
  margin: 0 0 16px 0;
  font-size: 16px;
  font-weight: 600;
  color: #333;
  border-bottom: 2px solid #f0f0f0;
  padding-bottom: 8px;
}

.setting-item {
  margin-bottom: 16px;
}

.setting-item label {
  display: block;
  margin-bottom: 6px;
  font-weight: 500;
  color: #555;
}

.setting-item select {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
  background: white;
  transition: border-color 0.2s;
}

.setting-item select:focus {
  outline: none;
  border-color: #667eea;
}

.checkbox-label {
  display: flex !important;
  align-items: center;
  cursor: pointer;
  margin-bottom: 4px !important;
}

.checkbox-label input[type="checkbox"] {
  display: none;
}

.checkmark {
  width: 18px;
  height: 18px;
  border: 2px solid #ddd;
  border-radius: 4px;
  margin-right: 8px;
  position: relative;
  transition: all 0.2s;
}

.checkbox-label input[type="checkbox"]:checked + .checkmark {
  background: #667eea;
  border-color: #667eea;
}

.checkbox-label input[type="checkbox"]:checked + .checkmark::after {
  content: '✓';
  position: absolute;
  top: -2px;
  left: 2px;
  color: white;
  font-size: 12px;
  font-weight: bold;
}

.setting-description {
  font-size: 12px;
  color: #888;
  margin: 4px 0 0 0;
  line-height: 1.4;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.stat-item {
  text-align: center;
  padding: 16px;
  background: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #667eea;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 12px;
  color: #666;
}

.settings-footer {
  padding: 20px;
  border-top: 1px solid #f0f0f0;
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  background: #f8f9fa;
}

.btn-secondary {
  padding: 8px 16px;
  border: 1px solid #ddd;
  background: white;
  color: #666;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.btn-secondary:hover {
  background: #f5f5f5;
  border-color: #bbb;
}

.btn-primary {
  padding: 8px 16px;
  border: none;
  background: #667eea;
  color: white;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: background 0.2s;
}

.btn-primary:hover {
  background: #5a67d8;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .settings-panel {
    width: 95%;
    max-height: 90vh;
  }
  
  .stats-grid {
    grid-template-columns: 1fr;
  }
  
  .settings-footer {
    flex-direction: column;
  }
  
  .btn-secondary,
  .btn-primary {
    width: 100%;
  }
}
</style>