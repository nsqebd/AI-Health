const app = getApp()
const api = require('../../config/api.js')
const { usageStatsManager } = require('../../utils/usage-stats.js')

Page({
  data: {
    // 身体部位图片
    bodyImage: '',
    
    // 选择的部位
    selectedPart: '',
    
    // 症状描述
    symptoms: '',
    
    // 常见症状标签
    commonSymptoms: [
      '容易疲劳', '口干', '失眠', '头晕', '头痛', '胸闷', 
      '腹胀', '食欲不振', '手脚冰凉', '多汗', '便秘', '腹泻',
      '腰酸背痛', '胃痛', '咳嗽', '心悸', '焦虑', '皮肤瘙痒',
      '关节痛', '尿频'
    ],
    
    // 分析状态
    isAnalyzing: false,
    
    // 分析结果
    analysisResult: null,
    
    // 历史记录
    historyRecords: [],
    
    // 聊天相关
    chatVisible: false,
    floatingAIVisible: true
  },

  onLoad() {
    console.log('中医养生页面加载')
    wx.setNavigationBarTitle({
      title: '健康小助手'
    })
    

    
    this.loadHistoryRecords()
  },

  onShow() {
    console.log('中医养生页面显示，悬浮窗状态:', !this.data.chatVisible)
    this.setData({
      floatingAIVisible: true
    })
  },

  // 加载历史记录
  loadHistoryRecords() {
    try {
      const history = wx.getStorageSync('tcmHistory') || []
      this.setData({
        historyRecords: history
      })
    } catch (error) {
      console.error('加载历史记录失败:', error)
    }
  },

  // 选择身体部位
  selectPart(e) {
    const { part } = e.currentTarget.dataset
    // 如果点击的是已选中的部位，则取消选中
    if (this.data.selectedPart === part) {
      this.setData({
        selectedPart: '',
        bodyImage: '',
        analysisResult: null
      })
    } else {
      this.setData({
        selectedPart: part,
        bodyImage: '',
        analysisResult: null
      })
    }
  },

  // 获取部位名称
  getPartName(part) {
    const partNames = {
      'tongue': '舌苔',
      'face': '面部',
      'eyes': '眼睛',
      'skin': '皮肤',
      'nails': '指甲',
      'other': '其他部位'
    }
    return partNames[part] || '身体部位'
  },

  // 获取部位图标
  getPartIcon(part) {
    const partIcons = {
      'tongue': '👅',
      'face': '😊',
      'eyes': '👀',
      'skin': '🤚',
      'nails': '💅',
      'other': '🔍'
    }
    return partIcons[part] || '📸'
  },

  // 获取拍摄提示
  getPartTip(part) {
    const partTips = {
      'tongue': '拍摄技巧：自然光下，舌头伸出，避免反光',
      'face': '拍摄技巧：正面拍摄，光线充足，避免阴影',
      'eyes': '拍摄技巧：近距离拍摄，保持眼睛睁开，避免眨眼',
      'skin': '拍摄技巧：清晰拍摄皮肤问题区域，光线均匀',
      'nails': '拍摄技巧：近距离拍摄指甲，光线充足',
      'other': '拍摄技巧：清晰拍摄相关部位，光线充足'
    }
    return partTips[part] || '拍摄技巧：清晰拍摄，光线充足'
  },

  // 拍照身体部位
  takeBodyPhoto() {
    wx.chooseImage({
      count: 1,
      sourceType: ['camera'],
      success: (res) => {
        const imagePath = res.tempFilePaths[0]
        this.setData({
          bodyImage: imagePath
        })
      },
      fail: () => {
        wx.showToast({
          title: '拍照失败',
          icon: 'none'
        })
      }
    })
  },

  // 从相册选择身体部位图片
  chooseBodyFromAlbum() {
    wx.chooseImage({
      count: 1,
      sourceType: ['album'],
      success: (res) => {
        const imagePath = res.tempFilePaths[0]
        this.setData({
          bodyImage: imagePath
        })
      },
      fail: () => {
        wx.showToast({
          title: '选择图片失败',
          icon: 'none'
        })
      }
    })
  },

  // 重新拍摄身体部位
  retakeBodyPhoto() {
    this.setData({
      bodyImage: '',
      analysisResult: null
    })
  },

  // 症状输入
  onSymptomInput(e) {
    this.setData({
      symptoms: e.detail.value
    })
  },

  // 添加症状标签
  addSymptom(e) {
    const { symptom } = e.currentTarget.dataset
    const currentSymptoms = this.data.symptoms
    
    if (currentSymptoms.includes(symptom)) {
      wx.showToast({
        title: '症状已添加',
        icon: 'none'
      })
      return
    }
    
    const newSymptoms = currentSymptoms ? currentSymptoms + '、' + symptom : symptom
    this.setData({
      symptoms: newSymptoms
    })
  },

  // AI综合分析
  analyzeAll() {
    if (!this.data.symptoms.trim()) {
      wx.showToast({
        title: '请描述症状',
        icon: 'none'
      })
      return
    }

    this.setData({
      isAnalyzing: true
    })

    const hasImage = !!this.data.bodyImage
    const hasSymptoms = !!this.data.symptoms.trim()
    
    // 调用真实AI接口
    this.callTCMAnalysisAPI(hasImage, hasSymptoms)
  },

  // 调用中医分析API
  callTCMAnalysisAPI(hasImage, hasSymptoms) {
    const userID = wx.getStorageSync('userID') || 'default_user';
    let imageData = '';
    
    // 如果有图片，转换为Base64
    if (hasImage) {
      this.convertImageToBase64(this.data.bodyImage).then(base64Data => {
        imageData = base64Data;
        this.performTCMAnalysis(userID, imageData);
      }).catch(error => {
        console.error('图片转换失败:', error);
        wx.showToast({
          title: '图片处理失败',
          icon: 'none'
        });
        this.setData({
          isAnalyzing: false
        });
      });
    } else {
      this.performTCMAnalysis(userID, imageData);
    }
  },

  // 将图片转换为Base64
  convertImageToBase64(imagePath) {
    return new Promise((resolve, reject) => {
      wx.getFileSystemManager().readFile({
        filePath: imagePath,
        encoding: 'base64',
        success: (res) => {
          resolve(res.data);
        },
        fail: (error) => {
          reject(error);
        }
      });
    });
  },

  // 执行中医分析
  performTCMAnalysis(userID, imageData) {
    const requestData = {
      user_id: userID,
      body_part: this.data.selectedPart || '', // 身体部位可选，没有选择则为空字符串
      image_data: imageData,
      symptoms: this.data.symptoms,
      age: 0, // 可以从用户档案获取
      gender: '' // 可以从用户档案获取
    };

    api.aiAPI.analyzeTCM(
      userID, 
      this.data.selectedPart || '', 
      imageData, 
      '', 
      this.data.symptoms, 
      0, 
      ''
    ).then(response => {
      this.setData({
        isAnalyzing: false
      });

      if (response.success) {
        const data = response.data;
        
        // 转换后端数据格式为前端格式
        const analysisResult = {
          constitution: {
            type: data.constitution_type,
            score: data.health_score || 85,
            description: data.constitution_desc,
            characteristics: data.health_tips ? data.health_tips.slice(0, 4) : []
          },
          bodyAnalysis: {
            items: [], // 后端没有提供具体分析项，保持空数组
            message: data.body_analysis
          },
          herbs: data.herb_recommendations ? data.herb_recommendations.map((herb, index) => ({
            id: index + 1,
            name: herb.name,
            category: herb.category,
            effect: herb.effects,
            usage: herb.usage,
            dosage: '10-15g', // 默认用量
            image: 'https://img1.baidu.com/it/u=2319773029,3415456164&fm=253&fmt=auto&app=138&f=JPEG?w=500&h=500' // 默认图片
          })) : [],
          tips: data.health_tips || [],
          HealthTips: data.health_tips || [], // 使用正确的字段名，与后端返回的字段名一致
          selectedPart: this.data.selectedPart,
          hasImage: !!this.data.bodyImage
        };
        
        // 调试信息
        console.log('中医分析结果处理完成:', {
          constitutionType: analysisResult.constitution.type,
          healthTipsCount: data.health_tips ? data.health_tips.length : 0,
          healthAdviceCount: analysisResult.HealthTips.length,
          herbsCount: analysisResult.herbs.length
        });
      
        this.setData({
          analysisResult: analysisResult
        });

        // 记录中医分析
        usageStatsManager.recordTCMAnalysis()

        // 保存到历史记录
        this.saveToHistory(analysisResult);

        // 添加到聊天记录
        if (this.data.bodyImage) {
          app.addChatMessage({
            type: 'image',
            content: this.data.bodyImage,
            sender: 'user',
            timestamp: Date.now()
          });
        }

        if (this.data.symptoms) {
          app.addChatMessage({
            type: 'text',
            content: `症状描述：${this.data.symptoms}`,
            sender: 'user',
            timestamp: Date.now()
          });
        }

        app.addChatMessage({
          type: 'text',
          content: `中医诊断结果：${analysisResult.constitution.type}体质，建议${analysisResult.herbs[0]?.name || '中药'}调理。`,
          sender: 'ai',
          timestamp: Date.now()
        });

        // 直接跳转到结果页面，不显示中间界面
          console.log('准备跳转到结果页面，分析结果:', analysisResult);
          wx.navigateTo({
            url: `/pages/tcm-result/tcm-result?result=${encodeURIComponent(JSON.stringify(analysisResult))}`
          });
      } else {
        // AI分析失败，显示错误信息
        wx.showModal({
          title: '分析失败',
          content: response.message || 'AI分析服务暂时不可用，请稍后重试',
          showCancel: false,
          confirmText: '确定'
        });
      }
    }).catch(error => {
      this.setData({
        isAnalyzing: false
      });
      
      console.error('中医分析失败:', error);
      wx.showModal({
        title: '分析失败',
        content: '网络连接失败，请检查网络后重试',
        showCancel: false,
        confirmText: '确定'
      });
    });
  },

  // 保存到历史记录
  saveToHistory(analysisResult, recordId = null) {
    const record = {
      id: recordId || Date.now(), // 如果有数据库ID就用数据库ID，否则用时间戳
      bodyImage: this.data.bodyImage,
      selectedPart: this.data.selectedPart,
      constitutionType: analysisResult.constitution.type,
      timestamp: Date.now(),
      timeStr: this.formatTime(Date.now())
    }

    const history = this.data.historyRecords
    history.unshift(record)
    
    // 最多保存10个历史记录
    if (history.length > 10) {
      history.splice(10)
    }

    this.setData({
      historyRecords: history
    })

    // 保存到本地存储
    try {
      wx.setStorageSync('tcmHistory', history)
    } catch (error) {
      console.error('保存历史记录失败:', error)
    }
  },

  // 格式化时间
  formatTime(timestamp) {
    const date = new Date(timestamp)
    const month = (date.getMonth() + 1).toString().padStart(2, '0')
    const day = date.getDate().toString().padStart(2, '0')
    const hours = date.getHours().toString().padStart(2, '0')
    const minutes = date.getMinutes().toString().padStart(2, '0')
    return `${month}-${day} ${hours}:${minutes}`
  },

  // 查看历史记录
  viewHistoryRecord(e) {
    const { index } = e.currentTarget.dataset
    const record = this.data.historyRecords[index]
    
    wx.showModal({
      title: '历史诊断记录',
      content: `部位：${this.getPartName(record.selectedPart)}\n体质：${record.constitutionType}\n时间：${record.timeStr}`,
      showCancel: false,
      confirmText: '知道了'
    })
  },

  // 删除历史记录
  deleteHistoryRecord(e) {
    const { id, index } = e.currentTarget.dataset
    
    wx.showModal({
      title: '确认删除',
      content: '确定要删除这条历史记录吗？',
      success: (res) => {
        if (res.confirm) {
          // 从本地数组中移除
          const history = this.data.historyRecords
          history.splice(index, 1)
          
          this.setData({
            historyRecords: history
          })

          // 更新本地存储
          try {
            wx.setStorageSync('tcmHistory', history)
          } catch (error) {
            console.error('更新历史记录失败:', error)
          }

          // 如果有ID，从数据库删除
          if (id) {
            this.deleteFromDatabase(id)
          }

          wx.showToast({
            title: '删除成功',
            icon: 'success'
          })
        }
      }
    })
  },

  // 从数据库删除记录
  deleteFromDatabase(recordId) {
    // 直接使用API配置文件
    const api = require('../../config/api.js')
    
    wx.request({
      url: `${api.baseURL}/api/v1/analysis/records/${recordId}`,
      method: 'DELETE',
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        if (res.data.success) {
          console.log('数据库记录删除成功')
        } else {
          console.error('数据库记录删除失败:', res.data.message)
        }
      },
      fail: (error) => {
        console.error('删除数据库记录请求失败:', error)
      }
    })
  },

  // 重新分析
  reAnalyze() {
    this.setData({
      bodyImage: '',
      symptoms: '',
      analysisResult: null
    })
  },

  // 保存分析结果
  saveAnalysis() {
    if (!this.data.analysisResult) {
      wx.showToast({
        title: '暂无分析结果',
        icon: 'none'
      })
      return
    }

    // 保存到本地存储
    wx.setStorageSync('lastTCMAnalysis', {
      date: new Date().toLocaleDateString(),
      result: this.data.analysisResult
    })

    wx.showToast({
      title: '已保存分析结果',
      icon: 'success'
    })
  },

  // 显示聊天窗口
  showChatFromFloating() {
    this.setData({
      chatVisible: true,
      floatingAIVisible: false
    })
  },

  // 关闭聊天窗口
  closeChatPopup() {
    this.setData({
      chatVisible: false,
      floatingAIVisible: true
    })
  },

  // 切换粘性模式
  toggleStickyMode(e) {
    const { sticky } = e.detail
      this.setData({
      floatingAIVisible: !sticky
      })
  },

  // 图片加载错误处理
  onImageError(e) {
    console.log('图片加载失败:', e)
    wx.showToast({
      title: '图片加载失败',
      icon: 'none'
    })
  }
}) 