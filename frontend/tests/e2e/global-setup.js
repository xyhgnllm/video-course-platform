import { chromium } from '@playwright/test';

async function globalSetup() {
  console.log('🚀 Starting global setup...');
  
  // 启动浏览器进行初始化
  const browser = await chromium.launch();
  const context = await browser.newContext();
  const page = await context.newPage();
  
  try {
    // 等待应用启动
    console.log('⏳ Waiting for application to be ready...');
    await page.goto(process.env.BASE_URL || 'http://localhost:5173');
    await page.waitForLoadState('networkidle');
    
    // 创建测试数据
    await setupTestData(page);
    
    console.log('✅ Global setup completed');
  } catch (error) {
    console.error('❌ Global setup failed:', error);
    throw error;
  } finally {
    await browser.close();
  }
}

async function setupTestData(page) {
  console.log('📝 Setting up test data...');
  
  // 这里可以通过API或直接操作数据库来创建测试数据
  // 例如：创建测试用户、课程等
  
  try {
    // 创建测试用户
    const testUsers = [
      {
        email: 'test@example.com',
        password: 'password123',
        name: '测试用户',
        role: 'registered'
      },
      {
        email: 'vip@example.com',
        password: 'password123',
        name: 'VIP用户',
        role: 'vip'
      },
      {
        email: 'admin@example.com',
        password: 'password123',
        name: '管理员',
        role: 'admin'
      }
    ];
    
    // 通过API创建用户（如果后端支持）
    for (const user of testUsers) {
      try {
        const response = await page.request.post('/api/test/users', {
          data: user
        });
        if (response.ok()) {
          console.log(`✅ Created test user: ${user.email}`);
        }
      } catch (error) {
        console.log(`⚠️ User ${user.email} might already exist`);
      }
    }
    
    // 创建测试课程
    const testCourses = [
      {
        title: '测试课程1',
        description: '这是一个测试课程',
        price: 99.00,
        category: 'programming',
        instructor_id: 1,
        status: 'published'
      },
      {
        title: 'VIP专享课程',
        description: '这是一个VIP专享课程',
        price: 199.00,
        category: 'design',
        instructor_id: 1,
        status: 'published',
        access_level: 'vip'
      }
    ];
    
    for (const course of testCourses) {
      try {
        const response = await page.request.post('/api/test/courses', {
          data: course
        });
        if (response.ok()) {
          console.log(`✅ Created test course: ${course.title}`);
        }
      } catch (error) {
        console.log(`⚠️ Course ${course.title} might already exist`);
      }
    }
    
  } catch (error) {
    console.log('⚠️ Test data setup failed, tests will use existing data');
  }
}

export default globalSetup;