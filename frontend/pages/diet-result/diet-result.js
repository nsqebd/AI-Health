const app = getApp()

Page({
  data: {
    // 分析结果
    analysisResult: null,
    analysisMode: '',
    
    // 悬浮AI助手
    floatingAIVisible: true,
    
    // 错误信息
    errorMessage: ''
  },

  onLoad(options) {
    // 从页面参数或全局数据获取分析结果
    if (options.result) {
      try {
        const result = JSON.parse(decodeURIComponent(options.result))
        console.log('结果页面接收到的数据:', result);
        console.log('营养信息:', result.nutrition);
        this.setData({
          analysisResult: result,
          analysisMode: options.mode || 'menu' // 从URL参数获取mode
        })
      } catch (error) {
        console.error('解析分析结果失败:', error)
        this.setData({
          errorMessage: '分析结果数据格式错误'
        })
      }
    } else {
      // 从全局数据获取
      const globalResult = app.globalData.dietAnalysisResult
      if (globalResult) {
        this.setData({
          analysisResult: globalResult,
          analysisMode: globalResult.analysis_mode || 'menu'
        })
      } else {
        this.setData({
          errorMessage: '未找到分析结果'
        })
      }
    }
  },

  onShow() {
    this.setData({
      floatingAIVisible: true
    })
  },

  // 获取健康评分文本
  getHealthScoreText(score) {
    if (score >= 90) {
      return '优秀！您的饮食搭配非常健康，继续保持！'
    } else if (score >= 80) {
      return '良好！您的饮食搭配比较健康，可以进一步优化。'
    } else if (score >= 70) {
      return '一般！建议调整饮食搭配，增加营养均衡性。'
    } else if (score >= 60) {
      return '需要改善！建议咨询营养师，制定个性化饮食计划。'
    } else {
      return '需要重点关注！建议及时调整饮食习惯，注意营养均衡。'
    }
  },

  // 返回上一页
  goBack() {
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
      const savedResults = wx.getStorageSync('dietAnalysisHistory') || []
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
      
      wx.setStorageSync('dietAnalysisHistory', savedResults)
      
      // 计算并保存今日摄入热量
      this.updateTodayCalories()
      
      wx.showToast({
        title: '保存成功',
        icon: 'success'
      })
    } catch (error) {
      console.error('保存失败:', error)
      this.showError('保存失败，请重试')
    }
  },

  // 更新今日摄入热量
  updateTodayCalories() {
    try {
      // 获取当前分析结果的总热量
      let totalCalories = 0
      if (this.data.analysisResult && this.data.analysisResult.nutrition) {
        totalCalories = this.data.analysisResult.nutrition.total_calories || 0
      } else if (this.data.analysisResult && this.data.analysisResult.dishAnalysis) {
        // 如果没有总营养信息，计算所有菜品的总热量
        totalCalories = this.data.analysisResult.dishAnalysis.reduce((sum, dish) => {
          return sum + (dish.calories || 0)
        }, 0)
      }

      if (totalCalories > 0) {
        // 获取今日已摄入的热量
        const today = new Date().toDateString()
        const dailyCalories = wx.getStorageSync('dailyCalories') || {}
        
        // 累加今日摄入热量
        if (!dailyCalories[today]) {
          dailyCalories[today] = 0
        }
        dailyCalories[today] += totalCalories
        
        // 保存到本地存储
        wx.setStorageSync('dailyCalories', dailyCalories)
        
        // 更新全局数据
        if (app.globalData) {
          app.globalData.todayCalories = dailyCalories[today]
        }
        
        console.log('今日摄入热量已更新:', dailyCalories[today])
      }
    } catch (error) {
      console.error('更新今日摄入热量失败:', error)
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
      title: '饮食分析结果',
      path: '/pages/index/index',
      imageUrl: '/images/share-diet.jpg'
    }
  },

  // 分享到朋友圈
  onShareTimeline() {
    return {
      title: '饮食分析结果',
      imageUrl: '/images/share-diet.jpg'
    }
  }
}) 