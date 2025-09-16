<template>
  <div class="home">
    <!-- Hero Section -->
    <section class="hero">
      <div class="hero-background">
        <div class="hero-overlay"></div>
      </div>
      <div class="container">
        <div class="hero-content">
          <h1 class="hero-title">
            <span class="highlight">发现</span>优质课程
            <br>
            <span class="highlight">提升</span>专业技能
          </h1>
          <p class="hero-subtitle">
            汇聚行业专家，打造精品课程，助力您的职业发展
          </p>
          <div class="hero-actions">
            <router-link to="/courses" class="btn btn-primary btn-large">
              <span class="btn-icon">🚀</span>
              开始学习
            </router-link>
            <router-link v-if="!isAuthenticated" to="/register" class="btn btn-outline btn-large">
              免费注册
            </router-link>
          </div>
          <div class="hero-stats">
            <div class="stat-item">
              <span class="stat-number">{{ stats.totalCourses }}+</span>
              <span class="stat-label">精品课程</span>
            </div>
            <div class="stat-item">
              <span class="stat-number">{{ stats.totalStudents }}+</span>
              <span class="stat-label">学员</span>
            </div>
            <div class="stat-item">
              <span class="stat-number">{{ stats.totalInstructors }}+</span>
              <span class="stat-label">讲师</span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <div class="container">
      <!-- Categories Section -->
      <section class="categories-section">
        <div class="section-header">
          <h2 class="section-title">热门分类</h2>
          <p class="section-subtitle">选择您感兴趣的领域开始学习</p>
        </div>
        <div class="categories-grid">
          <router-link 
            v-for="category in popularCategories" 
            :key="category.id"
            :to="`/categories/${category.id}`"
            class="category-card"
          >
            <div class="category-icon">{{ category.icon }}</div>
            <h3 class="category-name">{{ category.name }}</h3>
            <p class="category-description">{{ category.description }}</p>
            <span class="category-count">{{ category.courseCount }} 门课程</span>
          </router-link>
        </div>
        <div class="section-footer">
          <router-link to="/categories" class="btn btn-outline">查看全部分类</router-link>
        </div>
      </section>

      <!-- Featured Courses Section -->
      <section class="featured-courses">
        <div class="section-header">
          <h2 class="section-title">精选课程</h2>
          <p class="section-subtitle">由专业讲师精心制作的优质内容</p>
        </div>
        <div v-if="loading" class="loading-state">
          <div class="loading-spinner"></div>
          <p>正在加载课程...</p>
        </div>
        <div v-else class="courses-grid">
          <div v-for="course in featuredCourses" :key="course.id" class="course-card">
            <div class="course-image">
              <img :src="course.cover_url || '/placeholder-course.jpg'" :alt="course.title" />
              <div class="course-badge" v-if="course.is_free">免费</div>
              <div class="course-level">{{ getLevelLabel(course.min_role) }}</div>
            </div>
            <div class="course-content">
              <div class="course-category">{{ course.category_name }}</div>
              <h3 class="course-title">{{ course.title }}</h3>
              <p class="course-description">{{ truncateText(course.description, 80) }}</p>
              <div class="course-instructor">
                <div class="instructor-avatar">
                  {{ course.instructor.charAt(0).toUpperCase() }}
                </div>
                <span class="instructor-name">{{ course.instructor }}</span>
              </div>
              <div class="course-meta">
                <div class="meta-item">
                  <span class="meta-icon">📚</span>
                  <span>{{ course.lesson_count }} 课时</span>
                </div>
                <div class="meta-item">
                  <span class="meta-icon">⏱️</span>
                  <span>{{ formatDuration(course.total_duration) }}</span>
                </div>
                <div class="meta-item">
                  <span class="meta-icon">👥</span>
                  <span>{{ course.view_count }} 人学习</span>
                </div>
              </div>
              <div class="course-footer">
                <router-link :to="`/courses/${course.id}`" class="btn btn-primary btn-block">
                  立即学习
                </router-link>
              </div>
            </div>
          </div>
        </div>
        <div class="section-footer">
          <router-link to="/courses" class="btn btn-outline">查看更多课程</router-link>
        </div>
      </section>

      <!-- Features Section -->
      <section class="features-section">
        <div class="section-header">
          <h2 class="section-title">为什么选择我们</h2>
          <p class="section-subtitle">专业的在线教育平台，为您提供最佳学习体验</p>
        </div>
        <div class="features-grid">
          <div class="feature-card">
            <div class="feature-icon">🎯</div>
            <h3 class="feature-title">精准学习</h3>
            <p class="feature-description">根据您的需求和水平，推荐最适合的课程内容</p>
          </div>
          <div class="feature-card">
            <div class="feature-icon">👨‍🏫</div>
            <h3 class="feature-title">专业讲师</h3>
            <p class="feature-description">行业专家亲自授课，分享实战经验和最新技术</p>
          </div>
          <div class="feature-card">
            <div class="feature-icon">📱</div>
            <h3 class="feature-title">随时随地</h3>
            <p class="feature-description">支持多设备学习，随时随地掌握新技能</p>
          </div>
          <div class="feature-card">
            <div class="feature-icon">🤖</div>
            <h3 class="feature-title">AI 助手</h3>
            <p class="feature-description">智能学习助手，为您答疑解惑，提升学习效率</p>
          </div>
        </div>
      </section>

      <!-- CTA Section -->
      <section class="cta-section" v-if="!isAuthenticated">
        <div class="cta-content">
          <h2 class="cta-title">准备开始您的学习之旅？</h2>
          <p class="cta-subtitle">立即注册，解锁更多精彩内容</p>
          <div class="cta-actions">
            <router-link to="/register" class="btn btn-primary btn-large">
              免费注册
            </router-link>
            <router-link to="/login" class="btn btn-outline btn-large">
              已有账号？登录
            </router-link>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '../stores/auth'
import api from '../api/client'

export default {
  name: 'Home',
  setup() {
    const authStore = useAuthStore()
    const featuredCourses = ref([])
    const popularCategories = ref([])
    const loading = ref(true)
    const stats = ref({
      totalCourses: 0,
      totalStudents: 0,
      totalInstructors: 0
    })
    
    const isAuthenticated = computed(() => authStore.isAuthenticated)
    
    const fetchFeaturedCourses = async () => {
      try {
        const response = await api.get('/courses', {
          params: { page_size: 6, order_by: 'view_count', order: 'DESC' }
        })
        featuredCourses.value = response.data.data || response.data.courses || []
      } catch (error) {
        console.error('Failed to fetch courses:', error)
        featuredCourses.value = []
      }
    }
    
    const fetchPopularCategories = async () => {
      try {
        const response = await api.get('/categories')
        const categories = response.data.data || response.data.categories || []
        
        // 添加图标和课程数量（模拟数据）
        popularCategories.value = categories.slice(0, 6).map((category, index) => ({
          ...category,
          icon: ['💻', '🎨', '📊', '🌐', '📱', '🔧'][index] || '📚',
          courseCount: Math.floor(Math.random() * 50) + 10
        }))
      } catch (error) {
        console.error('Failed to fetch categories:', error)
        popularCategories.value = []
      }
    }
    
    const fetchStats = async () => {
      try {
        // 模拟统计数据，实际应该从API获取
        stats.value = {
          totalCourses: 150,
          totalStudents: 2800,
          totalInstructors: 45
        }
      } catch (error) {
        console.error('Failed to fetch stats:', error)
      }
    }
    
    const formatDuration = (seconds) => {
      if (!seconds) return '0分钟'
      const hours = Math.floor(seconds / 3600)
      const minutes = Math.floor((seconds % 3600) / 60)
      
      if (hours > 0) {
        return `${hours}小时${minutes}分钟`
      }
      return `${minutes}分钟`
    }
    
    const getLevelLabel = (minRole) => {
      const levels = {
        'guest': '入门',
        'registered': '基础',
        'vip': '进阶',
        'private_tutor': '高级'
      }
      return levels[minRole] || '基础'
    }
    
    const truncateText = (text, maxLength) => {
      if (!text) return ''
      if (text.length <= maxLength) return text
      return text.substring(0, maxLength) + '...'
    }
    
    const loadData = async () => {
      loading.value = true
      try {
        await Promise.all([
          fetchFeaturedCourses(),
          fetchPopularCategories(),
          fetchStats()
        ])
      } finally {
        loading.value = false
      }
    }
    
    onMounted(() => {
      loadData()
    })
    
    return {
      isAuthenticated,
      featuredCourses,
      popularCategories,
      loading,
      stats,
      formatDuration,
      getLevelLabel,
      truncateText
    }
  }
}
</script>

<style scoped>
.home {
  overflow-x: hidden;
}

/* Hero Section */
.hero {
  position: relative;
  min-height: 80vh;
  display: flex;
  align-items: center;
  color: white;
  text-align: center;
}

.hero-background {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  z-index: -2;
}

.hero-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.3);
  z-index: -1;
}

.hero-content {
  position: relative;
  z-index: 1;
}

.hero-title {
  font-size: 3.5rem;
  font-weight: 700;
  margin-bottom: 1.5rem;
  line-height: 1.2;
}

.highlight {
  color: #f39c12;
  text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.3);
}

.hero-subtitle {
  font-size: 1.25rem;
  margin-bottom: 2.5rem;
  opacity: 0.9;
  max-width: 600px;
  margin-left: auto;
  margin-right: auto;
}

.hero-actions {
  display: flex;
  gap: 1.5rem;
  justify-content: center;
  margin-bottom: 3rem;
}

.hero-stats {
  display: flex;
  justify-content: center;
  gap: 3rem;
  margin-top: 2rem;
}

.stat-item {
  text-align: center;
}

.stat-number {
  display: block;
  font-size: 2.5rem;
  font-weight: 700;
  color: #f39c12;
}

.stat-label {
  display: block;
  font-size: 0.9rem;
  opacity: 0.8;
  margin-top: 0.5rem;
}

/* Section Styles */
.section-header {
  text-align: center;
  margin-bottom: 3rem;
}

.section-title {
  font-size: 2.5rem;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 1rem;
}

.section-subtitle {
  font-size: 1.1rem;
  color: #7f8c8d;
  max-width: 600px;
  margin: 0 auto;
}

.section-footer {
  text-align: center;
  margin-top: 3rem;
}

/* Categories Section */
.categories-section {
  padding: 5rem 0;
  background: #f8f9fa;
}

.categories-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 2rem;
  margin-bottom: 2rem;
}

.category-card {
  background: white;
  padding: 2rem;
  border-radius: 16px;
  text-align: center;
  text-decoration: none;
  color: inherit;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  border: 2px solid transparent;
}

.category-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
  border-color: #667eea;
}

.category-icon {
  font-size: 3rem;
  margin-bottom: 1rem;
}

.category-name {
  font-size: 1.25rem;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 0.5rem;
}

.category-description {
  color: #7f8c8d;
  margin-bottom: 1rem;
  line-height: 1.5;
}

.category-count {
  color: #667eea;
  font-weight: 600;
  font-size: 0.9rem;
}

/* Featured Courses Section */
.featured-courses {
  padding: 5rem 0;
}

.loading-state {
  text-align: center;
  padding: 3rem;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #667eea;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 1rem;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.courses-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
  gap: 2rem;
}

.course-card {
  background: white;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
}

.course-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
}

.course-image {
  position: relative;
  height: 200px;
  overflow: hidden;
}

.course-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.course-card:hover .course-image img {
  transform: scale(1.05);
}

.course-badge {
  position: absolute;
  top: 1rem;
  left: 1rem;
  background: #27ae60;
  color: white;
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.8rem;
  font-weight: 600;
}

.course-level {
  position: absolute;
  top: 1rem;
  right: 1rem;
  background: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.8rem;
}

.course-content {
  padding: 1.5rem;
}

.course-category {
  color: #667eea;
  font-size: 0.8rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 0.5rem;
}

.course-title {
  font-size: 1.25rem;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 0.75rem;
  line-height: 1.3;
}

.course-description {
  color: #7f8c8d;
  line-height: 1.5;
  margin-bottom: 1rem;
}

.course-instructor {
  display: flex;
  align-items: center;
  margin-bottom: 1rem;
}

.instructor-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: #667eea;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 0.9rem;
  margin-right: 0.75rem;
}

.instructor-name {
  color: #2c3e50;
  font-weight: 500;
}

.course-meta {
  display: flex;
  justify-content: space-between;
  margin-bottom: 1.5rem;
  padding-top: 1rem;
  border-top: 1px solid #ecf0f1;
}

.meta-item {
  display: flex;
  align-items: center;
  font-size: 0.85rem;
  color: #7f8c8d;
}

.meta-icon {
  margin-right: 0.25rem;
}

/* Features Section */
.features-section {
  padding: 5rem 0;
  background: #f8f9fa;
}

.features-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 2rem;
}

.feature-card {
  background: white;
  padding: 2rem;
  border-radius: 16px;
  text-align: center;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.feature-icon {
  font-size: 3rem;
  margin-bottom: 1rem;
}

.feature-title {
  font-size: 1.25rem;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 1rem;
}

.feature-description {
  color: #7f8c8d;
  line-height: 1.6;
}

/* CTA Section */
.cta-section {
  padding: 5rem 0;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  text-align: center;
}

.cta-title {
  font-size: 2.5rem;
  font-weight: 700;
  margin-bottom: 1rem;
}

.cta-subtitle {
  font-size: 1.1rem;
  margin-bottom: 2rem;
  opacity: 0.9;
}

.cta-actions {
  display: flex;
  gap: 1rem;
  justify-content: center;
}

/* Button Styles */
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

.btn-large {
  padding: 1rem 2rem;
  font-size: 1rem;
}

.btn-block {
  width: 100%;
}

.btn-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(102, 126, 234, 0.3);
}

.btn-secondary {
  background: #95a5a6;
  color: white;
}

.btn-outline {
  background: transparent;
  border: 2px solid currentColor;
  color: #667eea;
}

.btn-outline:hover {
  background: #667eea;
  color: white;
}

.cta-section .btn-outline {
  color: white;
  border-color: white;
}

.cta-section .btn-outline:hover {
  background: white;
  color: #667eea;
}

.btn-icon {
  margin-right: 0.5rem;
}

/* Responsive Design */
@media (max-width: 768px) {
  .hero-title {
    font-size: 2.5rem;
  }
  
  .hero-actions {
    flex-direction: column;
    align-items: center;
  }
  
  .hero-stats {
    flex-direction: column;
    gap: 1.5rem;
  }
  
  .section-title {
    font-size: 2rem;
  }
  
  .categories-grid,
  .courses-grid {
    grid-template-columns: 1fr;
  }
  
  .course-meta {
    flex-direction: column;
    gap: 0.5rem;
  }
  
  .cta-actions {
    flex-direction: column;
    align-items: center;
  }
  
  .cta-title {
    font-size: 2rem;
  }
}

@media (max-width: 480px) {
  .hero {
    min-height: 60vh;
  }
  
  .hero-title {
    font-size: 2rem;
  }
  
  .categories-section,
  .featured-courses,
  .features-section,
  .cta-section {
    padding: 3rem 0;
  }
}
</style>