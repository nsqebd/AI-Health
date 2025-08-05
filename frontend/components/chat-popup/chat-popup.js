const app = getApp()
// 引入API配置
const api = require('../../config/api.js')
const { usageStatsManager } = require('../../utils/usage-stats.js')

Component({
  properties: {
    visible: {
      type: Boolean,
      value: false
    }
  },

  data: {
    // 输入相关
    inputText: '',
    showInputTools: false,
    
    // 聊天消息
    chatMessages: [],
    
    // 会话相关
    sessionID: '',
    
    // 滚动相关
    scrollTop: 0,
    scrollIntoView: '',
    
    // 状态相关
    isTyping: false,
    stickyMode: false,
    currentTime: '',
    
    // 用户头像
    userAvatar: '',
    
    // AI头像
    aiAvatar: '/images/doctor.png',
    
    // 快捷回复
    quickReplies: [
      '我想了解健康饮食',
      '推荐运动方案',
      '查看健康档案',
      '生成健康报告'
    ],
    showQuickReplies: true,
    
    // 滚动提示
    showScrollTip: false,
    
    // 防止重复发送欢迎消息
    welcomeMessageSent: false
  },

  lifetimes: {
    attached() {
      this.initComponent()
    },

    detached() {
      // 组件卸载
    }
  },

  observers: {
    'visible': function(visible) {
      if (visible) {
        this.loadChatHistory()
        this.updateCurrentTime()
        this.scrollToBottom()
        
        // 根据用户状态更新快捷回复
        this.updateQuickReplies()
        
        // 更新常驻模式状态
        const stickyMode = app.globalData.alwaysShowChat || false
        this.setData({
          stickyMode: stickyMode
        })
      }
    }
  },

  methods: {
    // 初始化组件
    initComponent() {
      const stickyMode = app.globalData.alwaysShowChat || false
      this.setData({
        stickyMode: stickyMode
      })
      
      // 获取用户头像
      this.loadUserAvatar()
    },

    // 加载用户头像
    loadUserAvatar() {
      try {
        const userInfo = wx.getStorageSync('userInfo') || {}
        const userAvatar = userInfo.avatarUrl || ''
        
        if (userAvatar) {
          this.setData({
            userAvatar: userAvatar
          })
        }
      } catch (error) {
        console.error('加载用户头像失败:', error)
      }
    },

    // 发送欢迎消息
    sendWelcomeMessage() {
      setTimeout(() => {
        this.sendWelcomeMessageImmediate();
      }, 500);
    },

    // 立即发送欢迎消息（无延迟）
    sendWelcomeMessageImmediate() {
      // 防止重复发送欢迎消息
      if (this.data.welcomeMessageSent) {
        return;
      }
      
      // 检查是否是新用户
      const isFirstTimeUser = this.checkIsFirstTimeUser();
      
      let welcomeMessage;
      if (isFirstTimeUser) {
        // 新用户的简洁欢迎消息
        welcomeMessage = {
          type: 'text',
          content: `👋 你好！我是AI健康助手小巧，很高兴认识你！

有什么想了解的吗？`,
          sender: 'ai',
          timestamp: Date.now(),
          timeStr: this.formatTime(Date.now())
        };
      } else {
        // 老用户的自然问候
        const userInfo = wx.getStorageSync('userInfo') || {};
        const nickname = userInfo.nickName || '朋友';
        
        welcomeMessage = {
          type: 'text',
          content: `👋 你好${nickname}！很高兴又见到你了！

有什么健康问题需要我帮忙吗？`,
          sender: 'ai',
          timestamp: Date.now(),
          timeStr: this.formatTime(Date.now())
        };
      }
      
      this.addMessage(welcomeMessage);
      
      // 标记已发送欢迎消息
      this.setData({
        welcomeMessageSent: true
      });
    },

    // 检查是否是新用户
    checkIsFirstTimeUser() {
      // 检查是否有聊天历史记录
      const chatHistory = wx.getStorageSync('chatHistory') || [];
      const hasVisited = wx.getStorageSync('hasVisited');
      
      // 如果没有访问记录或没有聊天历史，认为是新用户
      return !hasVisited || chatHistory.length === 0;
    },

    // 更新快捷回复选项
    updateQuickReplies() {
      const isFirstTimeUser = this.checkIsFirstTimeUser();
      
      let quickReplies;
      if (isFirstTimeUser) {
        // 新用户的简洁快捷回复
        quickReplies = [
          '我想了解健康饮食',
          '推荐运动方案',
          '查看健康档案',
          '生成健康报告'
        ];
      } else {
        // 老用户的自然快捷回复
        quickReplies = [
          '我想了解健康饮食',
          '推荐运动方案',
          '睡眠质量改善',
          '压力缓解方法'
        ];
      }
      
      this.setData({
        quickReplies: quickReplies
      });
    },

    // 加载聊天历史
    async loadChatHistory() {
      const userID = this.getUserID()
      if (!userID) {
        console.log('用户ID为空，跳过加载聊天历史')
        return
      }

      console.log('开始加载聊天历史，用户ID:', userID)

      try {
        // 检查是否有活跃会话（1小时内有对话）
        console.log('正在获取活跃会话...')
        const activeSessionResponse = await api.chatAPI.getActiveSession(userID)
        console.log('活跃会话响应:', activeSessionResponse)
        
        if (activeSessionResponse.success && activeSessionResponse.data) {
          // 有活跃会话，使用该会话
          const activeSession = activeSessionResponse.data
          console.log('找到活跃会话:', activeSession)
          
          this.setData({
            sessionID: activeSession.id
          })

          // 获取活跃会话的消息历史
          console.log('正在获取消息历史...')
          const messagesResponse = await api.chatAPI.getMessages(activeSession.id, userID, 1000, 0)
          console.log('消息历史响应:', messagesResponse)
          
          if (messagesResponse.success && messagesResponse.data) {
            // 后端返回的数据结构是 {data: messages, total: count}
            const messagesData = messagesResponse.data.data || messagesResponse.data;
            console.log('消息数据:', messagesData)
            
            const messages = Array.isArray(messagesData) ? messagesData.map(msg => ({
              type: 'text',
              content: msg.content,
              sender: msg.sender,
              timestamp: new Date(msg.created_at).getTime(),
              timeStr: this.formatTime(new Date(msg.created_at).getTime())
            })) : [];
            
            console.log('处理后的消息:', messages)
            
            if (messages.length > 0) {
              // 有历史对话时隐藏快捷回复
              this.setData({
                chatMessages: messages,
                showQuickReplies: false
              })
              // 滚动到底部
              this.scrollToBottom()
            } else {
              // 没有历史对话时显示快捷回复
              this.setData({
                chatMessages: messages,
                showQuickReplies: true
              })
              // 发送欢迎消息（有延迟，避免与新对话创建冲突）
              this.sendWelcomeMessage()
            }
          } else {
            console.log('消息响应不成功或数据为空')
            // 没有消息时显示快捷回复
            this.setData({
              showQuickReplies: true
            })
            // 发送欢迎消息
            this.sendWelcomeMessage()
          }
        } else {
          // 没有活跃会话，清空当前会话ID，准备创建新会话
          console.log('没有找到活跃会话')
          this.setData({
            sessionID: '',
            chatMessages: [],
            showQuickReplies: true // 新会话时显示快捷回复
          })
          // 发送欢迎消息（有延迟，避免与新对话创建冲突）
          this.sendWelcomeMessage()
        }
      } catch (error) {
        console.error('加载聊天历史失败:', error)
        // 出错时也清空会话，准备创建新会话
        this.setData({
          sessionID: '',
          chatMessages: [],
          showQuickReplies: true // 出错时显示快捷回复
        })
        // 发送欢迎消息（有延迟，避免与新对话创建冲突）
        this.sendWelcomeMessage()
      }
    },

    // 更新当前时间
    updateCurrentTime() {
      const now = new Date()
      const timeStr = this.formatTime(now.getTime())
      this.setData({
        currentTime: timeStr
      })
    },

    // 格式化时间
    formatTime(timestamp) {
      const date = new Date(timestamp)
      const hours = date.getHours().toString().padStart(2, '0')
      const minutes = date.getMinutes().toString().padStart(2, '0')
      return `${hours}:${minutes}`
    },

    // 滚动到底部
    scrollToBottom() {
      setTimeout(() => {
        const query = this.createSelectorQuery()
        query.select('.chat-messages').scrollOffset((res) => {
          if (res) {
            this.setData({
              scrollTop: res.scrollHeight
            })
          }
        }).exec()
      }, 100)
    },

    // 滚动到顶部处理
    onScrollToUpper() {
      this.setData({
        showScrollTip: true
      })
      
      // 3秒后隐藏提示
      setTimeout(() => {
        this.setData({
          showScrollTip: false
        })
      }, 3000)
    },

    // 阻止冒泡
    stopPropagation() {
      // 阻止点击弹窗内容时关闭弹窗
    },

    // 处理遮罩点击
    handleMaskTap() {
      if (!this.data.stickyMode) {
        this.closePopup()
      }
    },

    // 关闭弹窗
    closePopup() {
      this.triggerEvent('close')
    },

    // 创建新对话
    createNewChat() {
      wx.showModal({
        title: '创建新对话',
        content: '确定要开始新的对话吗？当前对话记录将保存到使用记录中。',
        success: (res) => {
          if (res.confirm) {
            // 清空当前会话数据
            this.setData({
              chatMessages: [],
              sessionID: '',
              showQuickReplies: true,
              welcomeMessageSent: false // 重置欢迎消息标志
            })
            
            // 发送欢迎消息（移除延迟，立即发送）
            this.sendWelcomeMessageImmediate()
            
            wx.showToast({
              title: '新对话已创建',
              icon: 'success',
              duration: 1500
            })
          }
        }
      })
    },

    // 切换常驻模式
    toggleSticky() {
      const newStickyMode = !this.data.stickyMode
      this.setData({
        stickyMode: newStickyMode
      })
      
      this.triggerEvent('toggleSticky', {
        isSticky: newStickyMode
      })
      
      // 更新全局状态
      app.globalData.alwaysShowChat = newStickyMode
    },

    // 快捷回复点击
    onQuickReplyTap(e) {
      const text = e.currentTarget.dataset.text
      this.setData({
        inputText: text
      })
      this.sendMessage()
    },

    // 输入文本变化
    onInput(e) {
      const value = e.detail.value
      this.setData({
        inputText: value
      })
    },

    // 切换输入工具面板
    toggleInputTools() {
      const newState = !this.data.showInputTools
      this.setData({
        showInputTools: newState
      })
    },

    // 发送消息
    async sendMessage() {
      const content = this.data.inputText.trim()
      if (!content) return

      // 获取用户ID
      const userID = this.getUserID()
      if (!userID) {
        wx.showToast({
          title: '请先登录',
          icon: 'none',
          duration: 2000
        })
        return
      }

      // 创建用户消息对象
      const userMessage = {
        type: 'text',
        content: content,
        sender: 'user',
        timestamp: Date.now()
      }

      // 添加用户消息到界面
      this.addMessage(userMessage)

      // 清空输入框
      this.setData({
        inputText: ''
      })

      // 隐藏快捷回复
      this.setData({
        showQuickReplies: false
      })

      // 显示AI正在输入状态
      this.setData({
        isTyping: true
      })

      try {
        // 获取或创建会话ID
        let sessionID = this.data.sessionID
        
        if (!sessionID) {
          // 创建新会话
          const sessionResponse = await api.chatAPI.createSession(userID, '健康咨询')
          if (sessionResponse.success && sessionResponse.data) {
            sessionID = sessionResponse.data.id
            this.setData({
              sessionID: sessionID
            })
            // 记录新会话创建
            await usageStatsManager.recordNewChatSession(sessionID)
          }
        } else {
          // 记录对话（检查会话ID和时间间隔）
          await usageStatsManager.recordChat(sessionID)
        }

        // 使用流式API发送消息
        const requestTask = await api.chatAPI.sendMessageStream(
          sessionID,
          userID,
          userMessage.content,
          // onData回调 - 接收流式数据
          (chunk) => {
            // 检查是否已有AI消息，如果没有则创建
            let messages = [...this.data.chatMessages]
            let lastMessage = messages[messages.length - 1]
        
            if (!lastMessage || lastMessage.sender !== 'ai') {
              // 创建新的AI消息
          const aiMessage = {
            type: 'text',
                content: chunk,
            sender: 'ai',
            timestamp: Date.now(),
            timeStr: this.formatTime(Date.now())
          }
              messages.push(aiMessage)
            } else {
              // 更新现有AI消息
              lastMessage.content += chunk
            }
            
            this.setData({
              chatMessages: messages,
              isTyping: false
            })
            this.scrollToBottom()
          },
          // onError回调
          (error) => {
            console.error('AI响应错误:', error)
            this.setData({
              isTyping: false
            })
            wx.showToast({
              title: 'AI响应失败',
              icon: 'none'
            })
          },
          // onDone回调
          () => {
            this.setData({
              isTyping: false
            })
            
            // 检查是否有信息更新（这里需要从其他地方获取）
          }
        )
        
      } catch (error) {
        console.error('发送消息失败:', error)
        wx.showToast({
          title: '网络连接失败，使用本地模式',
          icon: 'none',
          duration: 2000
        })
        // 使用本地模拟回复作为备选
        this.simulateAIResponse(userMessage.content)
      } finally {
        this.setData({
          isTyping: false
        })
      }
    },

    // 获取用户ID
    getUserID() {
      const app = getApp()
      const globalUserID = app.globalData.userID
      const storageUserID = wx.getStorageSync('userID')
      const userID = globalUserID || storageUserID || null
      
      return userID
    },

    // 添加消息
    addMessage(message) {
      const messageWithTime = {
        ...message,
        timeStr: this.formatTime(message.timestamp)
      }

      // 添加到本地消息列表
      const messages = [...this.data.chatMessages, messageWithTime]
      this.setData({
        chatMessages: messages
      })

      // 添加到全局聊天记录
      app.addChatMessage(message)

      // 滚动到底部
      this.scrollToBottom()
    },

    // 发送给AI处理
    async sendToAI(text) {
      // 显示打字中状态
      this.setData({
        isTyping: true
      })
      this.scrollToBottom()

      // 获取用户ID和会话ID
      const userID = this.getUserID()
      let sessionID = this.data.sessionID

      // 检查当前会话是否活跃（1小时内有对话）
      if (sessionID) {
        try {
          const activeSessionResponse = await api.chatAPI.getActiveSession(userID)
          if (!activeSessionResponse.success || !activeSessionResponse.data || activeSessionResponse.data.id !== sessionID) {
            // 当前会话不活跃，清空会话ID，准备创建新会话
            sessionID = ''
            this.setData({
              sessionID: '',
              chatMessages: []
            })
          }
        } catch (error) {
          console.error('检查会话活跃状态失败:', error)
          // 出错时也清空会话，准备创建新会话
          sessionID = ''
          this.setData({
            sessionID: '',
            chatMessages: []
          })
        }
      }

      // 如果没有会话ID，创建新会话
      if (!sessionID) {
        try {
          const sessionResponse = await api.chatAPI.createSession(userID, '新对话')
          if (sessionResponse.success) {
            sessionID = sessionResponse.data.id
            this.setData({
              sessionID: sessionID
            })
          }
        } catch (error) {
          console.error('创建会话失败:', error)
          this.setData({
            isTyping: false
          })
          wx.showToast({
            title: '创建会话失败',
            icon: 'none'
          })
          return
        }
      }

      // 创建AI消息对象
        const aiMessage = {
          type: 'text',
        content: '',
          sender: 'ai',
          timestamp: Date.now()
        }

      // 添加空的AI消息到界面
      this.addMessage(aiMessage)

      // 调用流式AI接口
      try {
        await api.chatAPI.sendMessageStream(
          sessionID,
          userID,
          text,
          // onData回调 - 接收流式数据
          (chunk) => {
            // 更新AI消息内容
            const messages = [...this.data.chatMessages]
            const lastMessage = messages[messages.length - 1]
            if (lastMessage && lastMessage.sender === 'ai') {
              lastMessage.content += chunk
              this.setData({
                chatMessages: messages
              })
              this.scrollToBottom()
            }
          },
          // onError回调
          (error) => {
            console.error('AI响应错误:', error)
        this.setData({
          isTyping: false
        })
            wx.showToast({
              title: 'AI响应失败',
              icon: 'none'
            })
          },
          // onDone回调
          () => {
            this.setData({
              isTyping: false
            })
        // 如果是特殊功能，可能需要后续操作
        this.handleSpecialCommands(text)
          }
        )
      } catch (error) {
        console.error('调用AI接口失败:', error)
        this.setData({
          isTyping: false
        })
        wx.showToast({
          title: 'AI服务调用失败',
          icon: 'none'
        })
      }
    },

    // 生成AI回复
    generateAIResponse(userText) {
      const text = userText.toLowerCase()
      
      // 健康饮食相关
      if (text.includes('饮食') || text.includes('吃') || text.includes('营养')) {
        return `🍎 关于健康饮食，我为您推荐：

• 多吃蔬菜水果（每天5-9份）
• 选择全谷物食品
• 适量优质蛋白质（鱼、蛋、豆类）
• 减少加工食品和糖分
• 保持充足的水分摄入

您想了解具体的饮食搭配方案吗？我可以根据您的身体状况制定个性化建议！`
      }

      // 运动健身相关
      if (text.includes('运动') || text.includes('锻炼') || text.includes('健身') || text.includes('减肥')) {
        return `🏃‍♂️ 运动是健康的关键！我为您推荐：

**有氧运动：**
• 快走：每天30分钟
• 游泳：全身运动，关节友好
• 骑车：低冲击有氧运动

**力量训练：**
• 每周2-3次
• 针对主要肌群
• 循序渐进增加强度

您目前的运动水平如何？我可以为您制定个性化的运动计划！`
      }

      // 健康档案相关
      if (text.includes('档案') || text.includes('资料') || text.includes('标签')) {
        return `📊 健康档案可以帮您：

• 记录身体指标变化
• 分析健康趋势
• 生成个性化建议
• 追踪目标完成情况

点击"个人健康档案"查看您的详细信息，或告诉我您想更新哪些健康数据？`
      }

      // 体重管理相关
      if (text.includes('减重') || text.includes('瘦身') || text.includes('体重')) {
        return `⚖️ 健康减重的关键要素：

**饮食控制（70%）：**
• 控制总热量摄入
• 增加蛋白质比例
• 减少精制碳水化合物

**运动锻炼（20%）：**
• 有氧运动燃脂
• 力量训练保持肌肉

**生活习惯（10%）：**
• 充足睡眠
• 压力管理
• 规律作息

您的目标体重是多少？我来帮您制定可行的计划！`
      }

      // 睡眠相关
      if (text.includes('睡眠') || text.includes('失眠') || text.includes('睡觉')) {
        return `😴 改善睡眠质量的方法：

**睡前准备：**
• 保持规律作息时间
• 睡前1小时避免使用电子设备
• 创造舒适的睡眠环境

**生活习惯：**
• 避免睡前摄入咖啡因
• 适量运动，但避免睡前剧烈运动
• 睡前可以尝试冥想或深呼吸

**如果失眠：**
• 不要强迫自己入睡
• 可以起床做些轻松的事情
• 避免在床上做与睡眠无关的事情

您最近睡眠质量如何？我可以提供更具体的建议。`
      }

      // 压力管理相关
      if (text.includes('压力') || text.includes('焦虑') || text.includes('紧张') || text.includes('放松')) {
        return `🧘‍♀️ 压力管理技巧：

**即时缓解：**
• 深呼吸练习（4-7-8呼吸法）
• 渐进性肌肉放松
• 短暂休息和散步

**长期管理：**
• 规律运动释放内啡肽
• 培养兴趣爱好
• 学习时间管理技巧

**寻求支持：**
• 与朋友家人交流
• 考虑专业心理咨询
• 加入支持小组

您目前面临什么压力？我可以提供更针对性的建议。`
      }

      // 如果无法识别用户问题，返回错误信息
      return `抱歉，我暂时无法理解您的问题。请尝试以下方式：

• 使用更具体的描述
• 询问健康饮食、运动健身、睡眠管理、压力缓解等话题
• 或者直接使用我们的专业分析功能：
  - 🍽️ 智能饮食推荐
  - 🏥 中医体质分析
  - 🏃‍♂️ 运动姿势分析

您想了解哪个方面的健康建议呢？`
    },

    // 处理特殊命令
    handleSpecialCommands(text) {
      if (text.includes('档案') || text.includes('标签')) {
        // 可以触发跳转到档案页面的提示
        setTimeout(() => {
          const tipMessage = {
            type: 'text',
            content: '💡 小贴士：您可以点击右下角的悬浮按钮，快速跳转到健康档案页面查看详细信息～',
            sender: 'ai',
            timestamp: Date.now(),
            timeStr: this.formatTime(Date.now())
          }
          this.addMessage(tipMessage)
        }, 2000)
      }
    },

    // 选择图片
    chooseImage() {
      this.setData({
        showInputTools: false
      })
      wx.chooseMedia({
        count: 1,
        mediaType: ['image'],
        sourceType: ['album'],
        success: (res) => {
          const imagePath = res.tempFiles[0].tempFilePath
          this.sendImageMessage(imagePath)
        },
        fail: (error) => {
          console.error('选择图片失败:', error)
          wx.showToast({
            title: '选择图片失败',
            icon: 'none'
          })
        }
      })
    },

    // 拍照
    takePhoto() {
      this.setData({
        showInputTools: false
      })
      wx.chooseMedia({
        count: 1,
        mediaType: ['image'],
        sourceType: ['camera'],
        success: (res) => {
          const imagePath = res.tempFiles[0].tempFilePath
          this.sendImageMessage(imagePath)
        },
        fail: (error) => {
          console.error('拍照失败:', error)
          wx.showToast({
            title: '拍照失败',
            icon: 'none'
          })
        }
      })
    },

    // 显示语音输入
    showVoiceInput() {
      this.setData({
        showInputTools: false
      })
      wx.showToast({
        title: '语音输入功能开发中',
        icon: 'none'
      })
    },

    // 显示位置
    showLocation() {
      this.setData({
        showInputTools: false
      })
      wx.showToast({
        title: '位置功能开发中',
        icon: 'none'
      })
    },

    // 发送图片消息
    sendImageMessage(imagePath) {
      const message = {
        type: 'image',
        content: imagePath,
        sender: 'user',
        timestamp: Date.now(),
        timeStr: this.formatTime(Date.now())
      }

      this.addMessage(message)
      this.scrollToBottom()

      // 模拟AI回复
      setTimeout(() => {
        this.simulateAIResponse('我看到了您发送的图片，让我来分析一下...')
      }, 1000)
    },

    // 模拟AI回复
    simulateAIResponse(userMessage) {
      this.setData({
        isTyping: true
      })

      // 根据用户消息生成智能回复
      let aiResponse = ''
      
      if (userMessage.includes('健康饮食') || userMessage.includes('饮食')) {
        aiResponse = `🍎 关于健康饮食，我建议您：

1. **均衡营养**：每天摄入足够的蛋白质、碳水化合物、脂肪、维生素和矿物质

2. **多吃蔬果**：每天至少5份蔬菜水果，补充膳食纤维和维生素

3. **控制热量**：根据您的活动量调整热量摄入

4. **多喝水**：每天至少8杯水，保持身体水分

5. **少油少盐**：减少油炸食品和高盐食物的摄入

需要我为您制定个性化的饮食计划吗？`
      } else if (userMessage.includes('运动') || userMessage.includes('健身')) {
        aiResponse = `🏃‍♂️ 运动建议：

1. **有氧运动**：每周3-5次，每次30-60分钟
   - 快走、慢跑、游泳、骑自行车

2. **力量训练**：每周2-3次
   - 俯卧撑、深蹲、平板支撑

3. **柔韧性训练**：每周2-3次
   - 瑜伽、拉伸运动

4. **循序渐进**：从低强度开始，逐渐增加强度

5. **注意安全**：运动前热身，运动后放松

您想了解哪种运动方式？我可以为您制定详细的运动计划！`
      } else if (userMessage.includes('健康档案') || userMessage.includes('档案')) {
        aiResponse = `📊 您的健康档案包含：

• **基础信息**：身高、体重、BMI等
• **健康目标**：减重、增肌、改善睡眠等
• **生活习惯**：饮食、运动、睡眠习惯
• **健康标签**：AI生成的个性化健康标签
• **健康得分**：综合健康评估分数

我可以帮您：
1. 更新健康数据
2. 分析健康趋势
3. 制定改善计划
4. 生成健康报告

需要我帮您查看或更新哪项信息？`
      } else if (userMessage.includes('报告') || userMessage.includes('分析')) {
        aiResponse = `📈 健康报告分析：

基于您的健康数据，我为您生成了一份综合健康报告：

**健康得分：85分** ⭐⭐⭐⭐⭐

**优势方面：**
✅ 作息规律，睡眠质量良好
✅ 运动习惯稳定
✅ 饮食结构相对合理

**需要改善：**
⚠️ 久坐时间较长，建议增加活动量
⚠️ 水果摄入不足，建议每天增加1-2份
⚠️ 压力管理需要加强

**个性化建议：**
1. 每小时起身活动5分钟
2. 增加水果和坚果的摄入
3. 尝试冥想或深呼吸练习

需要我为您制定详细的改善计划吗？`
      } else {
        aiResponse = `🤖 您好！我是AI健康助手小巧，很高兴为您服务！

我可以帮您：
• 📊 分析健康数据和趋势
• 🍎 制定个性化饮食方案
• 🏃‍♂️ 推荐适合的运动计划
• 💡 解答健康相关问题
• 📈 生成健康报告

请告诉我您想了解什么，我会为您提供专业的健康建议！

您也可以：
1. 发送照片让我分析
2. 询问具体的健康问题
3. 查看您的健康档案
4. 获取个性化建议`
      }

      setTimeout(() => {
        this.setData({
          isTyping: false
        })
        
        const aiMessage = {
          type: 'text',
          content: aiResponse,
          sender: 'ai',
          timestamp: Date.now(),
          timeStr: this.formatTime(Date.now())
        }
        
        this.addMessage(aiMessage)
        this.scrollToBottom()
      }, 1500 + Math.random() * 1000) // 随机延迟，模拟真实对话
    },

    // 检查并更新用户信息
    async checkAndUpdateUserInfo(userMessageContent) {
      const userID = this.getUserID()
      if (!userID) {
        return
      }

      // 简单的信息提取逻辑（与后端保持一致）
      const extractedInfo = this.extractUserInfo(userMessageContent)
      
      if (Object.keys(extractedInfo).length > 0) {
        try {
          // 分离基本信息和健康档案信息
          const userInfo = {}
          const healthProfileInfo = {}
          
          // 基本信息
          if (extractedInfo.age) userInfo.age = extractedInfo.age
          if (extractedInfo.gender) userInfo.gender = extractedInfo.gender
          if (extractedInfo.height) userInfo.height = extractedInfo.height
          if (extractedInfo.weight) userInfo.weight = extractedInfo.weight
          
          // 健康档案信息
          if (extractedInfo.healthGoal) healthProfileInfo.healthGoal = extractedInfo.healthGoal
          if (extractedInfo.exerciseFrequency) healthProfileInfo.exerciseFrequency = extractedInfo.exerciseFrequency
          if (extractedInfo.dietPreference) healthProfileInfo.dietPreference = extractedInfo.dietPreference
          if (extractedInfo.sleepQuality) healthProfileInfo.sleepQuality = extractedInfo.sleepQuality
          if (extractedInfo.stressLevel) healthProfileInfo.stressLevel = extractedInfo.stressLevel
          if (extractedInfo.smoking) healthProfileInfo.smoking = extractedInfo.smoking
          if (extractedInfo.drinking) healthProfileInfo.drinking = extractedInfo.drinking
          if (extractedInfo.workType) healthProfileInfo.workType = extractedInfo.workType
          
          // 更新用户基本信息
          if (Object.keys(userInfo).length > 0) {
            const userResponse = await this.updateUserInfo(userID, userInfo)
            if (userResponse.success) {
              console.log('用户基本信息更新成功')
            }
          }
          
          // 更新健康档案信息
          if (Object.keys(healthProfileInfo).length > 0) {
            const healthResponse = await api.chatAPI.updateHealthProfile(userID, healthProfileInfo)
            if (healthResponse.success) {
              console.log('健康档案信息更新成功')
            }
          }
        } catch (error) {
          console.error('更新用户信息失败:', error)
        }
      }
    },

    // 提取用户信息
    extractUserInfo(message) {
      const info = {}
      const lowerMessage = message.toLowerCase()
      
      // 提取年龄
      const ageMatch = lowerMessage.match(/(\d+)\s*岁/)
      if (ageMatch) {
        info.age = parseInt(ageMatch[1])
      }
      
      // 提取性别
      if (lowerMessage.includes('男')) {
        info.gender = '男'
      } else if (lowerMessage.includes('女')) {
        info.gender = '女'
      }
      
      // 提取身高
      const heightMatch = lowerMessage.match(/(\d+(?:\.\d+)?)\s*cm/)
      if (heightMatch) {
        info.height = parseFloat(heightMatch[1])
      }
      
      // 提取体重
      const weightMatch = lowerMessage.match(/(\d+(?:\.\d+)?)\s*kg/)
      if (weightMatch) {
        info.weight = parseFloat(weightMatch[1])
      }
      
      return info
    },

    // 更新用户信息API调用
    async updateUserInfo(userID, userInfo) {
      return new Promise((resolve, reject) => {
        wx.request({
          url: api.user.update,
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

    // 通知健康档案页面刷新
    notifyHealthProfileUpdate() {
      console.log('开始通知健康档案页面刷新')
      const pages = getCurrentPages();
      console.log('当前页面栈:', pages.map(p => p.route))
      
      // 查找健康档案页面
      for (let i = pages.length - 1; i >= 0; i--) {
        const page = pages[i];
        if (page && page.route && page.route.includes('health-profile')) {
          console.log('找到健康档案页面:', page.route)
          if (page.refreshHealthProfile && typeof page.refreshHealthProfile === 'function') {
            console.log('调用健康档案页面刷新方法')
            page.refreshHealthProfile();
            return;
          } else {
            console.log('健康档案页面没有refreshHealthProfile方法')
          }
        }
      }
      
      // 如果没有找到健康档案页面，尝试通过事件总线通知
      console.log('未找到健康档案页面，尝试通过事件总线通知')
      const app = getApp();
      if (app && app.globalData) {
        app.globalData.needRefreshHealthProfile = true;
        console.log('已设置全局刷新标志')
        
        // 延迟通知，确保页面有时间响应
        setTimeout(() => {
          if (app.globalData.needRefreshHealthProfile) {
            console.log('全局刷新标志仍然存在，尝试再次通知')
            // 可以在这里添加其他通知机制
          }
        }, 2000);
      }
    },

    // 复制消息内容
    copyMessage(e) {
      const content = e.currentTarget.dataset.content
      if (!content) {
        wx.showToast({
          title: '没有可复制的内容',
          icon: 'none'
        })
        return
      }

      // 复制到剪贴板
      wx.setClipboardData({
        data: content,
        success: () => {
          wx.showToast({
            title: '已复制到剪贴板',
            icon: 'success',
            duration: 1500
          })
        },
        fail: () => {
          wx.showToast({
            title: '复制失败',
            icon: 'none'
          })
        }
      })
    }
  }
}) 