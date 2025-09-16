<template>
  <nav class="breadcrumb" aria-label="面包屑导航">
    <div class="container">
      <ol class="breadcrumb-list">
        <li class="breadcrumb-item">
          <router-link to="/" class="breadcrumb-link">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path>
              <polyline points="9,22 9,12 15,12 15,22"></polyline>
            </svg>
            首页
          </router-link>
        </li>
        <li 
          v-for="(item, index) in breadcrumbItems" 
          :key="index" 
          class="breadcrumb-item"
          :class="{ 'breadcrumb-current': index === breadcrumbItems.length - 1 }"
        >
          <svg class="breadcrumb-separator" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="9,18 15,12 9,6"></polyline>
          </svg>
          <router-link 
            v-if="item.to && index !== breadcrumbItems.length - 1" 
            :to="item.to" 
            class="breadcrumb-link"
          >
            {{ item.text }}
          </router-link>
          <span v-else class="breadcrumb-text">{{ item.text }}</span>
        </li>
      </ol>
    </div>
  </nav>
</template>

<script>
import { computed } from 'vue'
import { useRoute } from 'vue-router'

export default {
  name: 'Breadcrumb',
  props: {
    items: {
      type: Array,
      default: () => []
    }
  },
  setup(props) {
    const route = useRoute()
    
    const breadcrumbItems = computed(() => {
      if (props.items.length > 0) {
        return props.items
      }
      
      // Auto-generate breadcrumb based on route
      const items = []
      const pathSegments = route.path.split('/').filter(segment => segment)
      
      pathSegments.forEach((segment, index) => {
        const path = '/' + pathSegments.slice(0, index + 1).join('/')
        let text = segment
        
        // Convert route names to Chinese
        switch (segment) {
          case 'categories':
            text = '分类'
            break
          case 'courses':
            text = '课程'
            break
          case 'profile':
            text = '个人资料'
            break
          case 'login':
            text = '登录'
            break
          case 'register':
            text = '注册'
            break
          default:
            // If it's a number, it might be an ID
            if (/^\d+$/.test(segment)) {
              text = `详情 #${segment}`
            }
        }
        
        items.push({
          text,
          to: path
        })
      })
      
      return items
    })
    
    return {
      breadcrumbItems
    }
  }
}
</script>

<style scoped>
.breadcrumb {
  background-color: #f8f9fa;
  border-bottom: 1px solid #e9ecef;
  padding: 1rem 0;
}

.breadcrumb-list {
  display: flex;
  align-items: center;
  list-style: none;
  margin: 0;
  padding: 0;
  flex-wrap: wrap;
}

.breadcrumb-item {
  display: flex;
  align-items: center;
}

.breadcrumb-separator {
  margin: 0 0.5rem;
  color: #6c757d;
}

.breadcrumb-link {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  color: #3498db;
  text-decoration: none;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  transition: all 0.3s ease;
}

.breadcrumb-link:hover {
  background-color: rgba(52, 152, 219, 0.1);
  color: #2980b9;
}

.breadcrumb-text {
  color: #6c757d;
  padding: 0.25rem 0.5rem;
}

.breadcrumb-current .breadcrumb-text {
  color: #495057;
  font-weight: 500;
}

@media (max-width: 768px) {
  .breadcrumb-list {
    font-size: 0.9rem;
  }
  
  .breadcrumb-link,
  .breadcrumb-text {
    padding: 0.25rem;
  }
  
  .breadcrumb-separator {
    margin: 0 0.25rem;
  }
}
</style>