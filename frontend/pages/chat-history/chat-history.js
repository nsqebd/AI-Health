const app = getApp()
const chatAPI = require('../../config/api.js').chatAPI

Page({
  data: {
    sessions: [],
    loading: false,
    hasMore: true,
    page: 0,
    pageSize: 20
  },

  onLoad() {
    this.loadSessions()
  },

  onShow() {
    // 每次显示时刷新数据
    this.refreshSessions()
  },

  // 加载会话列表
  async loadSessions() {
    const userID = this.getUserID()
    if (!userID) {
      wx.showToast({
        title: '请先登录',
        icon: 'none',
        duration: 2000
      })
      return
    }

    this.setData({ loading: true })

    try {
      const response = await chatAPI.getSessions(
        userID, 
        this.data.pageSize, 
        this.data.page * this.data.pageSize
      )

      if (response.success && response.data) {
        const newSessions = response.data.map(session => ({
          ...session,
          created_at: this.formatTime(new Date(session.created_at).getTime()),
          updated_at: this.formatTime(new Date(session.updated_at).getTime())
        }))

        this.setData({
          sessions: [...this.data.sessions, ...newSessions],
          hasMore: newSessions.length === this.data.pageSize,
          page: this.data.page + 1,
          loading: false
        })
      } else {
        this.setData({ loading: false })
        wx.showToast({
          title: '加载失败',
          icon: 'none'
        })
      }
    } catch (error) {
      console.error('加载会话失败:', error)
      this.setData({ loading: false })
      wx.showToast({
        title: '网络错误',
        icon: 'none'
      })
    }
  },

  // 刷新会话列表
  refreshSessions() {
    this.setData({
      sessions: [],
      page: 0,
      hasMore: true
    })
    this.loadSessions()
  },

  // 进入会话
  enterSession(e) {
    const sessionID = e.currentTarget.dataset.sessionId
    const sessionTitle = e.currentTarget.dataset.sessionTitle
    
    // 跳转到聊天页面，传递会话信息
    wx.navigateTo({
      url: `/pages/chat/chat?sessionId=${sessionID}&title=${encodeURIComponent(sessionTitle)}`
    })
  },

  // 删除会话
  deleteSession(e) {
    const sessionID = e.currentTarget.dataset.sessionId
    const sessionTitle = e.currentTarget.dataset.sessionTitle

    wx.showModal({
      title: '确认删除',
      content: `确定要删除会话"${sessionTitle}"吗？删除后无法恢复。`,
      success: async (res) => {
        if (res.confirm) {
          await this.performDeleteSession(sessionID)
        }
      }
    })
  },

  // 执行删除会话
  async performDeleteSession(sessionID) {
    const userID = this.getUserID()
    if (!userID) return

    try {
      // 这里需要添加删除会话的API调用
      // const response = await chatAPI.deleteSession(sessionID, userID)
      
      wx.showToast({
        title: '删除成功',
        icon: 'success'
      })
      
      // 刷新列表
      this.refreshSessions()
    } catch (error) {
      console.error('删除会话失败:', error)
      wx.showToast({
        title: '删除失败',
        icon: 'none'
      })
    }
  },

  // 创建新会话
  createNewSession() {
    wx.navigateTo({
      url: '/pages/chat/chat'
    })
  },

  // 获取用户ID
  getUserID() {
    return app.globalData.userID || wx.getStorageSync('userID') || null
  },

  // 格式化时间
  formatTime(timestamp) {
    const date = new Date(timestamp)
    const now = new Date()
    const diff = now - date

    if (diff < 24 * 60 * 60 * 1000) {
      // 今天
      return date.toLocaleTimeString('zh-CN', { 
        hour: '2-digit', 
        minute: '2-digit' 
      })
    } else if (diff < 7 * 24 * 60 * 60 * 1000) {
      // 一周内
      const days = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
      return days[date.getDay()]
    } else {
      // 更早
      return date.toLocaleDateString('zh-CN', { 
        month: '2-digit', 
        day: '2-digit' 
      })
    }
  },

  // 下拉刷新
  onPullDownRefresh() {
    this.refreshSessions()
    wx.stopPullDownRefresh()
  },

  // 上拉加载更多
  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadSessions()
    }
  }
}) 