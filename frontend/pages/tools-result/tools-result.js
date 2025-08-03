const app = getApp()

Page({
  data: {
    // 分析结果
    analysisResult: null,
    
    // 悬浮AI助手
    floatingAIVisible: true,
    
    // 错误信息
    errorMessage: ''
  },

  onLoad(options) {
    console.log('结果页面加载，参数:', options);
    // 从页面参数或全局数据获取分析结果
    if (options.result) {
      try {
        const result = JSON.parse(decodeURIComponent(options.result))
        console.log('解析的分析结果:', result);
        this.setData({
          analysisResult: result
        })
      } catch (error) {
        console.error('解析分析结果失败:', error)
        this.setData({
          errorMessage: '分析结果数据格式错误'
        })
      }
    } else {
      // 从全局数据获取
      const globalResult = app.globalData.exerciseAnalysisResult
      console.log('全局分析结果:', globalResult);
      if (globalResult) {
        this.setData({
          analysisResult: globalResult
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

  // 获取动作图标
  getActionIcon(actionName) {
    if (!actionName) return '🏃'
    
    const iconMap = {
      '平板支撑': '🧘‍♂️',
      '深蹲': '🏋️',
      '俯卧撑': '💪',
      '引体向上': '🏃‍♂️',
      '跑步': '🏃‍♀️',
      '瑜伽': '🧘‍♀️',
      '健身训练': '🏋️‍♀️',
      '拉伸运动': '🤸‍♂️',
      '运动动作': '🏃'
    }
    return iconMap[actionName] || '🏃'
  },

  // 格式化时间
  formatTime(timeString) {
    if (!timeString) return ''
    
    try {
      const date = new Date(timeString)
      const year = date.getFullYear()
      const month = String(date.getMonth() + 1).padStart(2, '0')
      const day = String(date.getDate()).padStart(2, '0')
      const hours = String(date.getHours()).padStart(2, '0')
      const minutes = String(date.getMinutes()).padStart(2, '0')
      
      return `${year}-${month}-${day} ${hours}:${minutes}`
    } catch (error) {
      return timeString
    }
  },

  // 返回上一页
  goBack() {
    wx.navigateBack({
      delta: 1
    })
  },

  // 预览媒体文件
  previewMedia() {
    const { analysisResult } = this.data
    if (!analysisResult || !analysisResult.media_path) {
      this.showError('没有可预览的媒体文件')
      return
    }

    if (analysisResult.media_type === 'video') {
      wx.previewMedia({
        sources: [{
          url: analysisResult.media_path,
          type: 'video'
        }]
      })
    } else {
      wx.previewImage({
        urls: [analysisResult.media_path]
      })
    }
  },

  // 分享结果
  shareResult() {
    if (!this.data.analysisResult) {
      this.showError('没有可分享的结果')
      return
    }

    wx.showShareMenu({
      withShareTicket: true,
      menus: ['shareAppMessage', 'shareTimeline']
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
      const savedResults = wx.getStorageSync('exerciseAnalysisHistory') || []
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
      
      wx.setStorageSync('exerciseAnalysisHistory', savedResults)
      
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
    const actionName = this.data.analysisResult?.action_name || '运动'
    return {
      title: `${actionName}分析结果 - 健康小助手`,
      path: '/pages/index/index',
      imageUrl: '/images/share-exercise.jpg'
    }
  },

  // 分享到朋友圈
  onShareTimeline() {
    const actionName = this.data.analysisResult?.action_name || '运动'
    return {
      title: `${actionName}分析结果 - 健康小助手`,
      imageUrl: '/images/share-exercise.jpg'
    }
  }
}) 