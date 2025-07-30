App({
  onLaunch() {
    // 小程序启动时的初始化逻辑
    console.log('健康小助手小程序启动')
    
    // 初始化用户信息
    this.initUserInfo()
    
    // 检查是否有用户画像数据
    this.initUserProfile()
    
    // 初始化聊天记录
    this.initChatHistory()
    
    // 启动使用统计自动同步
    this.startUsageStatsSync()
  },

  globalData: {
    // 用户信息
    userInfo: null,
    isLoggedIn: false,
    userID: null,
    openID: null,
    
    // 聊天弹窗状态
    chatPopupVisible: false,
    
    // 用户画像数据
    userProfile: {
      tags: [],
      basicInfo: {},
      lastUpdate: null
    },
    
    // 聊天历史记录
    chatHistory: [],
    
    // 当前页面标识
    currentPage: 'index',
    
    // 悬浮AI助手显示状态
    floatingAIVisible: true,
    
    // 是否设置为常驻聊天模式
    alwaysShowChat: false,
    
    // API基础地址 (后续配置后端地址)
    apiBaseUrl: 'https://your-api-domain.com'
  },

  // 初始化用户信息
  initUserInfo() {
    try {
      const userInfo = wx.getStorageSync('userInfo')
      const userID = wx.getStorageSync('userID')
      const openID = wx.getStorageSync('openID')
      
      if (userInfo) {
        this.globalData.userInfo = userInfo
        this.globalData.isLoggedIn = true
        this.globalData.userID = userID
        this.globalData.openID = openID
        console.log('用户信息初始化成功:', userInfo)
        console.log('用户ID:', userID)
        console.log('OpenID:', openID)
      }
    } catch (error) {
      console.error('初始化用户信息失败:', error)
    }
  },

  // 初始化用户画像
  initUserProfile() {
    try {
      const profile = wx.getStorageSync('userProfile')
      if (profile) {
        this.globalData.userProfile = profile
      }
    } catch (error) {
      console.error('获取用户画像失败:', error)
    }
  },

  // 保存用户画像到本地存储
  saveUserProfile(profile) {
    try {
      this.globalData.userProfile = profile
      wx.setStorageSync('userProfile', profile)
    } catch (error) {
      console.error('保存用户画像失败:', error)
    }
  },

  // 更新聊天弹窗状态
  updateChatPopupState(visible) {
    this.globalData.chatPopupVisible = visible
  },

  // 启动使用统计自动同步
  startUsageStatsSync() {
    try {
      const { usageStatsManager } = require('./utils/usage-stats.js')
      usageStatsManager.startAutoSync()
      console.log('使用统计自动同步已启动')
    } catch (error) {
      console.error('启动使用统计同步失败:', error)
    }
  },

  // 添加聊天记录
  addChatMessage(message) {
    const messageWithTime = {
      ...message,
      timestamp: Date.now()
    }
    
    this.globalData.chatHistory.push(messageWithTime)
    
    // 保存到本地存储
    try {
      wx.setStorageSync('chatHistory', this.globalData.chatHistory)
    } catch (error) {
      console.error('保存聊天记录失败:', error)
    }
  },

  // 初始化聊天记录
  initChatHistory() {
    try {
      const chatHistory = wx.getStorageSync('chatHistory') || []
      this.globalData.chatHistory = chatHistory
    } catch (error) {
      console.error('初始化聊天记录失败:', error)
    }
  }
}) 