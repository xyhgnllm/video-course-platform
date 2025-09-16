import { expect } from '@playwright/test';
import { waitAndClick, waitAndFill, waitForPageLoad, waitForToast } from '../utils/test-helpers.js';

export class LoginPage {
  constructor(page) {
    this.page = page;
    
    // 选择器
    this.emailInput = 'input[type="email"], input[name="email"]';
    this.passwordInput = 'input[type="password"], input[name="password"]';
    this.loginButton = 'button[type="submit"], .login-btn';
    this.registerLink = 'a[href="/register"], .register-link';
    this.forgotPasswordLink = 'a[href="/forgot-password"], .forgot-password-link';
    this.errorMessage = '.error-message, .alert-error';
    this.loadingIndicator = '.loading, .spinner';
  }
  
  // 导航到登录页
  async goto() {
    await this.page.goto('/login');
    await waitForPageLoad(this.page);
  }
  
  // 填写登录表单
  async fillLoginForm(email, password) {
    await waitAndFill(this.page, this.emailInput, email);
    await waitAndFill(this.page, this.passwordInput, password);
  }
  
  // 点击登录按钮
  async clickLogin() {
    await waitAndClick(this.page, this.loginButton);
  }
  
  // 执行登录操作
  async login(email, password) {
    await this.fillLoginForm(email, password);
    await this.clickLogin();
  }
  
  // 等待登录成功
  async waitForLoginSuccess() {
    // 等待跳转到首页或仪表板
    await this.page.waitForURL(url => 
      url.pathname === '/' || 
      url.pathname === '/dashboard' || 
      url.pathname === '/courses'
    );
    await waitForPageLoad(this.page);
  }
  
  // 等待登录失败
  async waitForLoginError() {
    await this.page.waitForSelector(this.errorMessage, { state: 'visible' });
  }
  
  // 获取错误消息
  async getErrorMessage() {
    return await this.page.textContent(this.errorMessage);
  }
  
  // 点击注册链接
  async clickRegisterLink() {
    await waitAndClick(this.page, this.registerLink);
    await this.page.waitForURL('/register');
  }
  
  // 点击忘记密码链接
  async clickForgotPasswordLink() {
    await waitAndClick(this.page, this.forgotPasswordLink);
    await this.page.waitForURL('/forgot-password');
  }
  
  // 检查页面元素是否存在
  async checkPageElements() {
    await expect(this.page.locator(this.emailInput)).toBeVisible();
    await expect(this.page.locator(this.passwordInput)).toBeVisible();
    await expect(this.page.locator(this.loginButton)).toBeVisible();
    await expect(this.page.locator(this.registerLink)).toBeVisible();
  }
  
  // 检查表单验证
  async checkFormValidation() {
    // 尝试提交空表单
    await this.clickLogin();
    
    // 检查是否显示验证错误
    const emailField = this.page.locator(this.emailInput);
    const passwordField = this.page.locator(this.passwordInput);
    
    await expect(emailField).toHaveAttribute('required');
    await expect(passwordField).toHaveAttribute('required');
  }
  
  // 测试无效邮箱格式
  async testInvalidEmailFormat() {
    await this.fillLoginForm('invalid-email', 'password123');
    await this.clickLogin();
    
    // 检查邮箱格式验证
    const emailField = this.page.locator(this.emailInput);
    const validationMessage = await emailField.evaluate(el => el.validationMessage);
    expect(validationMessage).toBeTruthy();
  }
  
  // 测试记住我功能
  async testRememberMe() {
    const rememberCheckbox = this.page.locator('input[type="checkbox"][name="remember"]');
    
    if (await rememberCheckbox.isVisible()) {
      await rememberCheckbox.check();
      await expect(rememberCheckbox).toBeChecked();
    }
  }
  
  // 检查密码可见性切换
  async testPasswordVisibility() {
    const passwordToggle = this.page.locator('.password-toggle, .show-password');
    
    if (await passwordToggle.isVisible()) {
      // 点击显示密码
      await passwordToggle.click();
      await expect(this.page.locator(this.passwordInput)).toHaveAttribute('type', 'text');
      
      // 点击隐藏密码
      await passwordToggle.click();
      await expect(this.page.locator(this.passwordInput)).toHaveAttribute('type', 'password');
    }
  }
  
  // 测试社交登录
  async testSocialLogin(provider) {
    const socialButton = this.page.locator(`[data-provider="${provider}"], .${provider}-login`);
    
    if (await socialButton.isVisible()) {
      await socialButton.click();
      // 这里可以添加对第三方登录流程的测试
    }
  }
  
  // 检查移动端适配
  async checkMobileLayout() {
    // 设置移动端视口
    await this.page.setViewportSize({ width: 375, height: 667 });
    
    // 检查移动端布局
    await expect(this.page.locator(this.emailInput)).toBeVisible();
    await expect(this.page.locator(this.passwordInput)).toBeVisible();
    await expect(this.page.locator(this.loginButton)).toBeVisible();
    
    // 检查移动端特有元素
    const mobileMenu = this.page.locator('.mobile-menu, .hamburger');
    if (await mobileMenu.isVisible()) {
      await expect(mobileMenu).toBeVisible();
    }
  }
  
  // 性能测试
  async measureLoginPerformance(email, password) {
    const startTime = Date.now();
    
    await this.login(email, password);
    await this.waitForLoginSuccess();
    
    const endTime = Date.now();
    return endTime - startTime;
  }
}