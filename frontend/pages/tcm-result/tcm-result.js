const app = getApp()

Page({
  data: {
    // 分析结果
    analysisResult: null,
    selectedPart: '',
    hasImage: false,
    
    // 悬浮AI助手
    floatingAIVisible: true
  },

  onLoad(options) {
    console.log('TCM结果页面加载，参数:', options);
    // 从页面参数或全局数据获取分析结果
    if (options.result) {
      try {
        const result = JSON.parse(decodeURIComponent(options.result))
        console.log('解析后的分析结果:', result);
        console.log('调理建议数据:', {
          healthAdvice: result.healthAdvice,
          healthAdviceLength: result.healthAdvice ? result.healthAdvice.length : 0,
          tips: result.tips,
          tipsLength: result.tips ? result.tips.length : 0
        });
        this.setData({
          analysisResult: result,
          selectedPart: result.selectedPart || '',
          hasImage: result.hasImage || false
        })
      } catch (error) {
        console.error('解析分析结果失败:', error)
        this.showError('分析结果数据格式错误')
      }
    } else {
      // 从全局数据获取
      const globalResult = app.globalData.tcmAnalysisResult
      if (globalResult) {
        this.setData({
          analysisResult: globalResult,
          selectedPart: globalResult.selectedPart || '',
          hasImage: globalResult.hasImage || false
        })
      } else {
        this.showError('未找到分析结果')
      }
    }
  },

  onShow() {
    this.setData({
      floatingAIVisible: true
    })
  },

  // 获取身体部位名称
  getPartName(part) {
    const partNames = {
      'tongue': '舌苔',
      'face': '面部',
      'eyes': '眼部',
      'general': '综合'
    }
    return partNames[part] || '未知部位'
  },

  // 获取身体部位图标
  getPartIcon(part) {
    const partIcons = {
      'tongue': '👅',
      'face': '😊',
      'eyes': '👀',
      'general': '🔍'
    }
    return partIcons[part] || '🔍'
  },

  // 返回上一页
  goBack() {
    wx.navigateBack({
      delta: 1
    })
  },

  // 返回上传页面
  goBackToUpload() {
    wx.navigateBack({
      delta: 1
    })
  },

  // 分享结果
  shareResult() {
    wx.showToast({
      title: '分享功能开发中',
      icon: 'none'
    })
  },

  // 重新分析
  reAnalyze() {
    wx.navigateBack({
      delta: 1
    })
  },

  // 保存结果
  saveResult() {
    if (!this.data.analysisResult) {
      this.showError('没有可保存的结果')
      return
    }

    // 保存到本地存储
    try {
      const savedResults = wx.getStorageSync('tcmAnalysisHistory') || []
      const newResult = {
        ...this.data.analysisResult,
        timestamp: new Date().toISOString(),
        id: Date.now().toString()
      }
      savedResults.unshift(newResult)
      
      // 只保留最近20条记录
      if (savedResults.length > 20) {
        savedResults.splice(20)
      }
      
      wx.setStorageSync('tcmAnalysisHistory', savedResults)
      
      wx.showToast({
        title: '保存成功',
        icon: 'success'
      })
    } catch (error) {
      console.error('保存失败:', error)
      this.showError('保存失败，请重试')
    }
  },

  // 显示悬浮AI聊天
  showChatFromFloating() {
    // 触发全局聊天弹窗
    if (app.globalData.showChatPopup) {
      app.globalData.showChatPopup()
    }
  },

  // 显示错误信息
  showError(message) {
    wx.showToast({
      title: message,
      icon: 'none',
      duration: 2000
    })
  },

  // 分享小程序
  onShareAppMessage() {
    return {
      title: '中医体质分析结果',
      path: '/pages/index/index',
      imageUrl: '/images/share-tcm.jpg'
    }
  },

  // 分享到朋友圈
  onShareTimeline() {
    return {
      title: '中医体质分析结果',
      imageUrl: '/images/share-tcm.jpg'
    }
  }
}) 