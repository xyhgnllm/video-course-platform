<template>
  <div class="profile">
    <div class="container">
      <h1>个人中心</h1>
      
      <div class="profile-content">
        <div class="card">
          <div class="card-header">
            <h3>个人信息</h3>
          </div>
          <div class="card-body">
            <div v-if="user" class="user-info">
              <div class="info-item">
                <label>手机号：</label>
                <span>{{ user.phone }}</span>
              </div>
              <div class="info-item">
                <label>红兔码：</label>
                <span>{{ user.rabbit_code }}</span>
              </div>
              <div class="info-item">
                <label>用户名：</label>
                <span>{{ user.username || '未设置' }}</span>
              </div>
              <div class="info-item">
                <label>用户角色：</label>
                <span class="role-badge" :class="user.role">{{ getRoleText(user.role) }}</span>
              </div>
              <div class="info-item">
                <label>注册时间：</label>
                <span>{{ formatDate(user.created_at) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { computed } from 'vue'
import { useAuthStore } from '../../stores/auth'

export default {
  name: 'Profile',
  setup() {
    const authStore = useAuthStore()
    
    const user = computed(() => authStore.user)
    
    const getRoleText = (role) => {
      const roleMap = {
        guest: '游客',
        registered: '注册用户',
        vip: 'VIP用户',
        private_tutor: '私教用户'
      }
      return roleMap[role] || role
    }
    
    const formatDate = (dateString) => {
      if (!dateString) return '未知'
      return new Date(dateString).toLocaleDateString('zh-CN')
    }
    
    return {
      user,
      getRoleText,
      formatDate
    }
  }
}
</script>

<style scoped>
.profile {
  padding: 2rem 0;
}

.profile-content {
  max-width: 600px;
  margin: 0 auto;
}

.user-info {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.info-item {
  display: flex;
  align-items: center;
}

.info-item label {
  font-weight: 500;
  min-width: 100px;
  margin-right: 1rem;
}

.role-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.9rem;
  font-weight: 500;
}

.role-badge.guest {
  background-color: #e9ecef;
  color: #495057;
}

.role-badge.registered {
  background-color: #d1ecf1;
  color: #0c5460;
}

.role-badge.vip {
  background-color: #fff3cd;
  color: #856404;
}

.role-badge.private_tutor {
  background-color: #d4edda;
  color: #155724;
}
</style>