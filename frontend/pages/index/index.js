const app = getApp()

Page({
  data: {
    // 用户头像相关
    userAvatar: 'https://mmbiz.qpic.cn/mmbiz/icTdbqWNOwNRna42FI242Lcia07jQodd2FJGIYQfG0LAJGFxM4FbnQP6yfMxBgJ0F3YRqJCJ1aPAK2dQagdusBZg/0',
    aiAvatar: 'https://thirdwx.qlogo.cn/mmopen/vi_32/Q0j4TwGTfTKsz8jkic0hgJvrVdIGlIibVaDWxNhUlqiaDJ3lGcPoJRW8QUXWOV4xYr3rF3KqMWlCNNf5SHvf5R6Hw/132',
    
    // 虚拟人物相关
    characterAvatar: '/images/doctor.png',
    aiGreeting: '嗨！我是小巧～',
    greetingIndex: 0,
    greetings: [
              '嗨！我是小巧～',
      '今天也要保持健康哦！😊',
      '有健康问题尽管问我～',
      '一起制定健康计划吧！',
      '让我守护您的健康～💪'
    ],
    
    // 健康数据概览
    todaySteps: 0,
    caloriesBurned: 0,
    todayCalories: 0,
    targetCalories: 2000,
    currentFeeling: '',
    feelingIcon: '❓',
    feelingSuggestion: '请填写身体感受',
    
    // 健康打卡数据
    isCheckedIn: false,
    checkinIcon: '📅',
    checkinStatus: '未打卡',
    checkinDesc: '今日还未打卡',
    checkinHint: '点击打卡',
    monthlyCheckins: 0,
    
    // 健康小tips数据
    currentTip: '每天喝8杯水，保持身体水分充足',
    tipIndex: 0,
    healthTips: [
      '每天喝8杯水，保持身体水分充足',
      '适当运动30分钟，增强体质',
      '均衡饮食，多吃蔬菜水果',
      '保持充足睡眠，提高免疫力',
      '定期体检，预防疾病',
      '保持良好心情，身心健康',
      '注意用眼卫生，保护视力',
      '戒烟限酒，健康生活'
    ],
    
    // 聊天相关
    chatVisible: false,
    
    // 悬浮AI助手
    floatingAIVisible: false,
    
    // 首次登录标识
    isFirstLogin: false,

    // 底部导航栏显示状态
    showBottomNav: true,

    // 日历相关
    showCalendar: false,
    calendarData: [],
    currentYear: 0,
    currentMonth: 0,

    // 身体感受弹窗
    showFeelingPopup: false,
    
    // 引导相关
    showGuide: false,
    guideStep: 0
  },

  // 定时器ID存储
  greetingTimer: null,
  tipsTimer: null,
  firstLoginTimer: null,
  guideTimer: null,

  onLoad: function (options) {
    console.log('Index page loaded');
    
    // 检查登录状态
    this.checkLoginStatus();
    
    // 初始化页面
    this.loadUserAvatar();
    this.startGreetingRotation();
    this.initHealthData();
    this.startTipsRotation();
    this.getWeChatSteps(); // 获取微信运动数据
    
    // 延迟检查首次登录
    setTimeout(() => {
      this.checkFirstLogin();
    }, 100);
    

    
    // 检查是否需要显示引导
    this.checkGuideStatus();
    
    // 添加调试信息
    console.log('页面数据:', this.data);
    console.log('页面加载完成');
  },



  onShow: function () {
    console.log('Index page shown');
    this.setData({
      floatingAIVisible: !this.data.chatVisible
    });
    
    // 刷新用户头像
    this.loadUserAvatar();
    // 刷新健康数据
    this.initHealthData();
    
    // 更新今日摄入热量显示
    this.updateTodayCaloriesDisplay();
  },

  onReady: function () {
    console.log('Index page ready');
  },

  // 检查登录状态
  checkLoginStatus: function() {
    const userInfo = wx.getStorageSync('userInfo');
    const hasVisited = wx.getStorageSync('hasVisited');
    
    // 如果没有用户信息或未访问过，跳转到登录页面
    if (!userInfo || !hasVisited) {
      console.log('用户未登录，跳转到登录页面');
      wx.reLaunch({
        url: '/pages/login/login'
      });
      return;
    }
    
    console.log('用户已登录，继续使用');
  },



  // 检查是否首次登录
  checkFirstLogin: function() {
    try {
      const hasVisited = wx.getStorageSync('hasVisited');
      if (!hasVisited) {
        // 首次登录
        this.setData({
          isFirstLogin: true
        });
        
        // 标记已访问
        wx.setStorageSync('hasVisited', true);
        
        // 2秒后自动弹出聊天窗口
        this.firstLoginTimer = setTimeout(() => {
          this.showChatPopup();
        }, 2000);
      }
    } catch (error) {
      console.error('检查首次登录失败:', error);
    }
  },

  // 检查是否需要显示引导
  checkGuideStatus: function() {
    try {
      const guideCompleted = wx.getStorageSync('guideCompleted');
      const hasVisited = wx.getStorageSync('hasVisited');
      
      // 如果是首次登录且引导未完成，显示引导
      if (hasVisited && !guideCompleted) {
        console.log('显示引导页面');
        this.setData({
          showGuide: true,
          guideStep: 0
        });
      } else {
        console.log('引导已完成或不需要显示');
      }
    } catch (error) {
      console.error('检查引导状态失败:', error);
    }
  },

  // 引导完成回调
  onGuideComplete: function() {
    console.log('引导完成');
    this.setData({
      showGuide: false
    });
  },

  // 导航到主界面（当前页面）
  navigateToIndex: function() {
    // 已经在主界面，不需要跳转
    console.log('当前已在主界面');
  },

  // 导航到个人中心
  navigateToUserCenter: function() {
    wx.navigateTo({
      url: '/pages/user-center/user-center'
    });
  },

  // 开始问候语轮播
  startGreetingRotation: function() {
    // 清理之前的定时器
    if (this.greetingTimer) {
      clearInterval(this.greetingTimer);
    }
    
    this.greetingTimer = setInterval(() => {
      const nextIndex = (this.data.greetingIndex + 1) % this.data.greetings.length;
      this.setData({
        greetingIndex: nextIndex,
        aiGreeting: this.data.greetings[nextIndex]
      });
    }, 4000); // 每4秒切换一次问候语
  },

  // 开始健康小tips轮播
  startTipsRotation: function() {
    // 清理之前的定时器
    if (this.tipsTimer) {
      clearInterval(this.tipsTimer);
    }
    
    this.tipsTimer = setInterval(() => {
      const nextIndex = (this.data.tipIndex + 1) % this.data.healthTips.length;
      this.setData({
        tipIndex: nextIndex,
        currentTip: this.data.healthTips[nextIndex]
      });
    }, 5000); // 每5秒切换一次健康小tips
  },

  // 加载用户头像
  loadUserAvatar: function() {
    try {
      // 优先从用户信息中获取头像
      const userInfo = wx.getStorageSync('userInfo');
      if (userInfo && userInfo.avatarUrl) {
        this.setData({
          userAvatar: userInfo.avatarUrl
        });
        return;
      }
      
      // 其次从单独保存的头像中获取
      const savedAvatar = wx.getStorageSync('userAvatar');
      if (savedAvatar) {
        this.setData({
          userAvatar: savedAvatar
        });
        return;
      }
      
      // 如果都没有，使用默认头像
      this.setData({
        userAvatar: 'https://mmbiz.qpic.cn/mmbiz/icTdbqWNOwNRna42FI242Lcia07jQodd2FJGIYQfG0LAJGFxM4FbnQP6yfMxBgJ0F3YRqJCJ1aPAK2dQagdusBZg/0'
      });
    } catch (error) {
      console.error('加载用户头像失败:', error);
    }
  },

  // 跳转到用户中心
  showAvatarActionSheet: function() {
    wx.navigateTo({
      url: '/pages/user-center/user-center'
    });
  },



  // 开始AI聊天
  startAIChat: function() {
    this.showChatPopup();
  },

  // 显示聊天弹窗
  showChatPopup: function() {
    console.log('Showing chat popup');
    this.setData({
      chatVisible: true,
      floatingAIVisible: false,
      showBottomNav: false // 隐藏底部导航栏
    });
  },

  // 关闭聊天弹窗
  closeChatPopup: function() {
    console.log('Closing chat popup');
    this.setData({
      chatVisible: false,
      floatingAIVisible: true,
      showBottomNav: true // 显示底部导航栏
    });
  },

  // 切换粘性模式
  toggleStickyMode: function(e) {
    console.log('Toggle sticky mode:', e.detail);
    const { isSticky } = e.detail;
    this.setData({
      floatingAIVisible: !isSticky
    });
  },

  // 处理饮食推荐
  handleDietRecommend: function() {
    wx.navigateTo({
      url: '/pages/diet/diet'
    });
  },

  // 处理运动指导
  handleExerciseGuide: function() {
    wx.navigateTo({
      url: '/pages/tools/tools'
    });
  },

  // 处理中医功能
  handleTCMFeature: function() {
    wx.navigateTo({
      url: '/pages/tcm/tcm'
    });
  },

  // 初始化健康数据
  initHealthData: function() {
    try {
      const healthData = wx.getStorageSync('healthData');
      
      // 获取今日摄入热量
      const today = new Date().toDateString()
      const dailyCalories = wx.getStorageSync('dailyCalories') || {}
      const todayCalories = dailyCalories[today] || 0
      
      if (healthData) {
        this.setData({
          todaySteps: healthData.todaySteps || 0,
          caloriesBurned: healthData.caloriesBurned || 0,
          todayCalories: todayCalories, // 使用今日实际摄入热量
          currentFeeling: healthData.currentFeeling || '',
          feelingIcon: this.getFeelingIcon(healthData.currentFeeling || ''),
          feelingSuggestion: healthData.feelingSuggestion || '请填写身体感受',
          isCheckedIn: healthData.isCheckedIn || false,
          checkinStatus: healthData.checkinStatus || '未打卡',
          checkinDesc: healthData.checkinDesc || '今日还未打卡',
          monthlyCheckins: healthData.monthlyCheckins || 0,
          checkinDates: healthData.checkinDates || [] // 初始化打卡日期数组
        });
        
        // 检查今日打卡状态
        this.checkTodayCheckin();
      } else {
        // 如果健康数据不存在，设置默认值
        this.setData({
          todaySteps: 0,
          caloriesBurned: 0,
          todayCalories: todayCalories, // 使用今日实际摄入热量
          currentFeeling: '',
          feelingIcon: '❓',
          feelingSuggestion: '请填写身体感受',
          isCheckedIn: false,
          checkinStatus: '未打卡',
          checkinDesc: '今日还未打卡',
          monthlyCheckins: 0,
          checkinDates: [] // 初始化打卡日期数组
        });
      }
    } catch (error) {
      console.error('初始化健康数据失败:', error);
    }
  },

  // 获取心情图标
  getFeelingIcon: function(feeling) {
    if (!feeling) {
      return '❓';
    }
    switch (feeling) {
      case '良好':
        return '😊';
      case '一般':
        return '😐';
      case '不佳':
        return '😕';
      case '较差':
        return '😞';
      default:
        return '❓';
    }
  },

  // 更新今日摄入热量显示
  updateTodayCaloriesDisplay: function() {
    try {
      const today = new Date().toDateString()
      const dailyCalories = wx.getStorageSync('dailyCalories') || {}
      const todayCalories = dailyCalories[today] || 0
      
      this.setData({
        todayCalories: todayCalories
      })
      
      console.log('今日摄入热量已更新显示:', todayCalories)
    } catch (error) {
      console.error('更新今日摄入热量显示失败:', error)
    }
  },

  // 处理身体感受选择
  handleFeelingSelect: function() {
    this.setData({
      showFeelingPopup: true
    });
  },

  // 选择身体感受
  selectFeeling: function(e) {
    const feeling = e.currentTarget.dataset.feeling;
    const feelings = {
      '良好': { icon: '😊', suggestion: '继续保持健康状态' },
      '一般': { icon: '😐', suggestion: '注意休息，适当运动' },
      '不佳': { icon: '😕', suggestion: '建议进行中医调理' },
      '较差': { icon: '😞', suggestion: '需要专业健康指导' }
    };

    const selectedFeeling = feelings[feeling];
    
    this.setData({
      currentFeeling: feeling,
      feelingIcon: selectedFeeling.icon,
      feelingSuggestion: selectedFeeling.suggestion,
      showFeelingPopup: false
    });

    // 保存到本地存储
    try {
      const healthData = wx.getStorageSync('healthData') || {};
      healthData.currentFeeling = feeling;
      healthData.feelingSuggestion = selectedFeeling.suggestion;
      wx.setStorageSync('healthData', healthData);
    } catch (error) {
      console.error('保存身体感受失败:', error);
    }

    // 如果选择不佳或较差，引导到中医功能
    if (feeling === '不佳' || feeling === '较差') {
      wx.showModal({
        title: '健康提醒',
        content: '检测到您身体状态不佳，建议使用中医调理功能进行专业指导',
        confirmText: '去调理',
        cancelText: '稍后',
        success: (modalRes) => {
          if (modalRes.confirm) {
            this.handleTCMFeature();
          }
        }
      });
    }
  },

  // 关闭身体感受弹窗
  closeFeelingPopup: function() {
    this.setData({
      showFeelingPopup: false
    });
  },

  // 获取微信运动数据
  getWeChatSteps: function() {
    // 获取微信运动数据
    wx.getWeRunData({
      success: (res) => {
        console.log('微信运动数据:', res);
        // 这里需要解密数据，实际应用中需要后端配合
        // 暂时使用模拟数据
        this.updateStepsData();
      },
      fail: (err) => {
        console.log('获取微信运动数据失败:', err);
        // 如果获取失败，使用模拟数据
        this.updateStepsData();
      }
    });
  },

  // 更新步数数据（模拟数据，实际应该从设备或服务器获取）
  updateStepsData: function() {
    // 模拟步数数据，实际应用中应该从设备传感器或服务器获取
    const mockSteps = Math.floor(Math.random() * 8000) + 2000; // 2000-10000步
    const mockCaloriesBurned = Math.floor(mockSteps * 0.04); // 每步约0.04卡路里
    
    this.setData({
      todaySteps: mockSteps,
      caloriesBurned: mockCaloriesBurned
    });

    // 保存到本地存储
    try {
      const healthData = wx.getStorageSync('healthData') || {};
      healthData.todaySteps = mockSteps;
      healthData.caloriesBurned = mockCaloriesBurned;
      wx.setStorageSync('healthData', healthData);
    } catch (error) {
      console.error('保存步数数据失败:', error);
    }
  },

  // 更新热量摄入数据
  updateCaloriesData: function(calories) {
    this.setData({
      todayCalories: calories
    });

    // 保存到本地存储
    try {
      const healthData = wx.getStorageSync('healthData') || {};
      healthData.todayCalories = calories;
      wx.setStorageSync('healthData', healthData);
    } catch (error) {
      console.error('保存热量数据失败:', error);
    }
  },

  // 处理健康打卡
  handleCheckin: function() {
    const today = new Date().toDateString();
    const lastCheckinDate = wx.getStorageSync('lastCheckinDate');
    
    if (!this.data.isCheckedIn) {
      // 首次打卡
      const monthlyCheckins = (this.data.monthlyCheckins || 0) + 1;
      
      this.setData({
        isCheckedIn: true,
        checkinStatus: '✅ 已打卡',
        checkinDesc: '今日已打卡',
        checkinHint: '点击查看记录',
        monthlyCheckins: monthlyCheckins
      });

      // 保存打卡数据
      try {
        const healthData = wx.getStorageSync('healthData') || {};
        healthData.isCheckedIn = true;
        healthData.checkinStatus = '✅ 已打卡';
        healthData.checkinDesc = '今日已打卡';
        healthData.monthlyCheckins = monthlyCheckins;
        healthData.lastCheckinDate = today;
        
        // 保存打卡日期到数组
        const checkinDates = healthData.checkinDates || [];
        const todayStr = new Date().toISOString().split('T')[0]; // YYYY-MM-DD格式
        if (!checkinDates.includes(todayStr)) {
          checkinDates.push(todayStr);
          healthData.checkinDates = checkinDates;
        }
        
        wx.setStorageSync('healthData', healthData);
      } catch (error) {
        console.error('保存打卡数据失败:', error);
      }

      wx.showToast({
        title: '打卡成功！',
        icon: 'success'
      });
    } else {
      // 已打卡，显示自定义日历
      this.showCheckinCalendar();
    }
  },

  // 显示打卡日历
  showCheckinCalendar: function() {
    const currentDate = new Date();
    const year = currentDate.getFullYear();
    const month = currentDate.getMonth();
    
    // 获取本月打卡日期
    const healthData = wx.getStorageSync('healthData') || {};
    const checkinDates = healthData.checkinDates || [];
    
    // 生成日历数据
    const calendarData = this.generateCalendarData(year, month, checkinDates);
    
    this.setData({
      showCalendar: true,
      calendarData: calendarData,
      currentYear: year,
      currentMonth: month
    });
  },

  // 上个月
  prevMonth: function() {
    let newYear = this.data.currentYear;
    let newMonth = this.data.currentMonth - 1;
    
    if (newMonth < 0) {
      newMonth = 11;
      newYear--;
    }
    
    const healthData = wx.getStorageSync('healthData') || {};
    const checkinDates = healthData.checkinDates || [];
    const calendarData = this.generateCalendarData(newYear, newMonth, checkinDates);
    
    this.setData({
      currentYear: newYear,
      currentMonth: newMonth,
      calendarData: calendarData
    });
  },

  // 下个月
  nextMonth: function() {
    let newYear = this.data.currentYear;
    let newMonth = this.data.currentMonth + 1;
    
    if (newMonth > 11) {
      newMonth = 0;
      newYear++;
    }
    
    const healthData = wx.getStorageSync('healthData') || {};
    const checkinDates = healthData.checkinDates || [];
    const calendarData = this.generateCalendarData(newYear, newMonth, checkinDates);
    
    this.setData({
      currentYear: newYear,
      currentMonth: newMonth,
      calendarData: calendarData
    });
  },

  // 生成日历数据
  generateCalendarData: function(year, month, checkinDates) {
    const firstDay = new Date(year, month, 1);
    const lastDay = new Date(year, month + 1, 0);
    const startDate = new Date(firstDay);
    startDate.setDate(startDate.getDate() - firstDay.getDay());
    
    const calendar = [];
    const currentDate = new Date(startDate);
    
    for (let week = 0; week < 6; week++) {
      const weekData = [];
      for (let day = 0; day < 7; day++) {
        const dateStr = currentDate.toISOString().split('T')[0];
        const isCurrentMonth = currentDate.getMonth() === month;
        const isCheckedIn = checkinDates.includes(dateStr);
        const isToday = dateStr === new Date().toISOString().split('T')[0];
        
        weekData.push({
          date: currentDate.getDate(),
          dateStr: dateStr,
          isCurrentMonth: isCurrentMonth,
          isCheckedIn: isCheckedIn,
          isToday: isToday
        });
        
        currentDate.setDate(currentDate.getDate() + 1);
      }
      calendar.push(weekData);
    }
    
    return calendar;
  },

  // 关闭日历
  closeCalendar: function() {
    this.setData({
      showCalendar: false
    });
  },

  // 阻止事件冒泡
  stopPropagation: function() {
    // 阻止事件冒泡，防止点击日历内容时关闭弹窗
  },

  // 检查今日是否已打卡
  checkTodayCheckin: function() {
    const today = new Date().toDateString();
    const lastCheckinDate = wx.getStorageSync('lastCheckinDate');
    
    if (lastCheckinDate === today) {
      // 今日已打卡
      this.setData({
        isCheckedIn: true,
        checkinStatus: '✅ 已打卡',
        checkinDesc: '今日已打卡',
        checkinHint: '点击查看记录'
      });
    } else {
      // 今日未打卡
      this.setData({
        isCheckedIn: false,
        checkinIcon: '📅',
        checkinStatus: '未打卡',
        checkinDesc: '今日还未打卡',
        checkinHint: '点击打卡'
      });
    }
  },

  // 检查引导状态
  checkGuideStatus: function() {
    const guideCompleted = wx.getStorageSync('guideCompleted');
    if (!guideCompleted) {
      // 延迟显示引导，确保页面完全加载
      this.guideTimer = setTimeout(() => {
        this.setData({
          showGuide: true
        });
      }, 500);
    }
  },

  // 引导完成
  onGuideComplete: function() {
    this.setData({
      showGuide: false
    });
    console.log('引导完成');
  },

  // 页面隐藏时清理定时器
  onHide: function() {
    this.clearTimers();
  },

  // 页面卸载时清理定时器
  onUnload: function() {
    this.clearTimers();
  },

  // 清理所有定时器
  clearTimers: function() {
    if (this.greetingTimer) {
      clearInterval(this.greetingTimer);
      this.greetingTimer = null;
    }
    if (this.tipsTimer) {
      clearInterval(this.tipsTimer);
      this.tipsTimer = null;
    }
    if (this.firstLoginTimer) {
      clearTimeout(this.firstLoginTimer);
      this.firstLoginTimer = null;
    }
    if (this.guideTimer) {
      clearTimeout(this.guideTimer);
      this.guideTimer = null;
    }
  }
}); 