const app = getApp()

// 引入API配置
const api = require('../../config/api.js')

Page({
  data: {
    isLoading: false,
    userInfo: {
      avatarUrl: '',
      nickName: '健康用户' // 使用默认昵称
    }
  },

  onLoad() {
    console.log('登录页面加载')
    // 检查是否已经登录
    this.checkLoginStatus()
  },

  onShow() {
    // 页面显示时检查登录状态
    this.checkLoginStatus()
  },

  // 检查登录状态
  checkLoginStatus() {
    const userInfo = wx.getStorageSync('userInfo')
    const hasVisited = wx.getStorageSync('hasVisited')
    
    if (userInfo && hasVisited) {
      console.log('用户已登录，跳转到主页')
      this.redirectToMain()
    }
  },

  // 处理头像选择 - 直接弹出微信头像选择器
  onChooseAvatar(e) {
    console.log('头像选择事件:', e)
    
    try {
      const { avatarUrl } = e.detail
      
      if (!avatarUrl) {
        console.error('头像URL为空')
        wx.showToast({
          title: '头像选择失败，请重试',
          icon: 'none'
        })
        return
      }
      
      this.setData({
        'userInfo.avatarUrl': avatarUrl,
        isLoading: true
      })
      
      console.log('头像已选择:', avatarUrl)
      
      // 调用后端API注册用户
      this.registerUser(avatarUrl)
    } catch (error) {
      console.error('头像选择处理失败:', error)
      wx.showToast({
        title: '头像选择失败，请重试',
        icon: 'none'
      })
      this.setData({
        isLoading: false
      })
    }
  },

  // 注册用户到后端
  async registerUser(avatarUrl) {
    try {
      // 首先检查本地是否已有用户信息
      const existingUserID = wx.getStorageSync('userID')
      const existingOpenID = wx.getStorageSync('openID')
      
      let userData
      let isExistingUser = false
      
      if (existingUserID && existingOpenID) {
        // 使用现有用户信息
        userData = {
          open_id: existingOpenID,
          nickname: this.data.userInfo.nickName,
          avatar: avatarUrl,
          gender: '',
          age: 0,
          height: '',
          weight: ''
        }
        isExistingUser = true
        console.log('使用现有用户信息:', existingUserID)
      } else {
        // 创建新用户
        const openid = this.generateOpenID(avatarUrl)
        userData = {
          open_id: openid,
          nickname: this.data.userInfo.nickName,
          avatar: avatarUrl,
          gender: '',
          age: 0,
          height: '',
          weight: ''
        }
        console.log('创建新用户:', openid)
      }

      console.log('注册用户数据:', userData)

      // 调用后端注册API
      const response = await this.callRegisterAPI(userData)
      
      if (response.success) {
        console.log('用户注册成功:', response.data)
        
        // 保存用户信息到本地存储
        const userInfo = {
          ...this.data.userInfo,
          openId: response.data.open_id,
          userId: response.data.user_id
        }
        
        this.handleLoginSuccess(userInfo)
      } else {
        console.error('用户注册失败:', response.message)
        this.handleLoginFail({ errMsg: response.message })
      }
    } catch (error) {
      console.error('注册用户失败:', error)
      this.handleLoginFail(error)
    }
  },

  // 生成临时的openid
  generateOpenID(avatarUrl) {
    // 简单的hash函数，实际项目中应该使用微信的openid
    let hash = 0
    for (let i = 0; i < avatarUrl.length; i++) {
      const char = avatarUrl.charCodeAt(i)
      hash = ((hash << 5) - hash) + char
      hash = hash & hash // 转换为32位整数
    }
    return 'temp_openid_' + Math.abs(hash).toString(36)
  },

  // 调用注册API
  callRegisterAPI(userData) {
    return new Promise((resolve, reject) => {
      console.log('开始注册请求，URL:', api.user.register)
      console.log('请求数据:', userData)
      
      const requestTask = wx.request({
        url: api.user.register,
        method: 'POST',
        data: userData,
        header: {
          'Content-Type': 'application/json'
        },
        timeout: 30000, // 30秒超时
        success: (res) => {
          console.log('注册请求成功，状态码:', res.statusCode)
          console.log('响应数据:', res.data)
          if (res.statusCode === 200) {
            resolve(res.data)
          } else {
            reject(new Error(`请求失败: ${res.statusCode}`))
          }
        },
        fail: (err) => {
          console.error('注册请求失败:', err)
          reject(err)
        }
      })
      
      // 添加请求超时监听
      setTimeout(() => {
        console.log('请求超时检查...')
      }, 5000)
    })
  },

  // 处理登录成功
  handleLoginSuccess(userInfo) {
    console.log('登录成功，用户信息:', userInfo)

    // 保存用户信息到本地存储
    wx.setStorageSync('userInfo', userInfo)
    wx.setStorageSync('hasVisited', true)
    wx.setStorageSync('userAvatar', userInfo.avatarUrl)
    wx.setStorageSync('firstLoginDate', new Date().toISOString())
    
    // 保存用户ID到本地存储和全局数据
    wx.setStorageSync('userID', userInfo.userId || userInfo.user_id)
    wx.setStorageSync('openID', userInfo.openId || userInfo.open_id)

    // 更新全局数据
    app.globalData.userInfo = userInfo
    app.globalData.isLoggedIn = true
    app.globalData.userID = userInfo.userId || userInfo.user_id
    app.globalData.openID = userInfo.openId || userInfo.open_id

    // 显示成功提示
    wx.showToast({
      title: '登录成功',
      icon: 'success',
      duration: 1500
    })

    // 延迟跳转，让用户看到成功提示
    setTimeout(() => {
      this.redirectToMain()
    }, 1500)
  },

  // 处理登录失败
  handleLoginFail(err) {
    console.error('登录失败:', err)
    
    this.setData({ isLoading: false })

    // 根据错误类型显示不同的提示
    if (err.errMsg) {
      if (err.errMsg.includes('cancel') || err.errMsg.includes('deny')) {
        wx.showToast({
          title: '您取消了授权',
          icon: 'none',
          duration: 2000
        })
      } else if (err.errMsg.includes('auth deny')) {
        wx.showModal({
          title: '授权被拒绝',
          content: '需要获取您的头像才能使用完整功能，请在设置中重新授权',
          showCancel: false,
          confirmText: '知道了'
        })
      } else {
        wx.showModal({
          title: '登录失败',
          content: '获取用户信息失败，请重试',
          showCancel: false,
          confirmText: '知道了'
        })
      }
    } else {
      wx.showModal({
        title: '登录失败',
        content: '获取用户信息失败，请重试或检查网络连接',
        showCancel: false,
        confirmText: '知道了'
      })
    }
  },

  // 跳转到主页
  redirectToMain() {
    wx.reLaunch({
      url: '/pages/index/index'
    })
  },

  // 显示隐私政策
  showPrivacyPolicy() {
    wx.showModal({
      title: '用户协议和隐私政策',
      content: '我们承诺保护您的隐私安全：\n\n1. 仅获取必要的用户信息\n2. 不会泄露您的个人信息\n3. 数据仅用于提供健康服务\n4. 您可以随时删除账户数据',
      showCancel: false,
      confirmText: '我知道了'
    })
  },

  // 页面分享
  onShareAppMessage() {
    return {
      title: '健康小助手 - AI智能健康管理',
      path: '/pages/login/login',
      imageUrl: '/images/share-cover.jpg'
    }
  },

  // 分享到朋友圈
  onShareTimeline() {
    return {
      title: '健康小助手 - AI智能健康管理',
      imageUrl: '/images/share-cover.jpg'
    }
  }
}) 