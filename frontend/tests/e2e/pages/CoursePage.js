import { expect } from '@playwright/test';
import { 
  waitAndClick, 
  waitAndFill, 
  waitForPageLoad, 
  waitForVideoLoad,
  checkVideoPlaying,
  waitForApiResponse 
} from '../utils/test-helpers.js';

export class CoursePage {
  constructor(page) {
    this.page = page;
    
    // 选择器
    this.courseTitle = 'h1, .course-title';
    this.courseDescription = '.course-description';
    this.coursePrice = '.course-price';
    this.enrollButton = '.enroll-btn, button[data-action="enroll"]';
    this.playButton = '.play-btn, button[data-action="play"]';
    this.videoPlayer = 'video, .video-player';
    this.lessonList = '.lesson-list, .curriculum';
    this.lessonItem = '.lesson-item';
    this.progressBar = '.progress-bar';
    this.favoriteButton = '.favorite-btn, button[data-action="favorite"]';
    this.shareButton = '.share-btn, button[data-action="share"]';
    this.reviewSection = '.reviews, .course-reviews';
    this.reviewForm = '.review-form';
    this.ratingStars = '.rating-stars';
    this.aiAssistant = '.ai-assistant, .chat-widget';
    this.aiChatInput = '.ai-chat-input';
    this.aiSendButton = '.ai-send-btn';
  }
  
  // 导航到课程页面
  async goto(courseId) {
    await this.page.goto(`/courses/${courseId}`);
    await waitForPageLoad(this.page);
  }
  
  // 检查课程信息显示
  async checkCourseInfo() {
    await expect(this.page.locator(this.courseTitle)).toBeVisible();
    await expect(this.page.locator(this.courseDescription)).toBeVisible();
    await expect(this.page.locator(this.coursePrice)).toBeVisible();
  }
  
  // 报名课程
  async enrollCourse() {
    // 等待报名按钮可见
    await this.page.waitForSelector(this.enrollButton, { state: 'visible' });
    
    // 点击报名按钮
    await waitAndClick(this.page, this.enrollButton);
    
    // 等待API响应
    await waitForApiResponse(this.page, '/api/enrollments', 'POST');
    
    // 等待页面更新
    await waitForPageLoad(this.page);
  }
  
  // 开始播放视频
  async playVideo() {
    // 等待视频加载
    await waitForVideoLoad(this.page, this.videoPlayer);
    
    // 点击播放按钮
    await waitAndClick(this.page, this.playButton);
    
    // 等待视频开始播放
    await this.page.waitForTimeout(2000);
    
    // 检查视频是否在播放
    const isPlaying = await checkVideoPlaying(this.page, this.videoPlayer);
    expect(isPlaying).toBeTruthy();
  }
  
  // 暂停视频
  async pauseVideo() {
    await waitAndClick(this.page, this.videoPlayer);
    
    // 检查视频是否暂停
    const isPaused = await this.page.evaluate(() => {
      const video = document.querySelector('video');
      return video && video.paused;
    });
    
    expect(isPaused).toBeTruthy();
  }
  
  // 切换到指定课时
  async switchToLesson(lessonIndex) {
    const lessons = this.page.locator(this.lessonItem);
    await lessons.nth(lessonIndex).click();
    
    // 等待新课时加载
    await waitForPageLoad(this.page);
    await waitForVideoLoad(this.page, this.videoPlayer);
  }
  
  // 检查学习进度
  async checkProgress() {
    const progressBar = this.page.locator(this.progressBar);
    
    if (await progressBar.isVisible()) {
      const progressValue = await progressBar.getAttribute('value');
      const progressMax = await progressBar.getAttribute('max');
      
      expect(Number(progressValue)).toBeGreaterThanOrEqual(0);
      expect(Number(progressValue)).toBeLessThanOrEqual(Number(progressMax));
    }
  }
  
  // 添加到收藏
  async addToFavorites() {
    await waitAndClick(this.page, this.favoriteButton);
    
    // 等待API响应
    await waitForApiResponse(this.page, '/api/favorites', 'POST');
    
    // 检查按钮状态变化
    await expect(this.page.locator(this.favoriteButton)).toHaveClass(/active|favorited/);
  }
  
  // 分享课程
  async shareCourse() {
    await waitAndClick(this.page, this.shareButton);
    
    // 检查分享弹窗或选项
    const shareModal = this.page.locator('.share-modal, .share-popup');
    await expect(shareModal).toBeVisible();
  }
  
  // 提交课程评价
  async submitReview(rating, comment) {
    // 滚动到评价区域
    await this.page.locator(this.reviewSection).scrollIntoViewIfNeeded();
    
    // 点击星级评分
    const stars = this.page.locator(`${this.ratingStars} .star`);
    await stars.nth(rating - 1).click();
    
    // 填写评价内容
    const commentField = this.page.locator(`${this.reviewForm} textarea`);
    await commentField.fill(comment);
    
    // 提交评价
    const submitButton = this.page.locator(`${this.reviewForm} button[type="submit"]`);
    await submitButton.click();
    
    // 等待API响应
    await waitForApiResponse(this.page, '/api/reviews', 'POST');
  }
  
  // 测试AI助手功能
  async testAIAssistant(question) {
    // 检查AI助手是否可见
    if (await this.page.locator(this.aiAssistant).isVisible()) {
      // 点击打开AI助手
      await waitAndClick(this.page, this.aiAssistant);
      
      // 输入问题
      await waitAndFill(this.page, this.aiChatInput, question);
      
      // 发送消息
      await waitAndClick(this.page, this.aiSendButton);
      
      // 等待AI回复
      await this.page.waitForSelector('.ai-message', { state: 'visible', timeout: 10000 });
      
      // 检查回复内容
      const aiResponse = await this.page.locator('.ai-message').last().textContent();
      expect(aiResponse).toBeTruthy();
      expect(aiResponse.length).toBeGreaterThan(0);
      
      return aiResponse;
    }
  }
  
  // 测试视频控制功能
  async testVideoControls() {
    await waitForVideoLoad(this.page, this.videoPlayer);
    
    // 测试播放/暂停
    await this.playVideo();
    await this.page.waitForTimeout(2000);
    await this.pauseVideo();
    
    // 测试音量控制
    const volumeSlider = this.page.locator('.volume-slider input');
    if (await volumeSlider.isVisible()) {
      await volumeSlider.fill('0.5');
    }
    
    // 测试全屏功能
    const fullscreenButton = this.page.locator('.fullscreen-btn');
    if (await fullscreenButton.isVisible()) {
      await fullscreenButton.click();
      await this.page.waitForTimeout(1000);
      
      // 退出全屏
      await this.page.keyboard.press('Escape');
    }
    
    // 测试倍速播放
    const speedButton = this.page.locator('.speed-btn, .playback-rate');
    if (await speedButton.isVisible()) {
      await speedButton.click();
      
      const speedOption = this.page.locator('[data-speed="1.5"]');
      if (await speedOption.isVisible()) {
        await speedOption.click();
      }
    }
  }
  
  // 测试权限控制
  async testAccessControl(userRole) {
    const enrollButton = this.page.locator(this.enrollButton);
    const playButton = this.page.locator(this.playButton);
    
    switch (userRole) {
      case 'guest':
        // 游客应该看到登录提示
        if (await enrollButton.isVisible()) {
          await enrollButton.click();
          await expect(this.page).toHaveURL(/.*login.*/);
        }
        break;
        
      case 'registered':
        // 注册用户应该能看到报名按钮
        await expect(enrollButton).toBeVisible();
        break;
        
      case 'enrolled':
        // 已报名用户应该能看到播放按钮
        await expect(playButton).toBeVisible();
        break;
        
      case 'vip':
        // VIP用户应该能访问所有内容
        await expect(playButton).toBeVisible();
        break;
    }
  }
  
  // 测试移动端适配
  async testMobileLayout() {
    // 设置移动端视口
    await this.page.setViewportSize({ width: 375, height: 667 });
    
    // 检查移动端视频播放器
    await expect(this.page.locator(this.videoPlayer)).toBeVisible();
    
    // 检查移动端课程信息布局
    await expect(this.page.locator(this.courseTitle)).toBeVisible();
    await expect(this.page.locator(this.enrollButton)).toBeVisible();
    
    // 测试移动端手势操作
    if (await this.page.locator(this.videoPlayer).isVisible()) {
      const videoElement = this.page.locator(this.videoPlayer);
      
      // 模拟触摸操作
      await videoElement.tap();
      await this.page.waitForTimeout(1000);
      
      // 检查控制栏是否显示
      const controls = this.page.locator('.video-controls');
      if (await controls.isVisible()) {
        await expect(controls).toBeVisible();
      }
    }
  }
  
  // 测试课程搜索和筛选
  async testCourseSearch(searchTerm) {
    const searchInput = this.page.locator('.search-input, input[type="search"]');
    
    if (await searchInput.isVisible()) {
      await searchInput.fill(searchTerm);
      await this.page.keyboard.press('Enter');
      
      // 等待搜索结果
      await waitForPageLoad(this.page);
      
      // 检查搜索结果
      const courseCards = this.page.locator('.course-card');
      const count = await courseCards.count();
      
      expect(count).toBeGreaterThan(0);
    }
  }
  
  // 测试课程筛选
  async testCourseFilter(filterType, filterValue) {
    const filterButton = this.page.locator(`[data-filter="${filterType}"]`);
    
    if (await filterButton.isVisible()) {
      await filterButton.click();
      
      const filterOption = this.page.locator(`[data-value="${filterValue}"]`);
      await filterOption.click();
      
      // 等待筛选结果
      await waitForPageLoad(this.page);
      
      // 检查筛选结果
      const courseCards = this.page.locator('.course-card');
      const count = await courseCards.count();
      
      expect(count).toBeGreaterThan(0);
    }
  }
  
  // 性能测试
  async measureVideoLoadTime() {
    const startTime = Date.now();
    
    await waitForVideoLoad(this.page, this.videoPlayer);
    
    const endTime = Date.now();
    return endTime - startTime;
  }
}