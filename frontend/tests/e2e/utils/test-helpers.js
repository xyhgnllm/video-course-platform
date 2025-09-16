import { expect } from '@playwright/test';

/**
 * 测试工具函数
 */

// 等待元素可见并点击
export async function waitAndClick(page, selector, options = {}) {
  await page.waitForSelector(selector, { state: 'visible', ...options });
  await page.click(selector);
}

// 等待元素可见并填写
export async function waitAndFill(page, selector, value, options = {}) {
  await page.waitForSelector(selector, { state: 'visible', ...options });
  await page.fill(selector, value);
}

// 等待元素可见并获取文本
export async function waitAndGetText(page, selector, options = {}) {
  await page.waitForSelector(selector, { state: 'visible', ...options });
  return await page.textContent(selector);
}

// 等待页面加载完成
export async function waitForPageLoad(page, timeout = 30000) {
  await page.waitForLoadState('networkidle', { timeout });
}

// 等待API响应
export async function waitForApiResponse(page, urlPattern, method = 'GET') {
  return await page.waitForResponse(response => 
    response.url().includes(urlPattern) && response.request().method() === method
  );
}

// 模拟移动设备
export async function setMobileViewport(page) {
  await page.setViewportSize({ width: 375, height: 667 });
}

// 模拟桌面设备
export async function setDesktopViewport(page) {
  await page.setViewportSize({ width: 1280, height: 720 });
}

// 截图并保存
export async function takeScreenshot(page, name) {
  await page.screenshot({ 
    path: `test-results/screenshots/${name}-${Date.now()}.png`,
    fullPage: true 
  });
}

// 检查控制台错误
export async function checkConsoleErrors(page) {
  const errors = [];
  
  page.on('console', msg => {
    if (msg.type() === 'error') {
      errors.push(msg.text());
    }
  });
  
  return errors;
}

// 等待Toast消息
export async function waitForToast(page, message = null, type = null) {
  const toastSelector = '.toast';
  await page.waitForSelector(toastSelector, { state: 'visible' });
  
  if (message) {
    await expect(page.locator(toastSelector)).toContainText(message);
  }
  
  if (type) {
    await expect(page.locator(toastSelector)).toHaveClass(new RegExp(`toast-${type}`));
  }
}

// 等待加载指示器消失
export async function waitForLoadingToFinish(page) {
  try {
    await page.waitForSelector('.loading, .spinner', { state: 'hidden', timeout: 10000 });
  } catch (error) {
    // 如果没有找到加载指示器，继续执行
  }
}

// 登录用户
export async function loginUser(page, email, password) {
  await page.goto('/login');
  await waitAndFill(page, 'input[type="email"]', email);
  await waitAndFill(page, 'input[type="password"]', password);
  await waitAndClick(page, 'button[type="submit"]');
  
  // 等待登录成功
  await page.waitForURL('/', { timeout: 10000 });
  await waitForLoadingToFinish(page);
}

// 退出登录
export async function logoutUser(page) {
  // 点击用户菜单
  await waitAndClick(page, '[data-testid="user-menu"]');
  
  // 点击退出登录
  await waitAndClick(page, '[data-testid="logout-btn"]');
  
  // 等待跳转到登录页
  await page.waitForURL('/login', { timeout: 10000 });
}

// 创建测试用户
export async function createTestUser(page, userData) {
  const response = await page.request.post('/api/test/users', {
    data: userData
  });
  
  if (!response.ok()) {
    throw new Error(`Failed to create test user: ${response.status()}`);
  }
  
  return await response.json();
}

// 创建测试课程
export async function createTestCourse(page, courseData) {
  const response = await page.request.post('/api/test/courses', {
    data: courseData
  });
  
  if (!response.ok()) {
    throw new Error(`Failed to create test course: ${response.status()}`);
  }
  
  return await response.json();
}

// 清理测试数据
export async function cleanupTestData(page, dataType, id) {
  const response = await page.request.delete(`/api/test/${dataType}/${id}`);
  
  if (!response.ok()) {
    console.warn(`Failed to cleanup test ${dataType}: ${response.status()}`);
  }
}

// 等待视频加载
export async function waitForVideoLoad(page, videoSelector = 'video') {
  await page.waitForSelector(videoSelector, { state: 'visible' });
  
  // 等待视频元数据加载
  await page.waitForFunction(
    (selector) => {
      const video = document.querySelector(selector);
      return video && video.readyState >= 1; // HAVE_METADATA
    },
    videoSelector,
    { timeout: 30000 }
  );
}

// 检查视频播放状态
export async function checkVideoPlaying(page, videoSelector = 'video') {
  return await page.evaluate((selector) => {
    const video = document.querySelector(selector);
    return video && !video.paused && !video.ended && video.currentTime > 0;
  }, videoSelector);
}

// 模拟网络条件
export async function setNetworkConditions(page, condition) {
  const conditions = {
    slow3g: {
      offline: false,
      downloadThroughput: 500 * 1024 / 8, // 500kb/s
      uploadThroughput: 500 * 1024 / 8,
      latency: 400
    },
    fast3g: {
      offline: false,
      downloadThroughput: 1.6 * 1024 * 1024 / 8, // 1.6Mb/s
      uploadThroughput: 750 * 1024 / 8, // 750kb/s
      latency: 150
    },
    offline: {
      offline: true
    }
  };
  
  if (conditions[condition]) {
    await page.context().setOffline(conditions[condition].offline);
    if (!conditions[condition].offline) {
      await page.route('**/*', route => {
        // 模拟网络延迟
        setTimeout(() => route.continue(), conditions[condition].latency);
      });
    }
  }
}

// 检查可访问性
export async function checkAccessibility(page) {
  // 检查基本的可访问性问题
  const issues = [];
  
  // 检查图片alt属性
  const imagesWithoutAlt = await page.locator('img:not([alt])').count();
  if (imagesWithoutAlt > 0) {
    issues.push(`Found ${imagesWithoutAlt} images without alt attributes`);
  }
  
  // 检查表单标签
  const inputsWithoutLabels = await page.locator('input:not([aria-label]):not([aria-labelledby])').count();
  if (inputsWithoutLabels > 0) {
    issues.push(`Found ${inputsWithoutLabels} inputs without proper labels`);
  }
  
  // 检查标题层级
  const headings = await page.locator('h1, h2, h3, h4, h5, h6').allTextContents();
  if (headings.length === 0) {
    issues.push('No headings found on page');
  }
  
  return issues;
}

// 性能测试工具
export async function measurePagePerformance(page, url) {
  const startTime = Date.now();
  
  await page.goto(url);
  await page.waitForLoadState('networkidle');
  
  const endTime = Date.now();
  const loadTime = endTime - startTime;
  
  // 获取性能指标
  const metrics = await page.evaluate(() => {
    const navigation = performance.getEntriesByType('navigation')[0];
    return {
      domContentLoaded: navigation.domContentLoadedEventEnd - navigation.domContentLoadedEventStart,
      loadComplete: navigation.loadEventEnd - navigation.loadEventStart,
      firstPaint: performance.getEntriesByName('first-paint')[0]?.startTime || 0,
      firstContentfulPaint: performance.getEntriesByName('first-contentful-paint')[0]?.startTime || 0
    };
  });
  
  return {
    totalLoadTime: loadTime,
    ...metrics
  };
}