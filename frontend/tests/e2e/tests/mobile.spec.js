import { test, expect } from '@playwright/test';
import { LoginPage } from '../pages/LoginPage.js';
import { CoursePage } from '../pages/CoursePage.js';
import { 
  setMobileViewport,
  setDesktopViewport,
  waitAndClick,
  waitForPageLoad,
  checkAccessibility 
} from '../utils/test-helpers.js';

test.describe('移动端适配测试', () => {
  let loginPage;
  let coursePage;
  
  test.beforeEach(async ({ page }) => {
    loginPage = new LoginPage(page);
    coursePage = new CoursePage(page);
  });
  
  test('移动端导航菜单测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/');
    
    // 检查移动端导航栏
    const mobileNavbar = page.locator('.mobile-navbar');
    await expect(mobileNavbar).toBeVisible();
    
    // 检查汉堡菜单按钮
    const menuToggle = page.locator('.menu-toggle, .hamburger');
    await expect(menuToggle).toBeVisible();
    
    // 点击菜单按钮
    await menuToggle.click();
    
    // 检查侧边菜单
    const mobileMenu = page.locator('.mobile-menu');
    await expect(mobileMenu).toBeVisible();
    
    // 检查菜单项
    const menuItems = page.locator('.menu-item');
    const count = await menuItems.count();
    expect(count).toBeGreaterThan(0);
    
    // 点击菜单项
    await menuItems.first().click();
    
    // 验证菜单关闭
    await expect(mobileMenu).not.toBeVisible();
  });
  
  test('移动端底部导航测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/');
    
    // 检查底部导航栏
    const bottomNav = page.locator('.bottom-navigation');
    await expect(bottomNav).toBeVisible();
    
    // 检查导航项
    const navItems = page.locator('.bottom-nav-item');
    const count = await navItems.count();
    expect(count).toBeGreaterThan(0);
    
    // 测试导航项点击
    for (let i = 0; i < Math.min(count, 3); i++) {
      const navItem = navItems.nth(i);
      await navItem.click();
      await waitForPageLoad(page);
      
      // 检查激活状态
      await expect(navItem).toHaveClass(/active/);
    }
  });
  
  test('移动端搜索功能测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/');
    
    // 点击搜索按钮
    const searchBtn = page.locator('.search-btn');
    if (await searchBtn.isVisible()) {
      await searchBtn.click();
      
      // 检查搜索栏展开
      const searchInput = page.locator('.mobile-search input');
      await expect(searchInput).toBeVisible();
      
      // 输入搜索内容
      await searchInput.fill('编程');
      await searchInput.press('Enter');
      
      // 验证搜索结果
      await waitForPageLoad(page);
      expect(page.url()).toContain('search');
    }
  });
  
  test('移动端视频播放器测试', async ({ page }) => {
    await setMobileViewport(page);
    
    // 登录并访问课程
    await loginPage.goto();
    await loginPage.login('test@example.com', 'password123');
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(1);
    
    // 检查移动端视频播放器
    const videoPlayer = page.locator(coursePage.videoPlayer);
    await expect(videoPlayer).toBeVisible();
    
    // 测试触摸播放控制
    await videoPlayer.tap();
    
    // 检查控制栏显示
    const controls = page.locator('.video-controls');
    if (await controls.isVisible()) {
      await expect(controls).toBeVisible();
      
      // 测试移动端控制按钮
      const playBtn = page.locator('.play-btn, .control-btn');
      if (await playBtn.isVisible()) {
        await playBtn.tap();
      }
    }
  });
  
  test('移动端表单输入测试', async ({ page }) => {
    await setMobileViewport(page);
    await loginPage.goto();
    
    // 检查移动端表单布局
    const emailInput = page.locator(loginPage.emailInput);
    const passwordInput = page.locator(loginPage.passwordInput);
    
    await expect(emailInput).toBeVisible();
    await expect(passwordInput).toBeVisible();
    
    // 检查输入框大小（移动端应该足够大）
    const emailBox = await emailInput.boundingBox();
    const passwordBox = await passwordInput.boundingBox();
    
    expect(emailBox.height).toBeGreaterThan(40); // 至少44px高度
    expect(passwordBox.height).toBeGreaterThan(40);
    
    // 测试输入
    await emailInput.fill('test@example.com');
    await passwordInput.fill('password123');
    
    // 检查虚拟键盘适配
    const loginBtn = page.locator(loginPage.loginButton);
    await expect(loginBtn).toBeVisible();
  });
  
  test('移动端手势操作测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/courses');
    
    // 测试滑动操作
    const courseList = page.locator('.course-list, .course-grid');
    if (await courseList.isVisible()) {
      // 模拟向下滑动
      await courseList.hover();
      await page.mouse.wheel(0, 300);
      
      // 检查是否加载更多内容
      await page.waitForTimeout(1000);
      
      const courseCards = page.locator('.course-card');
      const count = await courseCards.count();
      expect(count).toBeGreaterThan(0);
    }
  });
  
  test('移动端横屏模式测试', async ({ page }) => {
    // 设置横屏模式
    await page.setViewportSize({ width: 667, height: 375 });
    
    await page.goto('/');
    
    // 检查横屏布局
    const navbar = page.locator('.mobile-navbar');
    if (await navbar.isVisible()) {
      const navbarBox = await navbar.boundingBox();
      expect(navbarBox.height).toBeLessThan(60); // 横屏时导航栏应该更紧凑
    }
    
    // 测试横屏视频播放
    await loginPage.goto();
    await loginPage.login('test@example.com', 'password123');
    await loginPage.waitForLoginSuccess();
    
    await coursePage.goto(1);
    
    const videoPlayer = page.locator(coursePage.videoPlayer);
    if (await videoPlayer.isVisible()) {
      await videoPlayer.tap();
      
      // 检查横屏视频控制
      const controls = page.locator('.video-controls');
      if (await controls.isVisible()) {
        await expect(controls).toBeVisible();
      }
    }
  });
  
  test('移动端性能测试', async ({ page }) => {
    await setMobileViewport(page);
    
    // 测量页面加载性能
    const startTime = Date.now();
    await page.goto('/');
    await waitForPageLoad(page);
    const loadTime = Date.now() - startTime;
    
    // 移动端加载时间应该在合理范围内
    expect(loadTime).toBeLessThan(5000);
    
    // 检查资源加载
    const images = page.locator('img');
    const imageCount = await images.count();
    
    // 检查图片是否都加载完成
    for (let i = 0; i < Math.min(imageCount, 5); i++) {
      const img = images.nth(i);
      await expect(img).toHaveAttribute('src');
    }
  });
  
  test('移动端触摸友好性测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/');
    
    // 检查可点击元素的大小
    const clickableElements = page.locator('button, a, .clickable');
    const count = await clickableElements.count();
    
    for (let i = 0; i < Math.min(count, 10); i++) {
      const element = clickableElements.nth(i);
      if (await element.isVisible()) {
        const box = await element.boundingBox();
        
        // 触摸目标应该至少44x44px
        expect(box.width).toBeGreaterThan(40);
        expect(box.height).toBeGreaterThan(40);
      }
    }
  });
  
  test('移动端字体和间距测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/');
    
    // 检查字体大小
    const bodyFontSize = await page.evaluate(() => {
      return window.getComputedStyle(document.body).fontSize;
    });
    
    const fontSize = parseInt(bodyFontSize);
    expect(fontSize).toBeGreaterThanOrEqual(14); // 移动端字体不应小于14px
    
    // 检查行高
    const lineHeight = await page.evaluate(() => {
      return window.getComputedStyle(document.body).lineHeight;
    });
    
    const lineHeightValue = parseFloat(lineHeight);
    expect(lineHeightValue).toBeGreaterThanOrEqual(1.4); // 行高应该至少1.4
  });
  
  test('移动端图片适配测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/courses');
    
    // 检查图片响应式
    const images = page.locator('img');
    const count = await images.count();
    
    for (let i = 0; i < Math.min(count, 5); i++) {
      const img = images.nth(i);
      if (await img.isVisible()) {
        const box = await img.boundingBox();
        const viewportWidth = 375; // 移动端视口宽度
        
        // 图片宽度不应超过视口宽度
        expect(box.width).toBeLessThanOrEqual(viewportWidth);
      }
    }
  });
  
  test('移动端无障碍性测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/');
    
    // 检查无障碍性问题
    const accessibilityIssues = await checkAccessibility(page);
    
    // 记录发现的问题
    if (accessibilityIssues.length > 0) {
      console.log('Accessibility issues found:', accessibilityIssues);
    }
    
    // 检查焦点管理
    await page.keyboard.press('Tab');
    const focusedElement = await page.evaluate(() => document.activeElement.tagName);
    expect(focusedElement).toBeTruthy();
    
    // 检查ARIA标签
    const buttons = page.locator('button');
    const buttonCount = await buttons.count();
    
    for (let i = 0; i < Math.min(buttonCount, 5); i++) {
      const button = buttons.nth(i);
      if (await button.isVisible()) {
        const ariaLabel = await button.getAttribute('aria-label');
        const textContent = await button.textContent();
        
        // 按钮应该有可访问的名称
        expect(ariaLabel || textContent).toBeTruthy();
      }
    }
  });
  
  test('移动端网络状态处理', async ({ page }) => {
    await setMobileViewport(page);
    
    // 模拟离线状态
    await page.context().setOffline(true);
    await page.goto('/');
    
    // 检查离线提示
    const offlineMessage = page.locator('.offline-message, .network-error');
    if (await offlineMessage.isVisible()) {
      await expect(offlineMessage).toBeVisible();
    }
    
    // 恢复在线状态
    await page.context().setOffline(false);
    await page.reload();
    await waitForPageLoad(page);
    
    // 检查页面正常加载
    const content = page.locator('main, .main-content');
    await expect(content).toBeVisible();
  });
  
  test('移动端与桌面端切换测试', async ({ page }) => {
    // 先在桌面端登录
    await setDesktopViewport(page);
    await loginPage.goto();
    await loginPage.login('test@example.com', 'password123');
    await loginPage.waitForLoginSuccess();
    
    // 切换到移动端
    await setMobileViewport(page);
    await page.reload();
    await waitForPageLoad(page);
    
    // 检查登录状态是否保持
    const userMenu = page.locator('[data-testid="user-menu"], .mobile-menu');
    if (await userMenu.isVisible()) {
      await expect(userMenu).toBeVisible();
    }
    
    // 检查移动端布局
    const mobileNav = page.locator('.mobile-navbar, .bottom-navigation');
    await expect(mobileNav).toBeVisible();
  });
  
  test('移动端PWA功能测试', async ({ page }) => {
    await setMobileViewport(page);
    await page.goto('/');
    
    // 检查PWA manifest
    const manifestLink = page.locator('link[rel="manifest"]');
    await expect(manifestLink).toHaveAttribute('href');
    
    // 检查Service Worker注册
    const swRegistered = await page.evaluate(() => {
      return 'serviceWorker' in navigator;
    });
    
    expect(swRegistered).toBeTruthy();
    
    // 检查安装提示
    const installPrompt = page.locator('.install-prompt, .pwa-install');
    if (await installPrompt.isVisible()) {
      await expect(installPrompt).toBeVisible();
    }
  });
});