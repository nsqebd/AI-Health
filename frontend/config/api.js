// API配置文件
const config = {
  // 开发环境配置（使用服务器地址进行开发测试）
  development: {
    baseURL: 'https://libiyi-sc.wepie.com',  // 使用标准HTTPS端口443
    apiVersion: 'v1'
  },
  
  // 生产环境配置（部署到服务器）
  production: {
    baseURL: 'https://libiyi-sc.wepie.com',  // 使用标准HTTPS端口443
    apiVersion: 'v1'
  }
}

// 根据环境选择配置
const env = 'production' // 使用开发环境配置，连接部署的服务器
const currentConfig = config[env]

// API端点
const API = {
  // 基础URL
  baseURL: currentConfig.baseURL,
  
  // 健康检查
  health: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/health`,
  
  // 聊天相关
  chat: {
    // 创建会话
    createSession: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/chat/sessions`,
    // 发送消息
    sendMessage: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/chat/messages`,
    // 流式发送消息
    sendMessageStream: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/chat/messages/stream`,
    // 获取会话列表
    getSessions: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/chat/sessions`,
    // 获取活跃会话（1小时内有对话的会话）
    activeSession: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/chat/sessions/active`,
    // 获取会话消息
    getMessages: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/chat/messages`,
    // 删除会话
    deleteSession: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/chat/sessions`
  },

  // AI服务相关
  ai: {
    // 饮食分析
    dietAnalyze: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/ai/analyze-diet`,
    // 中医分析
    tcmAnalyze: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/ai/analyze-tcm`,
    // 健康档案分析
    healthProfileAnalyze: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/ai/analyze-health-profile`,
    // 视频分析
    videoAnalyze: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/ai/analyze-video`,
    // 智能推荐
    smartRecommendation: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/ai/smart-recommendation`
  },

  // 用户相关
  user: {
    // 用户注册
    register: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/user/register`,
    // 用户更新
    update: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/user/update`,
    // 更新用户昵称
    updateNickname: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/user/update-nickname`
  },

  // 饮食记录相关
  dietRecords: {
    // 创建饮食记录
    create: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/diet-records/create`,
    // 获取最近饮食记录
    recent: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/diet-records/recent`
  },

  // 健康标签相关
  healthTags: {
    // 生成健康标签
    generate: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/health-tags/generate`,
    // 更新健康标签
    update: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/health-tags/update`,
    // 获取健康标签
    get: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/health-tags/get`
  },

  // 使用统计相关
  usageStats: {
    // 获取使用统计
    get: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/usage-stats/get`,
    // 更新使用统计
    update: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/usage-stats/update`,
    // 增加使用次数
    increment: `${currentConfig.baseURL}/api/${currentConfig.apiVersion}/usage-stats/increment`
  }
}

// 请求工具函数
const request = {
  // GET请求
  get(url, data = {}) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: url,
        method: 'GET',
        data: data,
        header: {
          'Content-Type': 'application/json'
        },
        timeout: 30000, // 30秒超时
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

  // POST请求
  post(url, data = {}) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: url,
        method: 'POST',
        data: data,
        header: {
          'Content-Type': 'application/json'
        },
        timeout: 30000, // 30秒超时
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
  }
}

// 聊天API服务
const chatAPI = {
  // 创建会话
  async createSession(userID, title = '') {
    try {
      const response = await request.post(API.chat.createSession, {
        user_id: userID,
        title: title
      })
      return response
    } catch (error) {
      console.error('创建会话失败:', error)
      throw error
    }
  },

  // 发送消息
  async sendMessage(sessionID, userID, message) {
    try {
      const response = await request.post(API.chat.sendMessage, {
        session_id: sessionID,
        user_id: userID,
        message: message
      })
      return response
    } catch (error) {
      console.error('发送消息失败:', error)
      throw error
    }
  },

  // 流式发送消息（使用wx.request实现）
  sendMessageStream(sessionID, userID, message, onData, onError, onDone) {
    return new Promise((resolve, reject) => {
      // 使用wx.request发送到流式API端点
      const requestTask = wx.request({
        url: API.chat.sendMessageStream,
        method: 'POST',
        data: {
          session_id: sessionID,
          user_id: userID,
          message: message
        },
        header: {
          'Content-Type': 'application/json',
          'Accept': 'text/event-stream',
          'Cache-Control': 'no-cache'
        },
        success: (res) => {
          if (res.statusCode === 200) {
            // 处理流式数据
            this.processStreamData(res.data, onData, onError, onDone)
            resolve(res)
          } else {
            const error = new Error(`请求失败: ${res.statusCode}`)
            onError && onError(error)
            reject(error)
          }
        },
        fail: (err) => {
          console.error('流式请求失败:', err)
          onError && onError(err)
          reject(err)
        }
      })
      
      // 返回requestTask以便可以取消请求
      resolve(requestTask)
    })
  },

  // 处理流式数据
  processStreamData(data, onData, onError, onDone) {
    try {
      if (data && data.success && data.data && data.data.stream_data) {
        // 处理流式数据数组
        const streamData = data.data.stream_data
        const fullContent = data.data.full_content
        
        // 模拟真实的流式输出效果
        let currentIndex = 0
        const characters = fullContent.split('')
        
        const streamInterval = setInterval(() => {
          if (currentIndex < characters.length) {
            // 每次发送1-3个字符，模拟真实的打字效果
            const chunkSize = Math.random() > 0.7 ? 3 : 1
            const chunk = characters.slice(currentIndex, currentIndex + chunkSize).join('')
            onData && onData(chunk)
            currentIndex += chunkSize
          } else {
            clearInterval(streamInterval)
            onDone && onDone()
          }
        }, 30 + Math.random() * 20) // 30-50ms的随机间隔，更自然
        
      } else if (data && data.success && data.data && data.data.full_content) {
        // 如果没有流式数据，但有完整内容，直接显示
        onData && onData(data.data.full_content)
        onDone && onDone()
      } else {
        onError && onError(new Error('响应数据格式错误'))
      }
    } catch (error) {
      onError && onError(error)
    }
  },

  // 处理流式响应
  handleStreamResponse(data, onData, onError, onDone) {
    try {
      // 如果是字符串，按行分割处理SSE格式
      if (typeof data === 'string') {
        const lines = data.split('\n')
        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const eventData = line.substring(6)
            if (eventData === '[DONE]') {
              onDone && onDone()
              return
            }
            
            try {
              const parsed = JSON.parse(eventData)
              if (parsed.content) {
                onData && onData(parsed.content)
              }
            } catch (e) {
              // 忽略解析错误
            }
          }
        }
      } else if (data && data.content) {
        // 如果是对象格式，直接处理
        onData && onData(data.content)
        onDone && onDone()
      }
    } catch (error) {
      onError && onError(error)
    }
  },



  // 获取会话列表
  async getSessions(userID, limit = 20, offset = 0) {
    try {
      const url = `${API.chat.getSessions}?user_id=${encodeURIComponent(userID)}&limit=${limit}&offset=${offset}`
      const response = await request.get(url)
      return response
    } catch (error) {
      console.error('获取会话列表失败:', error)
      throw error
    }
  },

  // 获取活跃会话（1小时内有对话的会话）
  async getActiveSession(userID) {
    try {
      const url = `${API.chat.activeSession}?user_id=${encodeURIComponent(userID)}`
      const response = await request.get(url)
      return response
    } catch (error) {
      console.error('获取活跃会话失败:', error)
      throw error
    }
  },

  // 获取会话消息
  async getMessages(sessionID, userID, limit = 50, offset = 0) {
    try {
      const url = `${API.chat.getMessages}?session_id=${encodeURIComponent(sessionID)}&user_id=${encodeURIComponent(userID)}&limit=${limit}&offset=${offset}`
      const response = await request.get(url)
      return response
    } catch (error) {
      console.error('获取会话消息失败:', error)
      throw error
    }
  },

  // 删除会话
  async deleteSession(sessionID, userID) {
    try {
      const response = await request.post(API.chat.deleteSession, {
        session_id: sessionID,
        user_id: userID
      })
      return response
    } catch (error) {
      console.error('删除会话失败:', error)
      throw error
    }
  },

  // 健康检查
  async healthCheck() {
    try {
      const response = await request.get(API.health)
      return response
    } catch (error) {
      console.error('健康检查失败:', error)
      throw error
    }
  },

  // 更新用户信息
  async updateUser(userID, userInfo) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: `${API.baseURL}/api/v1/user/update`,
        method: 'POST',
        data: {
          user_id: userID,
          ...userInfo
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

  // 更新用户昵称
  async updateUserNickname(userID, nickname) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: `${API.baseURL}/api/v1/user/update-nickname`,
        method: 'POST',
        data: {
          user_id: userID,
          nickname: nickname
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

  // 获取健康档案
  async getHealthProfile(userID) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: `${API.baseURL}/api/v1/health-profile/get`,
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

  // 更新健康档案
  async updateHealthProfile(userID, healthProfileInfo) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: `${API.baseURL}/api/v1/health-profile/update`,
        method: 'POST',
        data: {
          user_id: userID,
          ...healthProfileInfo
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
  }
}

// AI服务API
const aiAPI = {
  // 饮食分析
  async analyzeDiet(userID, imageData = '', imageURL = '', dietGoal = '', allergies = '', mealType = '', analysisMode = '') {
    try {
      const response = await request.post(API.ai.dietAnalyze, {
        user_id: userID,
        image_data: imageData,
        image_url: imageURL,
        diet_goal: dietGoal,
        allergies: allergies,
        meal_type: mealType,
        analysis_mode: analysisMode
      })
      return response
    } catch (error) {
      console.error('饮食分析失败:', error)
      throw error
    }
  },

  // 中医分析
  async analyzeTCM(userID, bodyPart, imageData = '', imageURL = '', symptoms = '', age = 0, gender = '') {
    try {
      const response = await request.post(API.ai.tcmAnalyze, {
        user_id: userID,
        body_part: bodyPart,
        image_data: imageData,
        image_url: imageURL,
        symptoms: symptoms,
        age: age,
        gender: gender
      })
      return response
    } catch (error) {
      console.error('中医分析失败:', error)
      throw error
    }
  },

  // 健康档案分析
  async analyzeHealthProfile(userID, healthData = {}) {
    try {
      const response = await request.post(API.ai.healthProfileAnalyze, {
        user_id: userID,
        ...healthData
      })
      return response
    } catch (error) {
      console.error('健康档案分析失败:', error)
      throw error
    }
  },

  // 视频/图片分析
  async analyzeVideo(userID, videoData = '', videoURL = '', analysisType = '', description = '', imageData = '') {
    try {
      const response = await request.post(API.ai.videoAnalyze, {
        user_id: userID,
        video_data: videoData,
        video_url: videoURL,
        image_data: imageData,
        analysis_type: analysisType,
        description: description
      })
      return response
    } catch (error) {
      console.error('媒体分析失败:', error)
      throw error
    }
  },

  // 智能推荐
  async smartRecommendation(userID, recommendType = 'next_meal', mealType = '') {
    try {
      const response = await request.post(API.ai.smartRecommendation, {
        user_id: userID,
        recommend_type: recommendType,
        meal_type: mealType
      })
      return response
    } catch (error) {
      console.error('智能推荐失败:', error)
      throw error
    }
  }
}

// 健康标签API
const healthTagAPI = {
  // 生成健康标签
  async generateHealthTags(userID) {
    try {
      const response = await request.post(API.healthTags.generate, {
        user_id: userID
      })
      return response
    } catch (error) {
      console.error('生成健康标签失败:', error)
      throw error
    }
  },

  // 更新健康标签
  async updateHealthTags(userID, healthTags) {
    try {
      const response = await request.post(API.healthTags.update, {
        user_id: userID,
        health_tags: healthTags
      })
      return response
    } catch (error) {
      console.error('更新健康标签失败:', error)
      throw error
    }
  },

  // 获取健康标签
  async getHealthTags(userID) {
    try {
      const response = await request.post(API.healthTags.get, {
        user_id: userID
      })
      return response
    } catch (error) {
      console.error('获取健康标签失败:', error)
      throw error
    }
  }
}

// 使用统计API
const usageStatsAPI = {
  // 获取使用统计
  async getUsageStats(userID) {
    try {
      const url = `${API.usageStats.get}?user_id=${encodeURIComponent(userID)}`
      const response = await request.get(url)
      return response
    } catch (error) {
      console.error('获取使用统计失败:', error)
      throw error
    }
  },

  // 更新使用统计
  async updateUsageStats(userID, stats) {
    try {
      const response = await request.post(API.usageStats.update, {
        user_id: userID,
        ...stats
      })
      return response
    } catch (error) {
      console.error('更新使用统计失败:', error)
      throw error
    }
  },

  // 增加使用次数
  async incrementUsageCount(userID, usageType) {
    try {
      const response = await request.post(API.usageStats.increment, {
        user_id: userID,
        usage_type: usageType
      })
      return response
    } catch (error) {
      console.error('增加使用次数失败:', error)
      throw error
    }
  }
}

module.exports = {
  API,
  request,
  chatAPI,
  aiAPI,
  healthTagAPI,
  usageStatsAPI,
  config: currentConfig,
  baseURL: currentConfig.baseURL,
  // 添加缺失的API对象
  user: API.user,
  ai: API.ai,
  healthTags: API.healthTags,
  usageStats: API.usageStats,
  dietRecords: API.dietRecords,
  // 添加API服务对象
  aiAPI,
  healthTagAPI,
  usageStatsAPI,
  // 添加用户相关方法
  updateUserNickname: chatAPI.updateUserNickname
} 