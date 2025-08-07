
const { usageStatsManager } = require('../../utils/usage-stats.js')

// 引入API配置
const api = require('../../config/api.js')

Page({
  data: {
    // 用户信息
    userInfo: {
      avatarUrl: '',
      nickName: '健康用户',
      gender: 0, // 0:未知 1:男 2:女
      province: '',
      city: '',
      country: ''
    },
    
    // 使用统计
    usageStats: {
      chatCount: 0,
      dietAnalysisCount: 0,
      tcmAnalysisCount: 0,
      exerciseRecords: 0,
      loginDays: 1
    },
    
    // 健康档案信息
    healthProfile: {
      height: '',
      weight: '',
      age: '',
      healthGoal: '',
      exerciseFrequency: '',
      dietPreference: '',
      sleepQuality: '',
      stressLevel: '',
      smoking: '',
      drinking: '',
      workType: ''
    },
    
    // 健康标签
    healthTags: [],
    
    // 设置选项
    settings: {
      messageNotify: true,
      healthReminder: true,
      dataSync: true,
      privacyMode: false
    },
    
    // 功能列表
    functionList: [
      {
        id: 'usage-history',
        icon: '📊',
        title: '使用记录',
        desc: '查看历史分析记录',
        color: '#07c160'
      },
      {
        id: 'help-center',
        icon: '❓',
        title: '帮助中心',
        desc: '使用指南和常见问题',
        color: '#a0a0a0'
      },
      {
        id: 'about',
        icon: 'ℹ️',
        title: '关于我们',
        desc: '了解健康小助手',
        color: '#fd79a8'
      }
    ],
    
    showEditProfile: false,
    editingField: '',
    editingValue: '',
    showEditNameModal: false,
    editingName: ''
  },

  onLoad: function (options) {
    console.log('User center page loaded');
    wx.setNavigationBarTitle({
      title: '健康小助手'
    });
    

    
    this.loadUserData();
    this.loadUsageStats();
    this.loadHealthProfile();
  },

  onShow: function () {
    // 每次显示时刷新数据
    this.loadUserData();
    this.loadUsageStats();
    this.loadHealthProfile();
  },

  // 加载用户数据
  async loadUserData() {
    try {
      // 加载用户基本信息
      const savedUserInfo = wx.getStorageSync('userInfo')
      if (savedUserInfo) {
        this.setData({
          userInfo: { ...this.data.userInfo, ...savedUserInfo }
        })
      }
      
      // 从后端获取最新的用户信息
      const userID = this.getUserID()
      if (userID && userID !== 'null') {
        await this.loadUserFromBackend(userID)
      }
      
      // 加载设置
      const savedSettings = wx.getStorageSync('userSettings')
      if (savedSettings) {
        this.setData({
          settings: { ...this.data.settings, ...savedSettings }
        })
      }
      
    } catch (error) {
      console.error('加载用户数据失败:', error)
    }
  },

  // 从后端获取用户信息
  async loadUserFromBackend(userID) {
    try {
      const response = await this.getUserInfo(userID)
      if (response.success && response.data) {
        const userData = response.data
        const userInfo = {
          nickName: userData.nickname || '健康用户',
          avatarUrl: userData.avatar || this.data.userInfo.avatarUrl,
          openId: userData.open_id || '',
          userId: userData.user_id || userID
        }
        
        this.setData({
          userInfo: { ...this.data.userInfo, ...userInfo }
        })
        
        console.log('从后端加载用户信息成功:', userData)
      }
    } catch (error) {
      console.error('从后端加载用户信息失败:', error)
    }
  },

  // 获取用户ID
  getUserID() {
    const app = getApp()
    return app.globalData.userID || wx.getStorageSync('userID') || null
  },

  // 调用获取用户信息API
  async getUserInfo(userID) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: api.baseURL + '/api/v1/user/get',
        method: 'POST',
        data: {
          user_id: userID
        },
        header: {
          'Content-Type': 'application/json'
        },
        success: (res) => {
          if (res.statusCode === 200) {
            resolve(res.data)
          } else {
            reject(new Error(`请求失败: ${res.statusCode}`))
          }
        },
        fail: (err) => {
          reject(err)
        }
      })
    })
  },



  // 加载使用统计
  async loadUsageStats() {
    try {
      // 从后端获取最新数据
      const stats = await usageStatsManager.getLatestStats()
      
      const usageStats = {
        chatCount: stats.chatCount,
        dietAnalysisCount: stats.dietAnalysisCount,
        exerciseRecords: stats.exerciseRecords,
        tcmAnalysisCount: stats.tcmAnalysisCount,
        loginDays: this.calculateLoginDays()
      };
      
      console.log('使用统计数据:', usageStats);
      this.setData({
        usageStats: usageStats
      });
    } catch (error) {
      console.error('加载使用统计失败:', error);
      // 如果出错，使用默认值
      const stats = {
        chatCount: 0,
        dietAnalysisCount: 0,
        exerciseRecords: 0,
        tcmAnalysisCount: 0,
        loginDays: this.calculateLoginDays()
      };
      
      this.setData({
        usageStats: stats
      });
    }
  },

  // 计算登录天数
  calculateLoginDays: function(firstLoginDateStr) {
    let firstLoginDate;
    
    if (firstLoginDateStr) {
      // 使用后端返回的首次登录日期
      firstLoginDate = new Date(firstLoginDateStr);
    } else {
      // 使用本地存储的首次登录日期
      const localFirstLoginDate = wx.getStorageSync('firstLoginDate');
      if (!localFirstLoginDate) {
      const today = new Date().toDateString();
      wx.setStorageSync('firstLoginDate', today);
      return 1;
      }
      firstLoginDate = new Date(localFirstLoginDate);
    }
    
    const today = new Date();
    const timeDiff = today.getTime() - firstLoginDate.getTime();
    const daysDiff = Math.ceil(timeDiff / (1000 * 3600 * 24));
    return Math.max(1, daysDiff);
  },

  // 处理头像选择 - 使用微信官方头像选择器
  onChooseAvatar: function(e) {
    console.log('头像选择事件:', e);
    
    try {
      const { avatarUrl } = e.detail;
      
      if (!avatarUrl) {
        console.error('头像URL为空');
        wx.showToast({
          title: '头像选择失败，请重试',
          icon: 'none'
        });
        return;
      }
      
      // 更新用户信息
      this.updateUserInfo('avatarUrl', avatarUrl);
      
      // 同步更新主页面头像
      wx.setStorageSync('userAvatar', avatarUrl);
      
      wx.showToast({
        title: '头像更新成功',
        icon: 'success'
      });
    } catch (error) {
      console.error('头像选择处理失败:', error);
      wx.showToast({
        title: '头像选择失败，请重试',
        icon: 'none'
      });
    }
  },

  // 从相册选择头像
  chooseImageFromAlbum: function() {
    wx.chooseImage({
      count: 1,
      sourceType: ['album'],
      success: (res) => {
        const avatarUrl = res.tempFilePaths[0];
        this.updateUserInfo('avatarUrl', avatarUrl);
        // 同步更新主页面头像
        wx.setStorageSync('userAvatar', avatarUrl);
      }
    });
  },

  // 拍照选择头像
  chooseImageFromCamera: function() {
    wx.chooseImage({
      count: 1,
      sourceType: ['camera'],
      success: (res) => {
        const avatarUrl = res.tempFilePaths[0];
        this.updateUserInfo('avatarUrl', avatarUrl);
        // 同步更新主页面头像
        wx.setStorageSync('userAvatar', avatarUrl);
      }
    });
  },

  // 使用默认头像
  useDefaultAvatar: function() {
    const defaultAvatar = 'https://mmbiz.qpic.cn/mmbiz/icTdbqWNOwNRna42FI242Lcia07jQodd2FJGIYQfG0LAJGFxM4FbnQP6yfMxBgJ0F3YRqJCJ1aPAK2dQagdusBZg/0';
    this.updateUserInfo('avatarUrl', defaultAvatar);
    // 同步更新主页面头像
    wx.setStorageSync('userAvatar', defaultAvatar);
  },

  // 编辑用户信息
  editUserInfo: function(e) {
    const { field } = e.currentTarget.dataset;
    const currentValue = this.data.userInfo[field] || '';
    
    this.setData({
      showEditProfile: true,
      editingField: field,
      editingValue: currentValue
    });
  },

  // 更新用户信息
  updateUserInfo: function(field, value) {
    const userInfo = { ...this.data.userInfo };
    userInfo[field] = value;
    
    this.setData({ userInfo });
    
    // 保存到本地存储
    wx.setStorageSync('userInfo', userInfo);
    
    wx.showToast({
      title: '更新成功',
      icon: 'success'
    });
  },

  // 功能点击处理
  handleFunctionTap: function(e) {
    const { id } = e.currentTarget.dataset;
    
    switch (id) {
      case 'usage-history':
        this.goToUsageHistory();
        break;
      case 'help-center':
        this.goToHelpCenter();
        break;
      case 'about':
        this.goToAbout();
        break;
      default:
        wx.showToast({
          title: '功能开发中...',
          icon: 'none'
        });
    }
  },



  // 跳转到使用记录
  goToUsageHistory: function() {
    wx.navigateTo({
      url: '/pages/usage-history/usage-history'
    });
  },

  // 跳转到帮助中心
  goToHelpCenter: function() {
    wx.showToast({
      title: '功能开发中...',
      icon: 'none'
    });
  },

  // 跳转到关于我们
  goToAbout: function() {
    wx.showModal({
      title: '关于健康小助手',
      content: '健康小助手是一款专注于个人健康管理的AI助手应用，为您提供智能饮食推荐、运动指导、健康咨询等服务。\n\n版本：v1.0.0',
      showCancel: false,
      confirmText: '知道了'
    });
  },

  // 退出登录
  logout: function() {
    wx.showModal({
      title: '确认退出',
      content: '退出登录后需要重新授权，确定要退出吗？',
      success: (res) => {
        if (res.confirm) {
          // 清除用户数据
          wx.removeStorageSync('userInfo');
          wx.removeStorageSync('hasVisited');
          wx.removeStorageSync('userAvatar');
          
          wx.showToast({
            title: '已退出登录',
            icon: 'success'
          });
          
          // 返回首页
          setTimeout(() => {
            wx.reLaunch({
              url: '/pages/index/index'
            });
          }, 1500);
        }
      }
    });
  },

  // 重置统计数据
  resetStats() {
    wx.showModal({
      title: '确认重置',
      content: '确定要重置所有使用统计数据吗？',
      success: async (res) => {
        if (res.confirm) {
          usageStatsManager.resetStats()
          await this.loadUsageStats()
          wx.showToast({
            title: '统计数据已重置',
            icon: 'success'
          })
        }
      }
    })
  },

  // 查看统计数据详情
  async viewStatsDetail() {
    try {
      // 从后端获取最新数据
      await usageStatsManager.syncFromBackend()
      const stats = usageStatsManager.getStats()
      
      const lastChatTimeStr = stats.lastChatTime > 0 ? new Date(stats.lastChatTime).toLocaleString() : '无'
      
      wx.showModal({
        title: '统计数据详情',
        content: `AI对话: ${stats.chatCount}\n饮食分析: ${stats.dietAnalysisCount}\n中医分析: ${stats.tcmAnalysisCount}\n运动分析: ${stats.exerciseRecords}\n最后对话时间: ${lastChatTimeStr}`,
        showCancel: false,
        confirmText: '确定'
      })
    } catch (error) {
      console.error('获取统计数据详情失败:', error)
      wx.showToast({
        title: '获取数据失败',
        icon: 'none'
      })
    }
  },

  // 设置测试用户ID
  setTestUserID() {
    const testUserID = 'a7fa210a-5b29-45a5-9c7f-6124f76be7a5'
    wx.setStorageSync('userID', testUserID)
    const app = getApp()
    app.globalData.userID = testUserID
    
    wx.showToast({
      title: '测试用户ID已设置',
      icon: 'success'
    })
    
    console.log('设置测试用户ID:', testUserID)
  },

  // 加载健康档案数据
  async loadHealthProfile() {
    try {
      const userID = this.getUserID()
      if (!userID || userID === 'null') {
        console.log('用户ID不存在，跳过加载健康档案')
        return
      }

      // 从本地存储加载健康档案
      const savedProfile = wx.getStorageSync('healthProfile')
      if (savedProfile) {
        this.setData({
          healthProfile: { ...this.data.healthProfile, ...savedProfile }
        })
      }

      // 从后端获取健康档案
      await this.loadHealthProfileFromBackend(userID)
      
      // 加载健康标签
      await this.loadHealthTags(userID)
      
    } catch (error) {
      console.error('加载健康档案失败:', error)
    }
  },

  // 从后端加载健康档案
  async loadHealthProfileFromBackend(userID) {
    try {
      // 获取用户基本信息（包含身高、体重、年龄）
      const userResponse = await this.getUserInfo(userID)
      
      if (userResponse.success && userResponse.data) {
        const userData = userResponse.data
        
        // 获取健康档案信息
        const healthResponse = await this.fetchHealthProfileFromAPI(userID)
        
        // 处理身高和体重数据，去除单位
        let height = userData.height || ''
        let weight = userData.weight || ''
        
        if (height && typeof height === 'string') {
          height = height.replace('cm', '').replace('CM', '').trim()
        }
        if (weight && typeof weight === 'string') {
          weight = weight.replace('kg', '').replace('KG', '').trim()
        }
        
        let healthProfile = {
          height: height,
          weight: weight,
          age: userData.age || '',
          healthGoal: '',
          exerciseFrequency: '',
          dietPreference: '',
          sleepQuality: '',
          stressLevel: '',
          smoking: '',
          drinking: '',
          workType: ''
        }
        
        if (healthResponse.success && healthResponse.data) {
          const healthData = healthResponse.data
          
          // 使用数据库中的值
          healthProfile.healthGoal = healthData.health_goal || ''
          healthProfile.exerciseFrequency = healthData.exercise_frequency || ''
          healthProfile.dietPreference = healthData.diet_preference || ''
          healthProfile.sleepQuality = healthData.sleep_quality || ''
          healthProfile.stressLevel = healthData.stress_level || ''
          healthProfile.smoking = healthData.smoking || ''
          healthProfile.drinking = healthData.drinking || ''
          healthProfile.workType = healthData.work_type || ''
        }
        
        this.setData({
          healthProfile: { ...this.data.healthProfile, ...healthProfile }
        })
        
        // 保存到本地存储
        wx.setStorageSync('healthProfile', healthProfile)
        
        console.log('从后端加载健康档案成功')
      }
    } catch (error) {
      console.error('从后端加载健康档案失败:', error)
    }
  },

  // 调用获取健康档案API
  async fetchHealthProfileFromAPI(userID) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: api.baseURL + '/api/v1/health-profile/get',
        method: 'POST',
        data: {
          user_id: userID
        },
        header: {
          'Content-Type': 'application/json'
        },
        success: (res) => {
          if (res.statusCode === 200) {
            resolve(res.data)
          } else {
            reject(new Error(`请求失败: ${res.statusCode}`))
          }
        },
        fail: (err) => {
          reject(err)
        }
      })
    })
  },

  // 加载健康标签
  async loadHealthTags(userID) {
    try {
      const response = await new Promise((resolve, reject) => {
        wx.request({
          url: api.baseURL + '/api/v1/health-tags/get',
          method: 'POST',
          data: { user_id: userID },
          success: resolve,
          fail: reject
        })
      })

      if (response.data.success && response.data.data) {
        const tags = response.data.data.tags || []
        this.setData({
          healthTags: tags
        })
        
        console.log('加载健康标签成功:', tags)
      }
    } catch (error) {
      console.error('加载健康标签失败:', error)
    }
  },

  // 查看健康档案详情
  viewHealthProfileDetail() {
    wx.navigateTo({
      url: '/pages/health-profile/health-profile'
    });
  },

  // 编辑用户名相关方法
  editUserName() {
    this.setData({
      showEditNameModal: true,
      editingName: this.data.userInfo.nickName || ''
    });
  },

  onNameInput(e) {
    this.setData({
      editingName: e.detail.value
    });
  },

  cancelEditName() {
    this.setData({
      showEditNameModal: false,
      editingName: ''
    });
  },

  async confirmEditName() {
    const newName = this.data.editingName.trim();
    
    if (!newName) {
      wx.showToast({
        title: '昵称不能为空',
        icon: 'none'
      });
      return;
    }

    if (newName.length > 20) {
      wx.showToast({
        title: '昵称长度不能超过20个字符',
        icon: 'none'
      });
      return;
    }

    try {
      const userID = this.getUserID();
      
      // 调用后端API更新用户昵称
      const response = await api.updateUserNickname(userID, newName);
      
      if (response.success) {
        // 更新本地数据
        this.setData({
          'userInfo.nickName': newName,
          showEditNameModal: false,
          editingName: ''
        });

        wx.showToast({
          title: '昵称修改成功',
          icon: 'success'
        });
      } else {
        throw new Error(response.message || '修改失败');
      }
    } catch (error) {
      console.error('修改昵称失败:', error);
      wx.showToast({
        title: '修改失败，请重试',
        icon: 'none'
      });
    }
  },

  // 导航到主界面
  navigateToIndex: function() {
    wx.navigateBack({
      delta: 1
    });
  },

  // 导航到个人中心（当前页面）
  navigateToUserCenter: function() {
    // 已经在个人中心，不需要跳转
    console.log('当前已在个人中心');
  }

}); 