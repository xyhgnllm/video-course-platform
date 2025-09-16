<template>
  <footer class="footer">
    <div class="footer-container">
      <div class="footer-content">
        <div class="footer-section">
          <h3>视频课程平台</h3>
          <p>提供优质的在线教育服务，帮助学习者提升专业技能。</p>
          <div class="social-links">
            <a href="#" class="social-link" aria-label="微信">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
                <path d="M8.691 2.188C3.891 2.188 0 5.476 0 9.53c0 2.212 1.17 4.203 3.002 5.55a.59.59 0 0 1 .213.665l-.39 1.48c-.019.07-.048.141-.048.213 0 .163.13.295.29.295a.326.326 0 0 0 .167-.054l1.903-1.114a.864.864 0 0 1 .717-.098 10.16 10.16 0 0 0 2.837.403c.276 0 .543-.027.811-.05-.857-2.578.157-4.972 1.932-6.446 1.703-1.415 3.882-1.98 5.853-1.838-.576-3.583-4.196-6.348-8.596-6.348zM5.785 5.991c.642 0 1.162.529 1.162 1.18 0 .659-.52 1.188-1.162 1.188-.642 0-1.162-.529-1.162-1.188 0-.651.52-1.18 1.162-1.18zm5.813 0c.642 0 1.162.529 1.162 1.18 0 .659-.52 1.188-1.162 1.188-.642 0-1.162-.529-1.162-1.188 0-.651.52-1.18 1.162-1.18z"/>
              </svg>
            </a>
            <a href="#" class="social-link" aria-label="微博">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
                <path d="M9.31 21.738c5.764 0 10.434-4.67 10.434-10.434 0-5.765-4.67-10.435-10.434-10.435C3.546.869-1.124 5.539-1.124 11.304c0 5.764 4.67 10.434 10.434 10.434z"/>
              </svg>
            </a>
          </div>
        </div>
        
        <div class="footer-section">
          <h4>课程分类</h4>
          <ul class="footer-links">
            <li><router-link to="/courses?category=programming">编程开发</router-link></li>
            <li><router-link to="/courses?category=design">设计创意</router-link></li>
            <li><router-link to="/courses?category=business">商业管理</router-link></li>
            <li><router-link to="/courses?category=language">语言学习</router-link></li>
          </ul>
        </div>
        
        <div class="footer-section">
          <h4>帮助支持</h4>
          <ul class="footer-links">
            <li><a href="/help">帮助中心</a></li>
            <li><a href="/contact">联系我们</a></li>
            <li><a href="/feedback">意见反馈</a></li>
            <li><a href="/faq">常见问题</a></li>
          </ul>
        </div>
        
        <div class="footer-section">
          <h4>关于我们</h4>
          <ul class="footer-links">
            <li><a href="/about">公司介绍</a></li>
            <li><a href="/careers">招聘信息</a></li>
            <li><a href="/privacy">隐私政策</a></li>
            <li><a href="/terms">服务条款</a></li>
          </ul>
        </div>
      </div>
      
      <div class="footer-bottom">
        <div class="footer-copyright">
          <p>&copy; {{ currentYear }} 视频课程平台. 保留所有权利.</p>
        </div>
        <div class="footer-info">
          <span>ICP备案号：京ICP备12345678号</span>
          <span>|</span>
          <span>京公网安备 11010802012345号</span>
        </div>
      </div>
    </div>
  </footer>
</template>

<script>
import { computed } from 'vue'

export default {
  name: 'Footer',
  setup() {
    const currentYear = computed(() => new Date().getFullYear())
    
    return {
      currentYear
    }
  }
}
</script>

<style scoped>
.footer {
  background-color: #34495e;
  color: white;
  padding: 3rem 0 1rem;
  margin-top: auto;
}

.footer-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 1rem;
}

.footer-content {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 2rem;
  margin-bottom: 2rem;
}

.footer-section h3 {
  font-size: 1.5rem;
  margin-bottom: 1rem;
  color: #3498db;
}

.footer-section h4 {
  font-size: 1.1rem;
  margin-bottom: 1rem;
  color: #ecf0f1;
}

.footer-section p {
  color: #bdc3c7;
  line-height: 1.6;
  margin-bottom: 1rem;
}

.social-links {
  display: flex;
  gap: 1rem;
}

.social-link {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  background-color: rgba(255, 255, 255, 0.1);
  border-radius: 50%;
  color: white;
  text-decoration: none;
  transition: all 0.3s ease;
}

.social-link:hover {
  background-color: #3498db;
  transform: translateY(-2px);
}

.footer-links {
  list-style: none;
}

.footer-links li {
  margin-bottom: 0.5rem;
}

.footer-links a {
  color: #bdc3c7;
  text-decoration: none;
  transition: color 0.3s ease;
}

.footer-links a:hover {
  color: #3498db;
}

.footer-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-top: 2rem;
  border-top: 1px solid #4a5f7a;
  flex-wrap: wrap;
  gap: 1rem;
}

.footer-copyright {
  color: #bdc3c7;
}

.footer-info {
  display: flex;
  gap: 1rem;
  color: #95a5a6;
  font-size: 0.9rem;
}

@media (max-width: 768px) {
  .footer-content {
    grid-template-columns: 1fr;
    gap: 1.5rem;
  }
  
  .footer-bottom {
    flex-direction: column;
    text-align: center;
  }
  
  .footer-info {
    flex-direction: column;
    gap: 0.5rem;
  }
}
</style>