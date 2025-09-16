<template>
  <div id="app">
    <Layout>
      <router-view />
    </Layout>
    
    <!-- AI助手组件 -->
    <AIAssistant 
      :context="aiContext"
      :auto-start="false"
    />
  </div>
</template>

<script>
import Layout from './components/Layout.vue'
import AIAssistant from './components/AIAssistant.vue'

export default {
  name: 'App',
  components: {
    Layout,
    AIAssistant
  },
  data() {
    return {
      aiContext: {
        pageType: 'general',
        courseId: null,
        lessonId: null,
        userRole: 'student'
      }
    }
  },
  watch: {
    '$route'(to) {
      this.updateAIContext(to)
    }
  },
  mounted() {
    this.updateAIContext(this.$route)
  },
  methods: {
    updateAIContext(route) {
      // 根据当前路由更新AI助手上下文
      const context = {
        pageType: 'general',
        courseId: null,
        lessonId: null,
        userRole: 'student'
      }

      // 根据路由名称设置页面类型和相关ID
      if (route.name === 'CourseDetail') {
        context.pageType = 'course'
        context.courseId = parseInt(route.params.id)
      } else if (route.name === 'LessonDetail') {
        context.pageType = 'lesson'
        context.courseId = parseInt(route.params.courseId)
        context.lessonId = parseInt(route.params.id)
      } else if (route.name === 'Dashboard') {
        context.pageType = 'dashboard'
      } else if (route.name === 'Home') {
        context.pageType = 'home'
      } else if (route.name === 'CategoryList' || route.name === 'CategoryDetail') {
        context.pageType = 'category'
      }

      this.aiContext = context
    }
  }
}
</script>

<style>
#app {
  min-height: 100vh;
}
</style>