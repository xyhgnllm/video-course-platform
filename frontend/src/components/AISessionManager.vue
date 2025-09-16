<template>
  <div class="session-manager" v-if="visible">
    <div class="session-header">
      <h4>会话管理</h4>
      <div class="session-actions">
        <button class="action-btn" @click="createNewSession" title="新建会话">
          <i class="fas fa-plus"></i>
        </button>
        <button class="action-btn" @click="close" title="关闭">
          <i class="fas fa-times"></i>
        </button>
      </div>
    </div>

    <div class="session-list">
      <div v-if="sessions.length === 0" class="empty-state">
        <i class="fas fa-comments"></i>
        <p>暂无会话记录</p>
        <button class="btn-primary" @click="createNewSession">
          开始新对话
        </button>
      </div>

      <div 
        v-for="session in sessions" 
        :key="session.session_id"
        class="session-item"
        :class="{ 'active': session.session_id === currentSessionId }"
        @click="switchToSession(session.session_id)"
      >
        <div class="session-info">
          <div class="session-title">
            {{ session.title || '未命名会话' }}
          </div>
          <div class="session-meta">
            <span class="session-time">{{ formatTime(session.last_message) }}</span>
            <span class="session-count">{{ session.message_count || 0 }} 条消息</span>
          </div>
          <div v-if="session.context" class="session-context">
            <span v-if="session.context.course_id" class="context-tag">
              <i class="fas fa-book"></i>
              课程 #{{ session.context.course_id }}
            </span>
            <span v-if="session.context.lesson_id" class="context-tag">
              <i class="fas fa-play-circle"></i>
              课时 #{{ session.context.lesson_id }}
            </span>
          </div>
        </div>
        
        <div class="session-actions">
          <button 
            class="action-btn small" 
            @click.stop="renameSession(session)"
            title="重命名"
          >
            <i class="fas fa-edit"></i>
          </button>
          <button 
            class="action-btn small danger" 
            @click.stop="deleteSession(session.session_id)"
            title="删除"
          >
            <i class="fas fa-trash"></i>
          </button>
        </div>
      </div>
    </div>

    <div class="session-footer">
      <div class="session-stats">
        <span>共 {{ sessions.length }} 个会话</span>
        <span>总计 {{ totalMessages }} 条消息</span>
      </div>
      <button class="btn-secondary" @click="clearAllSessions">
        清空所有会话
      </button>
    </div>

    <!-- 重命名对话框 -->
    <div v-if="showRenameDialog" class="rename-dialog" @click.self="cancelRename">
      <div class="rename-content">
        <h5>重命名会话</h5>
        <input 
          v-model="renameTitle" 
          type="text" 
          placeholder="输入会话标题"
          @keyup.enter="confirmRename"
          @keyup.escape="cancelRename"
          ref="renameInput"
        >
        <div class="rename-actions">
          <button class="btn-secondary" @click="cancelRename">取消</button>
          <button class="btn-primary" @click="confirmRename">确定</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import aiAssistantService from '@/services/aiAssistant'

export default {
  name: 'AISessionManager',
  props: {
    visible: {
      type: Boolean,
      default: false
    },
    currentSessionId: {
      type: String,
      default: null
    }
  },
  data() {
    return {
      sessions: [],
      showRenameDialog: false,
      renameTitle: '',
      renamingSession: null,
      loading: false
    }
  },
  computed: {
    totalMessages() {
      return this.sessions.reduce((total, session) => {
        return total + (session.message_count || 0)
      }, 0)
    }
  },
  mounted() {
    if (this.visible) {
      this.loadSessions()
    }
  },
  watch: {
    visible(newVal) {
      if (newVal) {
        this.loadSessions()
      }
    }
  },
  methods: {
    async loadSessions() {
      this.loading = true
      try {
        // 这里应该从API加载会话列表
        // 暂时使用模拟数据
        this.sessions = [
          {
            session_id: 'session_1',
            title: 'JavaScript 基础学习',
            last_message: new Date(Date.now() - 3600000),
            message_count: 15,
            context: {
              course_id: 1,
              page_type: 'course'
            },
            is_active: true
          },
          {
            session_id: 'session_2',
            title: 'React 组件开发',
            last_message: new Date(Date.now() - 86400000),
            message_count: 8,
            context: {
              course_id: 2,
              lesson_id: 5,
              page_type: 'lesson'
            },
            is_active: true
          },
          {
            session_id: 'session_3',
            title: '学习计划制定',
            last_message: new Date(Date.now() - 172800000),
            message_count: 12,
            context: {
              page_type: 'dashboard'
            },
            is_active: true
          }
        ]
      } catch (error) {
        console.error('加载会话列表失败:', error)
        this.$message.error('加载会话列表失败')
      } finally {
        this.loading = false
      }
    },

    createNewSession() {
      const sessionId = aiAssistantService.startNewSession()
      this.$emit('session-changed', sessionId)
      this.close()
    },

    switchToSession(sessionId) {
      aiAssistantService.switchToSession(sessionId)
      this.$emit('session-changed', sessionId)
      this.close()
    },

    renameSession(session) {
      this.renamingSession = session
      this.renameTitle = session.title || ''
      this.showRenameDialog = true
      
      this.$nextTick(() => {
        if (this.$refs.renameInput) {
          this.$refs.renameInput.focus()
          this.$refs.renameInput.select()
        }
      })
    },

    async confirmRename() {
      if (!this.renameTitle.trim()) {
        this.$message.error('会话标题不能为空')
        return
      }

      try {
        // 这里应该调用API更新会话标题
        const sessionIndex = this.sessions.findIndex(s => s.session_id === this.renamingSession.session_id)
        if (sessionIndex !== -1) {
          this.sessions[sessionIndex].title = this.renameTitle.trim()
        }
        
        this.$message.success('会话已重命名')
        this.cancelRename()
      } catch (error) {
        console.error('重命名会话失败:', error)
        this.$message.error('重命名会话失败')
      }
    },

    cancelRename() {
      this.showRenameDialog = false
      this.renameTitle = ''
      this.renamingSession = null
    },

    async deleteSession(sessionId) {
      try {
        const confirmed = await this.$confirm('确定要删除这个会话吗？此操作不可恢复。', '确认删除', {
          confirmButtonText: '删除',
          cancelButtonText: '取消',
          type: 'warning'
        })

        if (confirmed) {
          await aiAssistantService.clearChatHistory(sessionId)
          this.sessions = this.sessions.filter(s => s.session_id !== sessionId)
          
          // 如果删除的是当前会话，切换到新会话
          if (sessionId === this.currentSessionId) {
            this.createNewSession()
          }
          
          this.$message.success('会话已删除')
        }
      } catch (error) {
        if (error !== 'cancel') {
          console.error('删除会话失败:', error)
          this.$message.error('删除会话失败')
        }
      }
    },

    async clearAllSessions() {
      try {
        const confirmed = await this.$confirm('确定要清空所有会话吗？此操作不可恢复。', '确认清空', {
          confirmButtonText: '清空',
          cancelButtonText: '取消',
          type: 'warning'
        })

        if (confirmed) {
          // 这里应该调用API清空所有会话
          this.sessions = []
          this.createNewSession()
          this.$message.success('所有会话已清空')
        }
      } catch (error) {
        if (error !== 'cancel') {
          console.error('清空会话失败:', error)
          this.$message.error('清空会话失败')
        }
      }
    },

    formatTime(timestamp) {
      if (!timestamp) return ''
      
      const date = new Date(timestamp)
      const now = new Date()
      const diff = now - date

      if (diff < 60000) { // 1分钟内
        return '刚刚'
      } else if (diff < 3600000) { // 1小时内
        return Math.floor(diff / 60000) + '分钟前'
      } else if (diff < 86400000) { // 24小时内
        return Math.floor(diff / 3600000) + '小时前'
      } else if (diff < 604800000) { // 7天内
        return Math.floor(diff / 86400000) + '天前'
      } else {
        return date.toLocaleDateString()
      }
    },

    close() {
      this.$emit('close')
    }
  }
}
</script>

<style scoped>
.session-manager {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: white;
  border-radius: 16px;
  display: flex;
  flex-direction: column;
  z-index: 10;
}

.session-header {
  padding: 16px;
  border-bottom: 1px solid #f0f0f0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 16px 16px 0 0;
}

.session-header h4 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}

.session-actions {
  display: flex;
  gap: 8px;
}

.action-btn {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  color: white;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.2s;
}

.action-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}

.action-btn.small {
  width: 24px;
  height: 24px;
  font-size: 12px;
  background: #f8f9fa;
  color: #666;
  border-radius: 4px;
}

.action-btn.small:hover {
  background: #e9ecef;
}

.action-btn.small.danger {
  color: #dc3545;
}

.action-btn.small.danger:hover {
  background: #f8d7da;
  color: #721c24;
}

.session-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.empty-state {
  text-align: center;
  padding: 40px 20px;
  color: #666;
}

.empty-state i {
  font-size: 48px;
  color: #ddd;
  margin-bottom: 16px;
}

.empty-state p {
  margin: 16px 0;
  font-size: 14px;
}

.session-item {
  padding: 12px;
  border-radius: 8px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.2s;
  border: 1px solid transparent;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.session-item:hover {
  background: #f8f9fa;
  border-color: #e9ecef;
}

.session-item.active {
  background: #e3f2fd;
  border-color: #667eea;
}

.session-info {
  flex: 1;
  min-width: 0;
}

.session-title {
  font-weight: 500;
  color: #333;
  margin-bottom: 4px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.session-meta {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: #666;
  margin-bottom: 4px;
}

.session-context {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.context-tag {
  background: #f0f2ff;
  color: #667eea;
  padding: 2px 6px;
  border-radius: 10px;
  font-size: 10px;
  display: flex;
  align-items: center;
  gap: 2px;
}

.session-item .session-actions {
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.2s;
}

.session-item:hover .session-actions {
  opacity: 1;
}

.session-footer {
  padding: 16px;
  border-top: 1px solid #f0f0f0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #f8f9fa;
  border-radius: 0 0 16px 16px;
}

.session-stats {
  font-size: 12px;
  color: #666;
  display: flex;
  gap: 16px;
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

.btn-secondary {
  padding: 6px 12px;
  border: 1px solid #ddd;
  background: white;
  color: #666;
  border-radius: 6px;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s;
}

.btn-secondary:hover {
  background: #f5f5f5;
  border-color: #bbb;
}

/* 重命名对话框 */
.rename-dialog {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 16px;
}

.rename-content {
  background: white;
  padding: 20px;
  border-radius: 8px;
  width: 80%;
  max-width: 300px;
}

.rename-content h5 {
  margin: 0 0 16px 0;
  font-size: 16px;
  color: #333;
}

.rename-content input {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
  margin-bottom: 16px;
  box-sizing: border-box;
}

.rename-content input:focus {
  outline: none;
  border-color: #667eea;
}

.rename-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .session-meta {
    flex-direction: column;
    gap: 4px;
  }
  
  .session-footer {
    flex-direction: column;
    gap: 12px;
    align-items: stretch;
  }
  
  .session-stats {
    justify-content: center;
  }
}
</style>