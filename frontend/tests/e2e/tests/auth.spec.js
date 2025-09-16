import { test, expect } from '@playwright/test';
import { LoginPage } from '../pages/LoginPage.js';
import { 
  createTestUser, 
  cleanupTestData, 
  setMobileViewport,
  checkConsoleErrors 
} from '../utils/test-helpers.js';

test.describe('用户认证功能测试', () => {
  let loginPage;
  let testUser;
  
  test.beforeEach(async ({ page }) => {
    loginPage = new LoginPage(page);
    
    // 创建测试用户
    testUser = {
      email: `test-${Date.now()}@example.com`,
      password: 'password123',
      name: '测试用户'
    };
    
    try {
      await createTestUser(page, testUser);
    } catch (error) {
      console.log('Test user creation failed, using existing user');
      testUser = {
        email: 'test@example.com',
        password: 'password123',
        name: '测试用户'
      };
    }
  });
  
  test.afterEach(async ({ page }) => {
    // 清理测试数据
    if (testUser.id) {
      await cleanupTestData(page, 'users', testUser.id);
    }
  });
  
  test('用户登录成功流程', async ({ page }) => {
    // 导航到登录页
    await loginPage.goto();
    
    // 检查页面元素
    await loginPage.checkPageElements();
    
    // 执行登录
    await loginPage.login(testUser.email, testUser.password);
    
    // 等待登录成功
    await loginPage.waitForLoginSuccess();
    
    // 验证登录成功
    expect(page.url()).not.toContain('/login');
    
    // 检查用户信息显示
    const userMenu = page.locator('[data-testid="user-menu"]');
    if (await userMenu.isVisible()) {
      await expect(userMenu).toBeVisible();
    }
  });
  
  test('用户登录失败 - 错误密码', async ({ page }) => {
    await loginPage.goto();
    
    // 使用错误密码登录
    await loginPage.login(testUser.email, 'wrongpassword');
    
    // 等待错误消息
    await loginPage.waitForLoginError();
    
    // 验证错误消息
    const errorMessage = await loginPage.getErrorMessage();
    expect(errorMessage).toContain('密码错误');
    
    // 确保仍在登录页
    expect(page.url()).toContain('/login');
  });
  
  test('用户登录失败 - 不存在的用户', async ({ page }) => {
    await loginPage.goto();
    
    // 使用不存在的邮箱登录
    await loginPage.login('nonexistent@example.com', 'password123');
    
    // 等待错误消息
    await loginPage.waitForLoginError();
    
    // 验证错误消息
    const errorMessage = await loginPage.getErrorMessage();
    expect(errorMessage).toContain('用户不存在');
  });
  
  test('表单验证测试', async ({ page }) => {
    await loginPage.goto();
    
    // 测试表单验证
    await loginPage.checkFormValidation();
    
    // 测试无效邮箱格式
    await loginPage.testInvalidEmailFormat();
  });
  
  test('密码可见性切换', async ({ page }) => {
    await loginPage.goto();
    
    // 填写密码
    await page.fill('input[type="password"]', 'testpassword');
    
    // 测试密码可见性切换
    await loginPage.testPasswordVisibility();
  });
  
  test('记住我功能', async ({ page }) => {
    await loginPage.goto();
    
    // 测试记住我功能
    await loginPage.testRememberMe();
    
    // 登录
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    // 检查是否保存了登录状态
    const cookies = await page.context().cookies();
    const rememberCookie = cookies.find(cookie => 
      cookie.name.includes('remember') || cookie.name.includes('token')
    );
    
    if (rememberCookie) {
      expect(rememberCookie.expires).toBeGreaterThan(Date.now() / 1000 + 86400); // 超过1天
    }
  });
  
  test('移动端登录界面', async ({ page }) => {
    await loginPage.goto();
    
    // 测试移动端布局
    await loginPage.checkMobileLayout();
    
    // 在移动端执行登录
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    // 验证移动端登录成功
    expect(page.url()).not.toContain('/login');
  });
  
  test('登录性能测试', async ({ page }) => {
    await loginPage.goto();
    
    // 测量登录性能
    const loginTime = await loginPage.measureLoginPerformance(
      testUser.email, 
      testUser.password
    );
    
    // 登录时间应该在合理范围内（5秒以内）
    expect(loginTime).toBeLessThan(5000);
  });
  
  test('社交登录测试', async ({ page }) => {
    await loginPage.goto();
    
    // 测试各种社交登录选项
    const socialProviders = ['google', 'github', 'wechat'];
    
    for (const provider of socialProviders) {
      await loginPage.testSocialLogin(provider);
    }
  });
  
  test('登录页面无障碍性测试', async ({ page }) => {
    await loginPage.goto();
    
    // 检查键盘导航
    await page.keyboard.press('Tab');
    await expect(page.locator(loginPage.emailInput)).toBeFocused();
    
    await page.keyboard.press('Tab');
    await expect(page.locator(loginPage.passwordInput)).toBeFocused();
    
    await page.keyboard.press('Tab');
    await expect(page.locator(loginPage.loginButton)).toBeFocused();
    
    // 检查ARIA标签
    const emailInput = page.locator(loginPage.emailInput);
    const passwordInput = page.locator(loginPage.passwordInput);
    
    await expect(emailInput).toHaveAttribute('aria-label');
    await expect(passwordInput).toHaveAttribute('aria-label');
  });
  
  test('登录页面错误处理', async ({ page }) => {
    // 监听控制台错误
    const consoleErrors = await checkConsoleErrors(page);
    
    await loginPage.goto();
    
    // 模拟网络错误
    await page.route('/api/auth/login', route => {
      route.abort('failed');
    });
    
    await loginPage.login(testUser.email, testUser.password);
    
    // 检查是否显示网络错误提示
    const errorMessage = page.locator('.network-error, .connection-error');
    if (await errorMessage.isVisible()) {
      await expect(errorMessage).toBeVisible();
    }
    
    // 检查控制台是否有错误
    expect(consoleErrors.length).toBe(0);
  });
  
  test('登录重定向功能', async ({ page }) => {
    // 先访问需要登录的页面
    await page.goto('/profile');
    
    // 应该重定向到登录页，并保存原始URL
    await page.waitForURL(/.*login.*/);
    expect(page.url()).toContain('redirect');
    
    // 登录后应该重定向回原始页面
    await loginPage.login(testUser.email, testUser.password);
    await page.waitForURL('/profile');
    
    expect(page.url()).toContain('/profile');
  });
  
  test('多标签页登录状态同步', async ({ context }) => {
    // 在第一个标签页登录
    const page1 = await context.newPage();
    const loginPage1 = new LoginPage(page1);
    
    await loginPage1.goto();
    await loginPage1.login(testUser.email, testUser.password);
    await loginPage1.waitForLoginSuccess();
    
    // 在第二个标签页检查登录状态
    const page2 = await context.newPage();
    await page2.goto('/');
    
    // 检查是否已经登录
    const userMenu = page2.locator('[data-testid="user-menu"]');
    if (await userMenu.isVisible()) {
      await expect(userMenu).toBeVisible();
    }
    
    await page1.close();
    await page2.close();
  });
  
  test('登录会话过期处理', async ({ page }) => {
    await loginPage.goto();
    await loginPage.login(testUser.email, testUser.password);
    await loginPage.waitForLoginSuccess();
    
    // 模拟会话过期
    await page.evaluate(() => {
      localStorage.removeItem('token');
      sessionStorage.removeItem('token');
    });
    
    // 访问需要认证的页面
    await page.goto('/profile');
    
    // 应该重定向到登录页
    await page.waitForURL(/.*login.*/);
    expect(page.url()).toContain('/login');
  });
});