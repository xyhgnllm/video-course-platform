<template>
  <div class="my-courses">
    <Breadcrumb :items="breadcrumbItems" />
    
    <div class="container">
      <div class="page-header">
        <h1>我的课程</h1>
        <p>管理您正在学习和已完成的课程</p>
      </div>
      
      <div class="course-tabs">
        <button 
          class="tab-btn" 
          :class="{ active: activeTab === 'learning' }"
          @click="activeTab = 'learning'"
        >
          正在学习 ({{ learningCourses.length }})
        </button>
        <button 
          class="tab-btn" 
          :class="{ active: activeTab === 'completed' }"
          @click="activeTab = 'completed'"
        >
          已完成 ({{ completedCourses.length }})
        </button>
        <button 
          class="tab-btn" 
          :class="{ active: activeTab === 'all' }"
          @click="activeTab = 'all'"
        >
          全部课程 ({{ allCourses.length }})
        </button>
      </div>
      
      <div v-if="loading" class="loading-container">
        <Loading text="加载中..." />
      </div>
      
      <div v-else-if="currentCourses.length === 0" class="no-courses">
        <div class="no-courses-icon">
          <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
            <path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"></path>
            <path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"></path>
          </svg>
        </div>
        <h3>{{ getEmptyMessage() }}</h3>
        <p>{{ getEmptyDescription() }}</p>
        <router-link to="/courses" class="btn btn-primary">浏览课程</router-link>
      </div>
      
      <div v-else class="courses-grid">
        <CourseCard 
          v-for="courseData in currentCourses" 
          :key="courseData.course.id" 
          :course="courseData.course"
          :show-progress="true"
          :progress="courseData.progress"
          :show-quick-actions="true"
          @favorite-toggle="handleFavoriteToggle"
          @add-to-playlist="handleAddToPlaylist"
        />
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import Breadcrumb from '../../components/Breadcrumb.vue'
import Loading from '../../components/Loading.vue'
import CourseCard from '../../components/CourseCard.vue'
import api from '../../api/client'

export default {
  name: 'MyCourses',
  components: {
    Breadcrumb,
    Loading,
    CourseCard
  },
  setup() {
    const allCourses = ref([])
    const loading = ref(true)
    const activeTab = ref('learning')
    
    const breadcrumbItems = computed(() => [
      { text: '我的课程', to: null }
    ])
    
    const learningCourses = computed(() => {
      return allCourses.value.filter(courseData => 
        courseData.progress && courseData.progress.percentage > 0 && courseData.progress.percentage < 100
      )
    })
    
    const completedCourses = computed(() => {
      return allCourses.value.filter(courseData => 
        courseData.progress && courseData.progress.percentage >= 100
      )
    })
    
    const currentCourses = computed(() => {
      switch (activeTab.value) {
        case 'learning':
          return learningCourses.value
        case 'completed':
          return completedCourses.value
        case 'all':
        default:
          return allCourses.value
      }
    })
    
    const fetchMyCourses = async () => {
      loading.value = true
      
      try {
        // Mock data for now - replace with actual API call
        const response = await api.get('/user/courses')
        
        // Transform the data to include progress information
        allCourses.value = (response.data.courses || []).map(course => ({
          course: course,
          progress: {
            percentage: Math.random() * 100, // Mock progress
            lastWatched: new Date(),
            currentLesson: Math.floor(Math.random() * 10) + 1
          }
        }))
        
      } catch (error) {
        console.error('Failed to fetch my courses:', error)
        
        // Mock data for demonstration
        allCourses.value = [
          {
            course: {
              id: 1,
              title: 'Vue.js 完整教程',
              description: '从零开始学习 Vue.js 框架',
              instructor: '张老师',
              cover_url: '/placeholder-course.jpg',
              total_duration: 7200,
              lesson_count: 24,
              is_free: false,
              tags: ['Vue.js', '前端', 'JavaScript']
            },
            progress: {
              percentage: 65,
              lastWatched: new Date('2024-01-15'),
              currentLesson: 16
            }
          },
          {
            course: {
              id: 2,
              title: 'React 实战项目',
              description: '通过实际项目学习 React',
              instructor: '李老师',
              cover_url: '/placeholder-course.jpg',
              total_duration: 9600,
              lesson_count: 32,
              is_free: true,
              tags: ['React', '前端', 'JavaScript']
            },
            progress: {
              percentage: 100,
              lastWatched: new Date('2024-01-10'),
              currentLesson: 32
            }
          },
          {
            course: {
              id: 3,
              title: 'Node.js 后端开发',
              description: '学习 Node.js 后端开发技术',
              instructor: '王老师',
              cover_url: '/placeholder-course.jpg',
              total_duration: 8400,
              lesson_count: 28,
              is_free: false,
              tags: ['Node.js', '后端', 'JavaScript']
            },
            progress: {
              percentage: 25,
              lastWatched: new Date('2024-01-12'),
              currentLesson: 7
            }
          }
        ]
      } finally {
        loading.value = false
      }
    }
    
    const getEmptyMessage = () => {
      switch (activeTab.value) {
        case 'learning':
          return '暂无正在学习的课程'
        case 'completed':
          return '暂无已完成的课程'
        case 'all':
        default:
          return '您还没有报名任何课程'
      }
    }
    
    const getEmptyDescription = () => {
      switch (activeTab.value) {
        case 'learning':
          return '开始学习一门新课程，在这里查看您的学习进度'
        case 'completed':
          return '完成课程学习后，它们会出现在这里'
        case 'all':
        default:
          return '浏览我们的课程库，找到适合您的课程开始学习'
      }
    }
    
    const handleFavoriteToggle = async (data) => {
      try {
        if (data.isFavorite) {
          await api.post(`/courses/${data.courseId}/favorite`)
        } else {
          await api.delete(`/courses/${data.courseId}/favorite`)
        }
      } catch (error) {
        console.error('Failed to toggle favorite:', error)
      }
    }
    
    const handleAddToPlaylist = (courseId) => {
      // TODO: Implement add to playlist functionality
      console.log('Add to playlist:', courseId)
    }
    
    onMounted(() => {
      fetchMyCourses()
    })
    
    return {
      allCourses,
      loading,
      activeTab,
      breadcrumbItems,
      learningCourses,
      completedCourses,
      currentCourses,
      getEmptyMessage,
      getEmptyDescription,
      handleFavoriteToggle,
      handleAddToPlaylist
    }
  }
}
</script>

<style scoped>
.my-courses {
  min-height: 100vh;
}

.page-header {
  margin-bottom: 2rem;
}

.page-header h1 {
  font-size: 2.5rem;
  margin-bottom: 0.5rem;
}

.page-header p {
  color: #666;
  font-size: 1.1rem;
}

.course-tabs {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 2rem;
  border-bottom: 2px solid #f1f3f4;
}

.tab-btn {
  padding: 1rem 1.5rem;
  background: none;
  border: none;
  cursor: pointer;
  font-size: 1rem;
  font-weight: 500;
  color: #666;
  border-bottom: 2px solid transparent;
  transition: all 0.3s ease;
}

.tab-btn:hover {
  color: #3498db;
}

.tab-btn.active {
  color: #3498db;
  border-bottom-color: #3498db;
}

.loading-container {
  text-align: center;
  padding: 4rem 0;
}

.no-courses {
  text-align: center;
  padding: 4rem 2rem;
}

.no-courses-icon {
  color: #ccc;
  margin-bottom: 1rem;
}

.no-courses h3 {
  color: #666;
  margin-bottom: 0.5rem;
}

.no-courses p {
  color: #999;
  margin-bottom: 2rem;
}

.courses-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1.5rem;
}

@media (max-width: 768px) {
  .page-header h1 {
    font-size: 2rem;
  }
  
  .course-tabs {
    flex-direction: column;
    gap: 0;
  }
  
  .tab-btn {
    text-align: left;
    border-bottom: 1px solid #eee;
  }
  
  .courses-grid {
    grid-template-columns: 1fr;
  }
}
</style>