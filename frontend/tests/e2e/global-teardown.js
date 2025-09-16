async function globalTeardown() {
  console.log('🧹 Starting global teardown...');
  
  try {
    // 清理测试数据
    await cleanupTestData();
    
    console.log('✅ Global teardown completed');
  } catch (error) {
    console.error('❌ Global teardown failed:', error);
  }
}

async function cleanupTestData() {
  console.log('🗑️ Cleaning up test data...');
  
  // 这里可以清理测试过程中创建的数据
  // 注意：只清理测试数据，不要影响其他数据
  
  try {
    // 可以通过API清理测试数据
    // await fetch('/api/test/cleanup', { method: 'DELETE' });
    
    console.log('✅ Test data cleanup completed');
  } catch (error) {
    console.log('⚠️ Test data cleanup failed:', error);
  }
}

export default globalTeardown;