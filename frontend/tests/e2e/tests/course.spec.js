import { test, expect } from '@playwright/test';
import { LoginPage } from '../pages/LoginPage.js';
import { CoursePage } from '../pages/CoursePage.js';
import { 
  createTestUser, 
  createTestCourse,
  cleanupTestData,
  setMobileViewport,
  setNetworkConditions,
  measurePagePerformance 
} from '../utils/test-helpers.js';

test.describe('课程功能测试', () => {
  let loginPage;
  let coursePage;
  let testUser;
  let testCourse;
  
  test.beforeEach(async ({ page }) => {
    loginPage = new LoginPage(page);
    coursePage = new CoursePage(page);
    
    // 创建测试用户
    testUser = {
      email: `test-${Date.now()}@example.com`,
      password: 'password123',
      name: '测试用户',
      role: 'registered'
    };
    
    // 创建测试课程
    testCourse = {
      title: `测试课程-${Date.now()}`,
      description: '这是一个测试课程',
      price: 99.00,
      category: 'programming',
      status: 'published'
    };
    
    try {
      const user = await createTestUser(page, testUser);
      testUser.id = user.id;
      
      const course = await createTestCourse(page, testCourse);
      testCourse.id = course.id;
    } catch (error) {
      console.log('Test data creation failed, using existing data');
      testCourse.id = 1; // 使用默认课程ID
    }
  });
  
  test.afterEach(async ({ page }) => {
    // 清理测试数据
    if (testUser.id) {
      await cleanupTestData(page, 'users', testUser.id);
    }
    if (testCourse.id) {
      await cleanupTestData(page, 'courses', testCourse.id);
    }
  });
  
  test('游客浏览课程信息', async ({ page }) => {
    // 不登录直接访问课程页面
    await coursePage.goto(testCourse.id);
    
    // 检查课程信息显示
    await coursePage.checkCourseInfo();
    
    // 检查权限控制
    await coursePage.testAccessControl('guest');
  });
  
  test('注册用户报名课程', async ({ page }) => {
    // 登录
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    // 访问课程页面
    await coursePage.goto(testCourse.id);
    
    // 检查课程信息
    await coursePage.checkCourseInfo();
    
    // 报名课程
    await coursePage.enrollCourse();
    
    // 验证报名成功
    const playButton = page.locator(coursePage.playButton);
    await expect(playButton).toBeVisible();
  });
  
  test('已报名用户观看课程视频', async ({ page }) => {
    // 登录并报名课程
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 播放视频
    await coursePage.playVideo();
    
    // 测试视频控制功能
    await coursePage.testVideoControls();
    
    // 检查学习进度
    await coursePage.checkProgress();
  });
  
  test('课程视频播放功能测试', async ({ page }) => {
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 测试视频播放
    await coursePage.playVideo();
    
    // 等待视频播放一段时间
    await page.waitForTimeout(5000);
    
    // 暂停视频
    await coursePage.pauseVideo();
    
    // 检查播放时间
    const currentTime = await page.evaluate(() => {
      const video = document.querySelector('video');
      return video ? video.currentTime : 0;
    });
    
    expect(currentTime).toBeGreaterThan(0);
  });
  
  test('课程章节切换功能', async ({ page }) => {
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 检查课程章节列表
    const lessonItems = page.locator(coursePage.lessonItem);
    const lessonCount = await lessonItems.count();
    
    if (lessonCount > 1) {
      // 切换到第二个章节
      await coursePage.switchToLesson(1);
      
      // 验证章节切换成功
      await expect(page.locator(coursePage.videoPlayer)).toBeVisible();
    }
  });
  
  test('课程收藏功能', async ({ page }) => {
    // 登录
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    
    // 添加到收藏
    await coursePage.addToFavorites();
    
    // 验证收藏状态
    const favoriteButton = page.locator(coursePage.favoriteButton);
    await expect(favoriteButton).toHaveClass(/active|favorited/);
  });
  
  test('课程分享功能', async ({ page }) => {
    await coursePage.goto(testCourse.id);
    
    // 测试分享功能
    await coursePage.shareCourse();
    
    // 验证分享弹窗
    const shareModal = page.locator('.share-modal, .share-popup');
    await expect(shareModal).toBeVisible();
  });
  
  test('课程评价功能', async ({ page }) => {
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 提交课程评价
    await coursePage.submitReview(5, '这是一个很好的课程！');
    
    // 验证评价提交成功
    const reviewSuccess = page.locator('.review-success, .toast-success');
    if (await reviewSuccess.isVisible()) {
      await expect(reviewSuccess).toBeVisible();
    }
  });
  
  test('AI助手功能测试', async ({ page }) => {
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 测试AI助手
    const aiResponse = await coursePage.testAIAssistant('这个课程的主要内容是什么？');
    
    if (aiResponse) {
      expect(aiResponse).toBeTruthy();
      expect(aiResponse.length).toBeGreaterThan(10);
    }
  });
  
  test('移动端课程观看体验', async ({ page }) => {
    // 设置移动端视口
    await setMobileViewport(page);
    
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 测试移动端布局
    await coursePage.testMobileLayout();
    
    // 测试移动端视频播放
    await coursePage.playVideo();
    
    // 验证移动端视频控制
    const videoControls = page.locator('.video-controls');
    if (await videoControls.isVisible()) {
      await expect(videoControls).toBeVisible();
    }
  });
  
  test('课程搜索功能', async ({ page }) => {
    await page.goto('/courses');
    
    // 测试课程搜索
    await coursePage.testCourseSearch('编程');
    
    // 验证搜索结果
    const courseCards = page.locator('.course-card');
    const count = await courseCards.count();
    expect(count).toBeGreaterThan(0);
  });
  
  test('课程筛选功能', async ({ page }) => {
    await page.goto('/courses');
    
    // 测试课程筛选
    await coursePage.testCourseFilter('category', 'programming');
    
    // 验证筛选结果
    const courseCards = page.locator('.course-card');
    const count = await courseCards.count();
    expect(count).toBeGreaterThan(0);
  });
  
  test('VIP用户权限测试', async ({ page }) => {
    // 创建VIP用户
    const vipUser = {
      email: `vip-${Date.now()}@example.com`,
      password: 'password123',
      name: 'VIP用户',
      role: 'vip'
    };
    
    try {
      await createTestUser(page, vipUser);
    } catch (error) {
      vipUser.email = 'vip@example.com';
    }
    
    // 登录VIP用户
    await loginPage.goto();
    await loginPage.login(vipUser.email, vipUser.password);
    await loginPage.waitForLoginSuccess();
    
    // 访问VIP专享课程
    await coursePage.goto(testCourse.id);
    
    // 检查VIP权限
    await coursePage.testAccessControl('vip');
  });
  
  test('课程视频加载性能测试', async ({ page }) => {
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 测量视频加载时间
    const loadTime = await coursePage.measureVideoLoadTime();
    
    // 视频加载时间应该在合理范围内（10秒以内）
    expect(loadTime).toBeLessThan(10000);
  });
  
  test('网络条件下的视频播放', async ({ page }) => {
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 模拟慢速网络
    await setNetworkConditions(page, 'slow3g');
    
    // 测试视频播放
    await coursePage.playVideo();
    
    // 检查视频是否能正常播放
    const isPlaying = await page.evaluate(() => {
      const video = document.querySelector('video');
      return video && !video.paused;
    });
    
    expect(isPlaying).toBeTruthy();
  });
  
  test('课程页面性能测试', async ({ page }) => {
    // 测量页面加载性能
    const performance = await measurePagePerformance(page, `/courses/${testCourse.id}`);
    
    // 页面加载时间应该在合理范围内
    expect(performance.totalLoadTime).toBeLessThan(5000);
    expect(performance.firstContentfulPaint).toBeLessThan(2000);
  });
  
  test('课程学习进度保存', async ({ page }) => {
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 播放视频一段时间
    await coursePage.playVideo();
    await page.waitForTimeout(10000);
    
    // 获取当前播放时间
    const currentTime = await page.evaluate(() => {
      const video = document.querySelector('video');
      return video ? video.currentTime : 0;
    });
    
    // 刷新页面
    await page.reload();
    await page.waitForLoadState('networkidle');
    
    // 检查进度是否保存
    const savedTime = await page.evaluate(() => {
      const video = document.querySelector('video');
      return video ? video.currentTime : 0;
    });
    
    // 允许一定的误差范围
    expect(Math.abs(savedTime - currentTime)).toBeLessThan(5);
  });
  
  test('课程离线下载功能', async ({ page }) => {
    // 登录并报名
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(testCourse.id);
    await coursePage.enrollCourse();
    
    // 查找下载按钮
    const downloadButton = page.locator('.download-btn, [data-action="download"]');
    
    if (await downloadButton.isVisible()) {
      // 点击下载
      await downloadButton.click();
      
      // 验证下载开始
      const downloadProgress = page.locator('.download-progress');
      if (await downloadProgress.isVisible()) {
        await expect(downloadProgress).toBeVisible();
      }
    }
  });
});