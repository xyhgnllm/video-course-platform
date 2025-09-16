import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

// 导入页面组件
const Login = () => import('@/views/Login.vue')
const Layout = () => import('@/layout/index.vue')
const Dashboard = () => import('@/views/statistics/Dashboard.vue')
const UserList = () => import('@/views/user/UserList.vue')
const UserGroups = () => import('@/views/user/UserGroups.vue')
const UserTags = () => import('@/views/user/UserTags.vue')
const CategoryList = () => import('@/views/content/CategoryList.vue')
const CourseList = () => import('@/views/content/CourseList.vue')
const LessonList = () => import('@/views/content/LessonList.vue')
const PermissionConfig = () => import('@/views/permission/PermissionConfig.vue')
const SystemLogs = () => import('@/views/logs/LogManagement.vue')
const SystemSettings = () => import('@/views/system/SystemSettings.vue')

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { 
      title: '登录',
      requiresAuth: false 
    }
  },
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    meta: { requiresAuth: true },
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: Dashboard,
        meta: { 
          title: '仪表盘',
          icon: 'Dashboard'
        }
      }
    ]
  },
  {
    path: '/user',
    component: Layout,
    redirect: '/user/list',
    meta: { 
      title: '用户管理',
      icon: 'User',
      requiresAuth: true 
    },
    children: [
      {
        path: 'list',
        name: 'UserList',
        component: UserList,
        meta: { 
          title: '用户列表',
          icon: 'UserFilled'
        }
      },
      {
        path: 'groups',
        name: 'UserGroups',
        component: UserGroups,
        meta: { 
          title: '用户分组',
          icon: 'Users'
        }
      },
      {
        path: 'tags',
        name: 'UserTags',
        component: UserTags,
        meta: { 
          title: '用户标签',
          icon: 'PriceTag'
        }
      }
    ]
  },
  {
    path: '/content',
    component: Layout,
    redirect: '/content/categories',
    meta: { 
      title: '内容管理',
      icon: 'Document',
      requiresAuth: true 
    },
    children: [
      {
        path: 'categories',
        name: 'CategoryList',
        component: CategoryList,
        meta: { 
          title: '分类管理',
          icon: 'FolderOpened'
        }
      },
      {
        path: 'courses',
        name: 'CourseList',
        component: CourseList,
        meta: { 
          title: '课程管理',
          icon: 'Reading'
        }
      },
      {
        path: 'lessons',
        name: 'LessonList',
        component: LessonList,
        meta: { 
          title: '课时管理',
          icon: 'VideoPlay'
        }
      }
    ]
  },
  {
    path: '/permission',
    component: Layout,
    redirect: '/permission/config',
    meta: { 
      title: '权限管理',
      icon: 'Lock',
      requiresAuth: true 
    },
    children: [
      {
        path: 'config',
        name: 'PermissionConfig',
        component: PermissionConfig,
        meta: { 
          title: '权限配置',
          icon: 'Key'
        }
      }
    ]
  },
  {
    path: '/system',
    component: Layout,
    redirect: '/system/logs',
    meta: { 
      title: '系统管理',
      icon: 'Setting',
      requiresAuth: true 
    },
    children: [
      {
        path: 'logs',
        name: 'SystemLogs',
        component: SystemLogs,
        meta: { 
          title: '系统日志',
          icon: 'Document'
        }
      },
      {
        path: 'settings',
        name: 'SystemSettings',
        component: SystemSettings,
        meta: { 
          title: '系统设置',
          icon: 'Tools'
        }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory('/admin/'),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  
  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - 视频课程平台管理系统`
  }
  
  // 检查是否需要认证
  if (to.meta.requiresAuth !== false) {
    if (!authStore.isAuthenticated) {
      next('/login')
      return
    }
  }
  
  // 如果已登录且访问登录页，重定向到首页
  if (to.path === '/login' && authStore.isAuthenticated) {
    next('/')
    return
  }
  
  next()
})

export default router