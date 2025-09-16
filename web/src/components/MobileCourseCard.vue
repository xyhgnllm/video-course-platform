<template>
  <div class="mobile-course-card" @click="$emit('click', course)">
    <div class="card-image">
      <img :src="course.thumbnail" :alt="course.title" />
      <div class="duration-badge">{{ formatDuration(course.duration) }}</div>
      <div v-if="course.progress" class="progress-overlay">
        <div class="progress-bar" :style="{ width: course.progress + '%' }"></div>
      </div>
    </div>
    
    <div class="card-content">
      <h3 class="course-title">{{ course.title }}</h3>
      <p class="course-instructor">{{ course.instructor.name }}</p>
      
      <div class="course-meta">
        <div class="rating">
          <i class="icon-star"></i>
          <span>{{ course.rating }}</span>
          <span class="rating-count">({{ course.ratingCount }})</span>
        </div>
        <div class="student-count">
          <i class="icon-users"></i>
          <span>{{ formatStudentCount(course.studentCount) }}</span>
        </div>
      </div>
      
      <div class="course-footer">
        <div class="price">
          <span v-if="course.originalPrice && course.originalPrice !== course.price" class="original-price">
            ¥{{ course.originalPrice }}
          </span>
          <span class="current-price">¥{{ course.price }}</span>
        </div>
        
        <div class="course-actions">
          <button 
            v-if="course.isEnrolled" 
            class="action-btn continue-btn"
            @click.stop="$emit('continue', course)"
          >
            继续学习
          </button>
          <button 
            v-else 
            class="action-btn enroll-btn"
            @click.stop="$emit('enroll', course)"
          >
            立即报名
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'MobileCourseCard',
  props: {
    course: {
      type: Object,
      required: true
    }
  },
  emits: ['click', 'continue', 'enroll'],
  methods: {
    formatDuration(minutes) {
      const hours = Math.floor(minutes / 60)
      const mins = minutes % 60
      if (hours > 0) {
        return `${hours}h ${mins}m`
      }
      return `${mins}m`
    },
    
    formatStudentCount(count) {
      if (count >= 10000) {
        return `${(count / 10000).toFixed(1)}万`
      }
      if (count >= 1000) {
        return `${(count / 1000).toFixed(1)}k`
      }
      return count.toString()
    }
  }
}
</script>

<style scoped>
.mobile-course-card {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  margin-bottom: 16px;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.mobile-course-card:active {
  transform: scale(0.98);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.15);
}

.card-image {
  position: relative;
  width: 100%;
  height: 180px;
  overflow: hidden;
}

.card-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.duration-badge {
  position: absolute;
  bottom: 8px;
  right: 8px;
  background: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.progress-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: rgba(0, 0, 0, 0.3);
}

.progress-bar {
  height: 100%;
  background: #007bff;
  transition: width 0.3s ease;
}

.card-content {
  padding: 16px;
}

.course-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.course-instructor {
  font-size: 14px;
  color: #666;
  margin: 0 0 12px 0;
}

.course-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.rating {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
}

.rating .icon-star {
  color: #ffc107;
  font-size: 16px;
}

.rating-count {
  color: #666;
  font-size: 12px;
}

.student-count {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
  color: #666;
}

.course-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.price {
  display: flex;
  align-items: center;
  gap: 8px;
}

.original-price {
  font-size: 14px;
  color: #999;
  text-decoration: line-through;
}

.current-price {
  font-size: 18px;
  font-weight: 600;
  color: #e74c3c;
}

.course-actions {
  display: flex;
  gap: 8px;
}

.action-btn {
  padding: 8px 16px;
  border: none;
  border-radius: 20px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
  min-width: 80px;
}

.continue-btn {
  background: #28a745;
  color: white;
}

.continue-btn:active {
  background: #218838;
}

.enroll-btn {
  background: #007bff;
  color: white;
}

.enroll-btn:active {
  background: #0056b3;
}

/* 小屏幕优化 */
@media (max-width: 360px) {
  .card-content {
    padding: 12px;
  }
  
  .course-title {
    font-size: 15px;
  }
  
  .course-instructor {
    font-size: 13px;
  }
  
  .action-btn {
    padding: 6px 12px;
    font-size: 13px;
    min-width: 70px;
  }
}
</style>