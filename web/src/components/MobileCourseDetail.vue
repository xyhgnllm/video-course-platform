<template>
  <div class="mobile-course-detail">
    <!-- 顶部导航栏 -->
    <div class="detail-header">
      <button class="back-btn" @click="goBack">
        <i class="icon-arrow-left"></i>
      </button>
      <h1 class="page-title">课程详情</h1>
      <button class="share-btn" @click="shareCourse">
        <i class="icon-share"></i>
      </button>
    </div>
    
    <!-- 课程封面和基本信息 -->
    <div class="course-hero">
      <div class="hero-background">
        <img 
          :src="course.cover || '/default-course-cover.jpg'" 
          :alt="course.title"
          class="hero-image"
        />
        <div class="hero-overlay"></div>
      </div>
      
      <div class="hero-content">
        <div class="course-badges">
          <span v-if="course.accessLevel" class="access-badge" :class="course.accessLevel">
            {{ getAccessLevelText(course.accessLevel) }}
          </span>
          <span v-if="course.isNew" class="new-badge">新课</span>
          <span v-if="course.isHot" class="hot-badge">热门</span>
        </div>
        
        <h1 class="course-title">{{ course.title }}</h1>
        <p class="course-subtitle">{{ course.subtitle }}</p>
        
        <div class="course-stats">
          <div class="stat-item">
            <i class="icon-user"></i>
            <span>{{ course.instructor }}</span>
          </div>
          <div class="stat-item">
            <i class="icon-eye"></i>
            <span>{{ formatNumber(course.viewCount) }}人学习</span>
          </div>
          <div class="stat-item">
            <i class="icon-star"></i>
            <span>{{ course.rating || '暂无评分' }}</span>
          </div>
        </div>
      </div>
      
      <!-- 播放按钮 -->
      <button class="hero-play-btn" @click="startWatching">
        <i class="icon-play"></i>
        <span>{{ getPlayButtonText() }}</span>
      </button>
    </div>
    
    <!-- 标签页导航 -->
    <div class="tab-navigation">
      <button 
        v-for="tab in tabs" 
        :key="tab.key"
        class="tab-btn"
        :class="{ active: activeTab === tab.key }"
        @click="activeTab = tab.key"
      >
        {{ tab.label }}
        <span v-if="tab.badge" class="tab-badge">{{ tab.badge }}</span>
      </button>
    </div>
    
    <!-- 标签页内容 -->
    <div class="tab-content">
      <!-- 课程介绍 -->
      <div v-if="activeTab === 'intro'" class="tab-panel">
        <div class="intro-section">
          <h3>课程介绍</h3>
          <div class="course-description" :class="{ expanded: showFullDescription }">
            <p>{{ course.description }}</p>
            <div v-if="course.detailDescription" v-html="course.detailDescription"></div>
          </div>
          <button 
            v-if="course.detailDescription && course.detailDescription.length > 200"
            class="expand-btn"
            @click="showFullDescription = !showFullDescription"
          >
            {{ showFullDescription ? '收起' : '展开' }}
            <i :class="showFullDescription ? 'icon-chevron-up' : 'icon-chevron-down'"></i>
          </button>
        </div>
        
        <div class="instructor-section">
          <h3>讲师介绍</h3>
          <div class="instructor-card">
            <div class="instructor-avatar">
              <img :src="course.instructorAvatar || '/default-avatar.png'" :alt="course.instructor" />
            </div>
            <div class="instructor-info">
              <h4>{{ course.instructor }}</h4>
              <p>{{ course.instructorTitle }}</p>
              <div class="instructor-stats">
                <span>{{ course.instructorCourseCount }}门课程</span>
                <span>{{ formatNumber(course.instructorStudentCount) }}名学员</span>
              </div>
            </div>
          </div>
          <p class="instructor-bio">{{ course.instructorBio }}</p>
        </div>
        
        <div class="tags-section">
          <h3>课程标签</h3>
          <div class="course-tags">
            <span v-for="tag in course.tags" :key="tag" class="course-tag">
              {{ tag }}
            </span>
          </div>
        </div>
      </div>
      
      <!-- 课程目录 -->
      <div v-if="activeTab === 'lessons'" class="tab-panel">
        <div class="lessons-header">
          <div class="lessons-info">
            <span>共{{ course.lessons?.length || 0 }}课时</span>
            <span>总时长{{ formatDuration(course.totalDuration) }}</span>
          </div>
          <button class="download-btn" @click="downloadForOffline">
            <i class="icon-download"></i>
            <span>离线下载</span>
          </button>
        </div>
        
        <div class="lessons-list">
          <div 
            v-for="(lesson, index) in course.lessons" 
            :key="lesson.id"
            class="lesson-item"
            :class="{ 
              'current': currentLessonId === lesson.id,
              'completed': lesson.isCompleted,
              'locked': !hasLessonAccess(lesson)
            }"
            @click="selectLesson(lesson)"
          >
            <div class="lesson-number">
              <span v-if="lesson.isCompleted" class="completed-icon">
                <i class="icon-check"></i>
              </span>
              <span v-else-if="!hasLessonAccess(lesson)" class="locked-icon">
                <i class="icon-lock"></i>
              </span>
              <span v-else>{{ index + 1 }}</span>
            </div>
            
            <div class="lesson-content">
              <h4 class="lesson-title">{{ lesson.title }}</h4>
              <div class="lesson-meta">
                <span class="lesson-duration">{{ formatDuration(lesson.duration) }}</span>
                <span v-if="lesson.isFree" c