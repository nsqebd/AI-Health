// 使用统计工具类
class UsageStatsManager {
  constructor() {
    this.statsKey = 'usageStatsData'
    this.chatSessionKey = 'chatSessionData'
    this.syncInterval = null
    this.syncEnabled = true
  }

  // 获取统计数据
  getStats() {
    const stats = wx.getStorageSync(this.statsKey) || {
      chatCount: 0,
      dietAnalysisCount: 0,
      tcmAnalysisCount: 0,
      exerciseRecords: 0,
      lastChatTime: 0,
      chatSessions: []
    }
    return stats
  }

  // 保存统计数据
  saveStats(stats) {
    wx.setStorageSync(this.statsKey, stats)
  }

  // 记录AI对话
  async recordChat(sessionId = null) {
    const stats = this.getStats()
    const now = Date.now()
    const oneHour = 60 * 60 * 1000 // 1小时 = 3600000毫秒

    console.log('记录对话 - 当前时间:', now)
    console.log('记录对话 - 上次对话时间:', stats.lastChatTime)
    console.log('记录对话 - 时间差:', now - stats.lastChatTime)
    console.log('记录对话 - 1小时:', oneHour)
    console.log('记录对话 - 是否超过1小时:', now - stats.lastChatTime > oneHour)
    console.log('记录对话 - 会话ID:', sessionId)
    console.log('记录对话 - 现有会话列表:', stats.chatSessions)

    // 检查是否是新会话
    let isNewSession = false
    if (sessionId && !stats.chatSessions.includes(sessionId)) {
      console.log('记录对话 - 发现新会话ID，添加到列表')
      isNewSession = true
      // 添加新会话到列表
      await this.syncToBackend('add-session', { session_id: sessionId })
    }

    // 检查是否在1小时内有对话
    if (now - stats.lastChatTime > oneHour || isNewSession) {
      console.log('记录对话 - 执行统计记录')
      // 同步到后端
      await this.syncToBackend('increment-chat')
      
      // 从后端获取最新数据
      await this.syncFromBackend()
    } else {
      console.log('记录对话 - 1小时内已有对话且非新会话，跳过记录')
    }
  }

  // 记录新会话创建
  async recordNewChatSession(sessionId) {
    const stats = this.getStats()
    
    // 检查是否是新会话
    if (!stats.chatSessions.includes(sessionId)) {
      // 同步到后端
      await this.syncToBackend('add-session', { session_id: sessionId })
      
      // 从后端获取最新数据
      await this.syncFromBackend()
    }
  }

  // 记录饮食分析
  async recordDietAnalysis() {
    // 同步到后端
    await this.syncToBackend('increment-diet')
    
    // 从后端获取最新数据
    await this.syncFromBackend()
  }

  // 记录中医分析
  async recordTCMAnalysis() {
    // 同步到后端
    await this.syncToBackend('increment-tcm')
    
    // 从后端获取最新数据
    await this.syncFromBackend()
  }

  // 记录运动分析
  async recordExerciseAnalysis() {
    // 同步到后端
    await this.syncToBackend('increment-exercise')
    
    // 从后端获取最新数据
    await this.syncFromBackend()
  }

  // 获取一周内的统计数据
  getWeeklyStats() {
    const stats = this.getStats()
    const oneWeekAgo = Date.now() - 7 * 24 * 60 * 60 * 1000
    
    // 清理超过一周的会话记录
    if (stats.chatSessions && stats.chatSessions.length > 0) {
      // 这里可以添加会话时间戳的清理逻辑
      // 暂时保留所有会话记录
    }

    return {
      chatCount: stats.chatCount || 0,
      dietAnalysisCount: stats.dietAnalysisCount || 0,
      tcmAnalysisCount: stats.tcmAnalysisCount || 0,
      exerciseRecords: stats.exerciseRecords || 0
    }
  }

  // 获取最新统计数据（从数据库）
  async getLatestStats() {
    await this.syncFromBackend()
    return this.getWeeklyStats()
  }

  // 重置统计数据
  resetStats() {
    const stats = {
      chatCount: 0,
      dietAnalysisCount: 0,
      tcmAnalysisCount: 0,
      exerciseRecords: 0,
      lastChatTime: 0,
      chatSessions: []
    }
    this.saveStats(stats)
    console.log('统计数据已重置')
  }

  // 同步到后端
  async syncToBackend(action, extraParams = {}) {
    if (!this.syncEnabled) return
    
    try {
      const userID = wx.getStorageSync('userID')
      console.log('统计同步 - 用户ID:', userID)
      console.log('统计同步 - 操作:', action)
      
      if (!userID) {
        console.log('用户未登录，跳过同步')
        return
      }

      const api = require('../config/api.js')
      let url = `${api.baseURL}/api/v1/usage-stats/${action}?user_id=${userID}`
      
      // 添加额外参数到URL（微信小程序兼容方式）
      if (Object.keys(extraParams).length > 0) {
        const queryString = Object.keys(extraParams)
          .map(key => `${key}=${encodeURIComponent(extraParams[key])}`)
          .join('&')
        url = `${url}&${queryString}`
      }

      const response = await new Promise((resolve, reject) => {
        wx.request({
          url: url,
          method: 'POST',
          success: resolve,
          fail: reject
        })
      })

      if (response.statusCode === 200 && response.data.success) {
        console.log(`同步${action}成功`)
      } else {
        console.log(`同步${action}失败:`, response.data.message)
      }
    } catch (error) {
      console.log(`同步${action}出错:`, error)
    }
  }

  // 从后端同步数据
  async syncFromBackend() {
    try {
      const userID = wx.getStorageSync('userID')
      if (!userID) {
        console.log('用户未登录，跳过同步')
        return
      }

      const api = require('../config/api.js')
      const response = await new Promise((resolve, reject) => {
        wx.request({
          url: `${api.baseURL}/api/v1/usage-stats/get?user_id=${userID}`,
          method: 'GET',
          success: resolve,
          fail: reject
        })
      })

      if (response.statusCode === 200 && response.data.success) {
        const backendStats = response.data.data
        const localStats = this.getStats()
        
        // 合并数据，以后端为准
        const mergedStats = {
          chatCount: backendStats.chat_count || localStats.chatCount,
          dietAnalysisCount: backendStats.diet_analysis_count || localStats.dietAnalysisCount,
          tcmAnalysisCount: backendStats.tcm_analysis_count || localStats.tcmAnalysisCount,
          exerciseRecords: backendStats.exercise_records || localStats.exerciseRecords,
          lastChatTime: backendStats.last_chat_time ? new Date(backendStats.last_chat_time).getTime() : localStats.lastChatTime,
          chatSessions: backendStats.chat_sessions ? JSON.parse(backendStats.chat_sessions) : localStats.chatSessions
        }
        
        this.saveStats(mergedStats)
        console.log('从后端同步数据成功')
      }
    } catch (error) {
      console.log('从后端同步数据失败:', error)
    }
  }

  // 启动自动同步
  startAutoSync() {
    if (this.syncInterval) {
      clearInterval(this.syncInterval)
    }
    
    // 每5分钟同步一次
    this.syncInterval = setInterval(() => {
      this.syncFromBackend()
    }, 5 * 60 * 1000)
  }

  // 停止自动同步
  stopAutoSync() {
    if (this.syncInterval) {
      clearInterval(this.syncInterval)
      this.syncInterval = null
    }
  }

  // 启用/禁用同步
  setSyncEnabled(enabled) {
    this.syncEnabled = enabled
  }
}

// 创建单例实例
const usageStatsManager = new UsageStatsManager()

module.exports = {
  usageStatsManager
} 