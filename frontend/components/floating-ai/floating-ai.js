const app = getApp()

Component({
  properties: {
    visible: {
      type: Boolean,
      value: true
    }
  },

  data: {
    // 消息提示
    hasNewMessage: false,
    
    // 交互状态
    showTip: false,
    showMenu: false,
    
    // 长按相关
    longPressTimer: null,
    isLongPressing: false,
    
    // 拖动相关
    isDragging: false,
    startX: 0,
    startY: 0,
    currentX: 0,
    currentY: 0,
    
    // 位置相关
    windowWidth: 0,
    windowHeight: 0,
    floatingWidth: 100,
    floatingHeight: 100
  },

  lifetimes: {
    attached() {
      console.log('悬浮AI助手组件加载')
      this.initComponent()
      this.getSystemInfo()
      this.loadPosition()
    },

    detached() {
      console.log('悬浮AI助手组件卸载')
      this.clearTimers()
    }
  },

  methods: {
    // 初始化组件
    initComponent() {
      // 首次显示提示
      this.tipTimer = setTimeout(() => {
        this.setData({
          showTip: true
        })
        
        this.hideTipTimer = setTimeout(() => {
          this.setData({
            showTip: false
          })
        }, 3000)
      }, 2000)

      // 检查是否有新消息
      this.checkNewMessages()
    },

    // 获取系统信息
    getSystemInfo() {
      const systemInfo = wx.getSystemInfoSync()
      
      this.setData({
        windowWidth: systemInfo.windowWidth,
        windowHeight: systemInfo.windowHeight
      })
      
      // 获取悬浮窗真实尺寸
      this.getFloatingSize()
    },

    // 获取悬浮窗真实尺寸
    getFloatingSize() {
      const query = this.createSelectorQuery()
      query.select('.floating-ai').boundingClientRect((rect) => {
        if (rect) {
          this.setData({
            floatingWidth: rect.width,
            floatingHeight: rect.height
          })
          
          // 设置默认位置（右下角）
          const defaultX = this.data.windowWidth - rect.width - 40
          const defaultY = this.data.windowHeight - rect.height - 120
          
          this.setData({
            currentX: defaultX,
            currentY: defaultY
          })
          
          // 应用默认位置
          this.updatePosition(defaultX, defaultY)
        } else {
          // 如果获取不到真实尺寸，使用估算值
          const estimatedWidth = 50  // 估算50px
          const estimatedHeight = 50
          
          this.setData({
            floatingWidth: estimatedWidth,
            floatingHeight: estimatedHeight
          })
          
          // 设置默认位置
          const defaultX = this.data.windowWidth - estimatedWidth - 40
          const defaultY = this.data.windowHeight - estimatedHeight - 120
          
          this.setData({
            currentX: defaultX,
            currentY: defaultY
          })
          
          this.updatePosition(defaultX, defaultY)
        }
      }).exec()
    },

    // 检查新消息
    checkNewMessages() {
      // 这里可以根据实际需求判断是否有新消息
      // 暂时设为false
      this.setData({
        hasNewMessage: false
      })
    },

    // 处理点击事件
    handleClick() {
      if (this.data.showMenu) {
        this.hideMenu()
        return
      }

      // 如果正在拖动，不触发点击
      if (this.data.isDragging) {
        return
      }

      // 触发点击事件，通知父组件显示聊天框
      this.triggerEvent('click')
      
      // 清除新消息提示
      this.setData({
        hasNewMessage: false
      })
    },

    // 处理长按开始
    handleLongPressStart() {
      this.data.isLongPressing = true
      
      this.data.longPressTimer = setTimeout(() => {
        if (this.data.isLongPressing) {
          this.showQuickMenu()
        }
      }, 500) // 长按500ms触发
    },

    // 处理长按结束
    handleLongPressEnd() {
      this.data.isLongPressing = false
      this.clearTimers()
    },

    // 处理触摸开始
    handleTouchStart(e) {
      const touch = e.touches[0]
      this.setData({
        startX: touch.clientX,
        startY: touch.clientY,
        currentX: touch.clientX,
        currentY: touch.clientY
      })
    },

    // 处理触摸移动
    handleTouchMove(e) {
      const touch = e.touches[0]
      const deltaX = touch.clientX - this.data.startX
      const deltaY = touch.clientY - this.data.startY
      
      // 如果移动距离超过阈值，开始拖动
      if (Math.abs(deltaX) > 10 || Math.abs(deltaY) > 10) {
        this.setData({
          isDragging: true
        })
        
        // 清除长按定时器
        this.clearTimers()
        this.data.isLongPressing = false
        
        // 直接使用触摸点位置，让悬浮窗跟随手指
        let newX = touch.clientX - this.data.floatingWidth / 2
        let newY = touch.clientY - this.data.floatingHeight / 2
        
        // 简化的边界检查
        newX = Math.max(0, Math.min(newX, this.data.windowWidth - this.data.floatingWidth))
        newY = Math.max(0, Math.min(newY, this.data.windowHeight - this.data.floatingHeight))
        
        // 更新位置
        this.setData({
          currentX: newX,
          currentY: newY
        })
        
        // 应用样式
        this.updatePosition(newX, newY)
      }
    },

    // 处理触摸结束
    handleTouchEnd(e) {
      if (this.data.isDragging) {
        this.setData({
          isDragging: false
        })
        
        // 自动吸附到最近边缘
        this.autoSnapToEdge()
      }
    },

    // 更新位置样式
    updatePosition(x, y) {
      const style = `left: ${x}px; top: ${y}px; right: auto; bottom: auto;`
      this.setData({
        positionStyle: style
      })
    },

    // 保存位置
    savePosition() {
      try {
        wx.setStorageSync('floatingAIPosition', {
          x: this.data.currentX,
          y: this.data.currentY
        })
      } catch (error) {
        console.error('保存悬浮窗位置失败:', error)
      }
    },

    // 加载位置
    loadPosition() {
      try {
        const position = wx.getStorageSync('floatingAIPosition')
        if (position) {
          this.setData({
            currentX: position.x,
            currentY: position.y
          })
          this.updatePosition(position.x, position.y)
        }
      } catch (error) {
        console.error('加载悬浮窗位置失败:', error)
      }
    },

    // 显示快捷菜单
    showQuickMenu() {
      this.setData({
        showMenu: true
      })

      // 3秒后自动隐藏菜单
      setTimeout(() => {
        this.hideMenu()
      }, 3000)
    },

    // 隐藏快捷菜单
    hideMenu() {
      this.setData({
        showMenu: false
      })
    },

    // 阻止冒泡
    stopPropagation() {
      // 阻止菜单点击时隐藏
    },

    // 清除定时器
    clearTimers() {
      if (this.data.longPressTimer) {
        clearTimeout(this.data.longPressTimer)
        this.data.longPressTimer = null
      }
      if (this.tipTimer) {
        clearTimeout(this.tipTimer)
        this.tipTimer = null
      }
      if (this.hideTipTimer) {
        clearTimeout(this.hideTipTimer)
        this.hideTipTimer = null
      }
    },

    // 打开相机
    openCamera() {
      this.hideMenu()
      
      wx.chooseMedia({
        count: 1,
        mediaType: ['image'],
        sourceType: ['camera'],
        success: (res) => {
          const imagePath = res.tempFiles[0].tempFilePath
          
          // 添加到聊天记录
          app.addChatMessage({
            type: 'image',
            content: imagePath,
            sender: 'user',
            timestamp: Date.now()
          })

          // 触发点击事件显示聊天框
          this.triggerEvent('click')
          
          wx.showToast({
            title: '图片已发送',
            icon: 'success'
          })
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

    // 打开个人档案
    openProfile() {
      this.hideMenu()
      
      wx.navigateTo({
        url: '/pages/profile/profile',
        fail: (error) => {
          console.error('跳转失败:', error)
          wx.showToast({
            title: '跳转失败',
            icon: 'none'
          })
        }
      })
    },

    // 打开工具页
    openTools() {
      this.hideMenu()
      
      wx.navigateTo({
        url: '/pages/tools/tools',
        fail: (error) => {
          console.error('跳转失败:', error)
          wx.showToast({
            title: '跳转失败',
            icon: 'none'
          })
        }
      })
    },

    // 设置新消息提示
    setNewMessage(hasNew) {
      this.setData({
        hasNewMessage: hasNew
      })
    },

    // 自动吸附到最近边缘
    autoSnapToEdge() {
      const centerX = this.data.currentX + this.data.floatingWidth / 2
      const centerY = this.data.currentY + this.data.floatingHeight / 2
      const screenCenterX = this.data.windowWidth / 2
      
      let targetX = this.data.currentX
      let targetY = this.data.currentY
      
      // 水平方向吸附
      if (centerX < screenCenterX) {
        // 吸附到左边
        targetX = 20
      } else {
        // 吸附到右边
        targetX = this.data.windowWidth - this.data.floatingWidth - 20
      }
      
      // 垂直方向吸附（保持当前Y位置，但确保不超出边界）
      const maxY = this.data.windowHeight - this.data.floatingHeight
      targetY = Math.max(20, Math.min(this.data.currentY, maxY - 20))
      
      // 应用吸附位置
      this.setData({
        currentX: targetX,
        currentY: targetY
      })
      
      this.updatePosition(targetX, targetY)
      
      // 保存位置
      this.savePosition()
    }
  }
}) 