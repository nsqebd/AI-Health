const app = getApp()

Page({
  data: {
    // 记录类型
    recordTypes: [
      { id: 'all', name: '全部', icon: '📋' },
      { id: 'chat', name: 'AI对话', icon: '💬' },
      { id: 'diet', name: '饮食分析', icon: '🍎' },
      { id: 'tcm', name: '中医分析', icon: '🌿' },
      { id: 'exercise', name: '运动分析', icon: '🏃‍♂️' }
    ],
    
    // 当前选中的类型
    selectedType: 'all',
    
    // 使用记录数据
    usageRecords: [],
    
    // 按日期分组的数据
    groupedRecords: [],
    

    
    // 加载状态
    isLoading: false,
    
    // 是否为空
    isEmpty: false
  },

  onLoad: function (options) {
    console.log('使用记录页面加载')
    wx.setNavigationBarTitle({
      title: '健康小助手'
    })
    

    
    this.loadUsageRecords()
  },

  onShow: function () {
    // 每次显示时刷新数据
    this.loadUsageRecords()
  },

  // 加载使用记录
  loadUsageRecords: function() {
    this.setData({ isLoading: true })
    
    try {
      // 获取一周内的所有记录
      const records = this.getAllUsageRecords()
      
      this.setData({
        usageRecords: records,
        isEmpty: records.length === 0
      })
      
      // 按日期分组
      this.groupRecordsByDate(records)
      
    } catch (error) {
      console.error('加载使用记录失败:', error)
      wx.showToast({
        title: '加载失败',
        icon: 'none'
      })
    } finally {
      this.setData({ isLoading: false })
    }
  },

  // 获取所有使用记录
  getAllUsageRecords: function() {
    const records = []
    const oneWeekAgo = Date.now() - 7 * 24 * 60 * 60 * 1000
    
    // 1. 获取聊天记录，按session分组
    const chatHistory = wx.getStorageSync('chatHistory') || []
    const chatSessions = this.groupChatBySession(chatHistory, oneWeekAgo)
    records.push(...chatSessions)
    
    // 2. 获取饮食分析记录
    const dietHistory = wx.getStorageSync('dietHistory') || []
    dietHistory.forEach((record, index) => {
      if (record.timestamp >= oneWeekAgo) {
        records.push({
          id: `diet_${record.timestamp}_${index}`,
          type: 'diet',
          title: '饮食分析',
          content: `分析了${record.dishCount || 1}道菜品，健康评分${record.healthScore || 85}分`,
          timestamp: record.timestamp,
          timeStr: this.formatTime(record.timestamp),
          dateStr: this.formatDate(record.timestamp),
          icon: '🍎',
          color: '#ff976a',
          image: record.menuImage
        })
      }
    })
    
    // 3. 获取中医分析记录
    const tcmHistory = wx.getStorageSync('tcmHistory') || []
    tcmHistory.forEach((record, index) => {
      if (record.timestamp >= oneWeekAgo) {
        records.push({
          id: `tcm_${record.timestamp}_${index}`,
          type: 'tcm',
          title: '中医体质分析',
          content: `体质类型：${record.constitutionType}，匹配度${record.score || 85}%`,
          timestamp: record.timestamp,
          timeStr: this.formatTime(record.timestamp),
          dateStr: this.formatDate(record.timestamp),
          icon: '🌿',
          color: '#07c160',
          image: record.bodyImage
        })
      }
    })
    
    // 4. 获取运动分析记录
    const exerciseHistory = wx.getStorageSync('videoHistory') || []
    exerciseHistory.forEach((record, index) => {
      if (record.timestamp >= oneWeekAgo) {
        records.push({
          id: `exercise_${record.timestamp}_${index}`,
          type: 'exercise',
          title: '运动动作分析',
          content: 'AI分析了您的运动姿势，提供了改进建议',
          timestamp: record.timestamp,
          timeStr: this.formatTime(record.timestamp),
          dateStr: this.formatDate(record.timestamp),
          icon: '🏃‍♂️',
          color: '#1989fa',
          image: record.thumbnail
        })
      }
    })
    
    // 按时间倒序排列
    return records.sort((a, b) => b.timestamp - a.timestamp)
  },

  // 按session分组聊天记录
  groupChatBySession: function(chatHistory, oneWeekAgo) {
    const sessions = []
    const sessionGroups = {}
    
    // 按时间间隔分组（30分钟内的消息归为一个session）
    const SESSION_TIMEOUT = 30 * 60 * 1000 // 30分钟
    
    chatHistory.forEach((msg, index) => {
      if (msg.timestamp < oneWeekAgo) return
      
      const sessionKey = this.getSessionKey(msg.timestamp, SESSION_TIMEOUT)
      
      if (!sessionGroups[sessionKey]) {
        sessionGroups[sessionKey] = {
          messages: [],
          startTime: msg.timestamp,
          endTime: msg.timestamp
        }
      }
      
      sessionGroups[sessionKey].messages.push(msg)
      sessionGroups[sessionKey].endTime = msg.timestamp
    })
    
    // 转换为session记录
    Object.keys(sessionGroups).forEach((sessionKey, sessionIndex) => {
      const session = sessionGroups[sessionKey]
      const messageCount = session.messages.length
      const firstMessage = session.messages[0]
      const lastMessage = session.messages[messageCount - 1]
      
      // 为每个消息添加timeStr
      session.messages.forEach(msg => {
        msg.timeStr = this.formatTime(msg.timestamp)
      })
      
      // 创建session记录
      const sessionRecord = {
        id: `chat_session_${sessionKey}`,
        type: 'chat_session',
        title: `AI对话`,
        content: `${messageCount}条消息`,
        timestamp: session.startTime,
        timeStr: this.formatTime(session.startTime),
        dateStr: this.formatDate(session.startTime),
        icon: '💬',
        color: '#1989fa',
        sessionId: sessionKey,
        messageCount: messageCount,
        messages: session.messages,
        isSession: true
      }
      
      sessions.push(sessionRecord)
    })
    
    return sessions
  },

  // 获取session key
  getSessionKey: function(timestamp, timeout) {
    return Math.floor(timestamp / timeout)
  },

  // 按日期分组记录
  groupRecordsByDate: function(records) {
    let filteredRecords
    if (this.data.selectedType === 'all') {
      filteredRecords = records
    } else if (this.data.selectedType === 'chat') {
      // 对于聊天类型，包含chat_session记录
      filteredRecords = records.filter(record => record.type === 'chat' || record.type === 'chat_session')
    } else {
      filteredRecords = records.filter(record => record.type === this.data.selectedType)
    }
    
    const grouped = {}
    
    filteredRecords.forEach(record => {
      const dateKey = record.dateStr
      if (!grouped[dateKey]) {
        grouped[dateKey] = []
      }
      grouped[dateKey].push(record)
    })
    
    // 转换为数组格式
    const groupedArray = Object.keys(grouped).map(date => ({
      date: date,
      records: grouped[date]
    })).sort((a, b) => {
      // 按日期倒序排列
      const dateA = new Date(a.date)
      const dateB = new Date(b.date)
      return dateB - dateA
    })
    
    this.setData({
      groupedRecords: groupedArray
    })
  },

  // 切换记录类型
  switchRecordType: function(e) {
    const type = e.currentTarget.dataset.type
    this.setData({
      selectedType: type
    })
    this.groupRecordsByDate(this.data.usageRecords)
  },

  // 查看记录详情
  viewRecordDetail: function(e) {
    const { record } = e.currentTarget.dataset
    
    switch (record.type) {
      case 'chat':
        this.viewChatRecord(record)
        break
      case 'diet':
        this.viewDietRecord(record)
        break
      case 'tcm':
        this.viewTcmRecord(record)
        break
      case 'exercise':
        this.viewExerciseRecord(record)
        break
    }
  },



  // 查看聊天记录
  viewChatRecord: function(record) {
    wx.showModal({
      title: record.title,
      content: record.content,
      showCancel: false,
      confirmText: '知道了'
    })
  },

  // 查看饮食记录
  viewDietRecord: function(record) {
    wx.navigateTo({
      url: '/pages/diet/diet'
    })
  },

  // 查看中医记录
  viewTcmRecord: function(record) {
    wx.navigateTo({
      url: '/pages/tcm/tcm'
    })
  },

  // 查看运动记录
  viewExerciseRecord: function(record) {
    wx.navigateTo({
      url: '/pages/tools/tools'
    })
  },

  // 删除记录
  deleteRecord: function(e) {
    const { record } = e.currentTarget.dataset
    
    wx.showModal({
      title: '确认删除',
      content: '确定要删除这条记录吗？',
      success: (res) => {
        if (res.confirm) {
          this.removeRecord(record)
        }
      }
    })
  },

  // 移除记录
  removeRecord: function(record) {
    try {
      // 根据记录类型从对应的存储中删除
      switch (record.type) {
        case 'chat':
          this.removeChatRecord(record)
          break
        case 'diet':
          this.removeDietRecord(record)
          break
        case 'tcm':
          this.removeTcmRecord(record)
          break
        case 'exercise':
          this.removeExerciseRecord(record)
          break
      }
      
      // 重新加载记录
      this.loadUsageRecords()
      
      wx.showToast({
        title: '删除成功',
        icon: 'success'
      })
    } catch (error) {
      console.error('删除记录失败:', error)
      wx.showToast({
        title: '删除失败',
        icon: 'none'
      })
    }
  },

  // 删除聊天记录
  removeChatRecord: function(record) {
    const chatHistory = wx.getStorageSync('chatHistory') || []
    const index = chatHistory.findIndex(msg => 
      msg.timestamp === record.timestamp && 
      msg.content === record.content
    )
    if (index > -1) {
      chatHistory.splice(index, 1)
      wx.setStorageSync('chatHistory', chatHistory)
      app.globalData.chatHistory = chatHistory
    }
  },

  // 删除饮食记录
  removeDietRecord: function(record) {
    const dietHistory = wx.getStorageSync('dietHistory') || []
    const index = dietHistory.findIndex(item => item.timestamp === record.timestamp)
    if (index > -1) {
      dietHistory.splice(index, 1)
      wx.setStorageSync('dietHistory', dietHistory)
    }
  },

  // 删除中医记录
  removeTcmRecord: function(record) {
    const tcmHistory = wx.getStorageSync('tcmHistory') || []
    const index = tcmHistory.findIndex(item => item.timestamp === record.timestamp)
    if (index > -1) {
      tcmHistory.splice(index, 1)
      wx.setStorageSync('tcmHistory', tcmHistory)
    }
  },

  // 删除运动记录
  removeExerciseRecord: function(record) {
    const exerciseHistory = wx.getStorageSync('videoHistory') || []
    const index = exerciseHistory.findIndex(item => item.timestamp === record.timestamp)
    if (index > -1) {
      exerciseHistory.splice(index, 1)
      wx.setStorageSync('videoHistory', exerciseHistory)
    }
  },

  // 清空所有记录
  clearAllRecords: function() {
    wx.showModal({
      title: '确认清空',
      content: '确定要清空所有使用记录吗？此操作不可恢复。',
      success: (res) => {
        if (res.confirm) {
          try {
            // 清空各种记录
            app.globalData.chatHistory = []
            wx.removeStorageSync('chatHistory')
            wx.removeStorageSync('dietHistory')
            wx.removeStorageSync('tcmHistory')
            wx.removeStorageSync('videoHistory')
            
            this.setData({
              usageRecords: [],
              groupedRecords: [],
              isEmpty: true
            })
            
            wx.showToast({
              title: '已清空所有记录',
              icon: 'success'
            })
          } catch (error) {
            console.error('清空记录失败:', error)
            wx.showToast({
              title: '清空失败',
              icon: 'none'
            })
          }
        }
      }
    })
  },

  // 格式化时间
  formatTime: function(timestamp) {
    const date = new Date(timestamp)
    const hours = date.getHours().toString().padStart(2, '0')
    const minutes = date.getMinutes().toString().padStart(2, '0')
    return `${hours}:${minutes}`
  },

  // 格式化日期
  formatDate: function(timestamp) {
    const date = new Date(timestamp)
    const today = new Date()
    const yesterday = new Date(today.getTime() - 24 * 60 * 60 * 1000)
    
    if (date.toDateString() === today.toDateString()) {
      return '今天'
    } else if (date.toDateString() === yesterday.toDateString()) {
      return '昨天'
    } else {
      const month = (date.getMonth() + 1).toString().padStart(2, '0')
      const day = date.getDate().toString().padStart(2, '0')
      return `${month}-${day}`
    }
  },

  // 跳转到主页面
  goToMain: function() {
    wx.switchTab({
      url: '/pages/index/index'
    })
  }
}) 