const app = getApp()

Page({
  data: {
    // 用户信息
    userInfo: {},
    
    // 标签数据
    tags: [],
    physicalTags: [],
    habitTags: [],
    goalTags: [],
    conditionTags: [],
    
    // 时间信息
    lastUpdateTime: '',
    
    // 页面状态
    chatVisible: false,
    floatingAIVisible: true
  },

  onLoad() {
    console.log('健康档案页面加载')
    this.loadUserProfile()
  },

  onShow() {
    // 页面显示时刷新数据
    this.loadUserProfile()
  },

  // 加载用户画像数据
  loadUserProfile() {
    const profile = app.globalData.userProfile
    
    if (profile && profile.tags && profile.tags.length > 0) {
      this.processUserTags(profile.tags)
      this.setData({
        tags: profile.tags,
        lastUpdateTime: this.formatUpdateTime(profile.lastUpdate)
      })
    } else {
      // 初始化示例标签（用于演示）
      this.initExampleTags()
    }
  },

  // 初始化示例标签
  initExampleTags() {
    const exampleTags = [
      { text: '熬夜党', category: 'habit' },
      { text: '外卖依赖', category: 'habit' },
      { text: '想瘦肚子', category: 'goal' },
      { text: '膝盖不适', category: 'condition' },
      { text: '容易疲劳', category: 'physical' },
      { text: '作息不规律', category: 'habit' },
      { text: '增强体质', category: 'goal' },
      { text: '腰酸背痛', category: 'condition' }
    ]

    this.processUserTags(exampleTags)
    this.setData({
      tags: exampleTags,
      lastUpdateTime: this.formatUpdateTime(Date.now())
    })

    // 保存到全局状态
    app.saveUserProfile({
      tags: exampleTags,
      basicInfo: {},
      lastUpdate: Date.now()
    })
  },

  // 处理用户标签分类
  processUserTags(tags) {
    const categorized = {
      physical: [],
      habit: [],
      goal: [],
      condition: []
    }

    tags.forEach(tag => {
      const tagText = typeof tag === 'string' ? tag : tag.text
      const category = typeof tag === 'object' ? tag.category : 'physical'
      
      if (categorized[category]) {
        categorized[category].push(tagText)
      }
    })

    this.setData({
      physicalTags: categorized.physical,
      habitTags: categorized.habit,
      goalTags: categorized.goal,
      conditionTags: categorized.condition
    })
  },

  // 格式化更新时间
  formatUpdateTime(timestamp) {
    if (!timestamp) return '暂无更新'
    
    const date = new Date(timestamp)
    const now = new Date()
    const diff = now - date
    
    if (diff < 60000) { // 1分钟内
      return '刚刚更新'
    } else if (diff < 3600000) { // 1小时内
      return `${Math.floor(diff / 60000)}分钟前`
    } else if (diff < 86400000) { // 1天内
      return `${Math.floor(diff / 3600000)}小时前`
    } else {
      return `${date.getMonth() + 1}月${date.getDate()}日`
    }
  },

  // 返回主界面
  backToMain() {
    wx.navigateBack({
      fail: () => {
        // 如果无法返回，则跳转到首页
        wx.reLaunch({
          url: '/pages/index/index'
        })
      }
    })
  },

  // 编辑档案
  editProfile() {
    wx.showToast({
      title: '功能开发中',
      icon: 'none'
    })
  },

  // 编辑标签
  editTag(e) {
    const tag = e.currentTarget.dataset.tag
    
    wx.showActionSheet({
      itemList: ['编辑标签', '删除标签'],
      success: (res) => {
        if (res.tapIndex === 0) {
          this.editTagText(tag)
        } else if (res.tapIndex === 1) {
          this.deleteTag(tag)
        }
      }
    })
  },

  // 编辑标签文本
  editTagText(tag) {
    wx.showModal({
      title: '编辑标签',
      content: `当前标签：${tag}`,
      editable: true,
      placeholderText: '请输入新的标签名称',
      success: (res) => {
        if (res.confirm && res.content.trim()) {
          this.updateTag(tag, res.content.trim())
        }
      }
    })
  },

  // 更新标签
  updateTag(oldTag, newTag) {
    const profile = app.globalData.userProfile
    if (profile && profile.tags) {
      const updatedTags = profile.tags.map(tag => {
        if (typeof tag === 'string') {
          return tag === oldTag ? newTag : tag
        } else {
          return tag.text === oldTag ? { ...tag, text: newTag } : tag
        }
      })

      const updatedProfile = {
        ...profile,
        tags: updatedTags,
        lastUpdate: Date.now()
      }

      app.saveUserProfile(updatedProfile)
      this.loadUserProfile()

      wx.showToast({
        title: '标签已更新',
        icon: 'success'
      })
    }
  },

  // 删除标签
  deleteTag(tag) {
    wx.showModal({
      title: '删除标签',
      content: `确定要删除标签"${tag}"吗？`,
      success: (res) => {
        if (res.confirm) {
          const profile = app.globalData.userProfile
          if (profile && profile.tags) {
            const updatedTags = profile.tags.filter(t => {
              const tagText = typeof t === 'string' ? t : t.text
              return tagText !== tag
            })

            const updatedProfile = {
              ...profile,
              tags: updatedTags,
              lastUpdate: Date.now()
            }

            app.saveUserProfile(updatedProfile)
            this.loadUserProfile()

            wx.showToast({
              title: '标签已删除',
              icon: 'success'
            })
          }
        }
      }
    })
  },

  // 添加自定义标签
  addCustomTag() {
    wx.showModal({
      title: '添加标签',
      content: '请输入新标签',
      editable: true,
      placeholderText: '例如：爱运动、想减肥等',
      success: (res) => {
        if (res.confirm && res.content.trim()) {
          this.addNewTag(res.content.trim())
        }
      }
    })
  },

  // 添加新标签
  addNewTag(tagText) {
    const profile = app.globalData.userProfile || { tags: [], basicInfo: {} }
    
    // 检查标签是否已存在
    const exists = profile.tags.some(tag => {
      const text = typeof tag === 'string' ? tag : tag.text
      return text === tagText
    })

    if (exists) {
      wx.showToast({
        title: '标签已存在',
        icon: 'none'
      })
      return
    }

    // 添加新标签（默认分类为习惯）
    const newTag = {
      text: tagText,
      category: 'habit'
    }

    const updatedProfile = {
      ...profile,
      tags: [...profile.tags, newTag],
      lastUpdate: Date.now()
    }

    app.saveUserProfile(updatedProfile)
    this.loadUserProfile()

    wx.showToast({
      title: '标签已添加',
      icon: 'success'
    })
  },

  // 开始聊天
  startChat() {
    this.setData({
      chatVisible: true,
      floatingAIVisible: false
    })
  },

  // 从悬浮AI打开聊天
  showChatFromFloating() {
    this.setData({
      chatVisible: true,
      floatingAIVisible: false
    })
  },

  // 关闭聊天弹窗
  closeChatPopup() {
    this.setData({
      chatVisible: false,
      floatingAIVisible: true
    })
  },

  // 切换常驻模式
  toggleStickyMode(e) {
    const { sticky } = e.detail
    app.globalData.alwaysShowChat = sticky
    
    if (sticky) {
      this.setData({
        floatingAIVisible: false
      })
    }
  }
}) 