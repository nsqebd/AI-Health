/**
 * API测试工具
 * 用于测试后端API连接和功能
 */

// API基础配置
const API_CONFIG = {
  baseURL: 'http://121.40.185.65:8080',
  timeout: 10000
};

/**
 * 测试API连接
 * @param {string} endpoint - API端点
 * @param {object} options - 请求选项
 * @returns {Promise} 请求结果
 */
function testAPI(endpoint, options = {}) {
  return new Promise((resolve, reject) => {
    wx.request({
      url: `${API_CONFIG.baseURL}${endpoint}`,
      method: options.method || 'GET',
      data: options.data || {},
      header: {
        'Content-Type': 'application/json',
        ...options.header
      },
      timeout: API_CONFIG.timeout,
      success: (res) => {
        console.log(`API测试成功: ${endpoint}`, res);
        resolve(res);
      },
      fail: (err) => {
        console.error(`API测试失败: ${endpoint}`, err);
        reject(err);
      }
    });
  });
}

/**
 * 测试健康检查API
 */
function testHealthCheck() {
  return testAPI('/api/v1/health');
}

/**
 * 测试用户相关API
 */
function testUserAPI() {
  return testAPI('/api/v1/users/profile');
}

/**
 * 测试聊天API
 */
function testChatAPI() {
  return testAPI('/api/v1/chat/sessions');
}

/**
 * 运行所有API测试
 */
function runAllTests() {
  console.log('开始API测试...');
  
  const tests = [
    { name: '健康检查', test: testHealthCheck },
    { name: '用户API', test: testUserAPI },
    { name: '聊天API', test: testChatAPI }
  ];

  tests.forEach(({ name, test }) => {
    test()
      .then(() => console.log(`✅ ${name}测试通过`))
      .catch(() => console.log(`❌ ${name}测试失败`));
  });
}

// 导出测试函数（小程序兼容）
if (typeof module !== 'undefined' && module.exports) {
  // Node.js环境
  module.exports = {
    testAPI,
    testHealthCheck,
    testUserAPI,
    testChatAPI,
    runAllTests,
    API_CONFIG
  };
} else {
  // 小程序环境 - 全局变量
  if (typeof wx !== 'undefined') {
    wx.testAPI = testAPI;
    wx.testHealthCheck = testHealthCheck;
    wx.testUserAPI = testUserAPI;
    wx.testChatAPI = testChatAPI;
    wx.runAllTests = runAllTests;
    wx.API_CONFIG = API_CONFIG;
    console.log('API测试工具已加载到全局wx对象');
  }
} 