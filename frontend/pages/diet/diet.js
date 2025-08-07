const app = getApp()
// 引入API配置
const api = require('../../config/api.js')
const { usageStatsManager } = require('../../utils/usage-stats.js')

Page({
  data: {
    // 分析状态
    isAnalyzing: false,
    analysisResult: null,
    
    // 用餐类型和分析模式
    mealType: '', // breakfast, lunch, dinner
    analysisMode: '', // menu, dishes
    
    // 菜单图片
    menuImage: '',
    
    // 推荐结果
    recommendations: [],
    nutritionInfo: {},
    healthScore: 0,
    
    // 菜品分析结果
    dishAnalysis: [],
    nextMealRecommendation: '',
    
    // 菜品详情弹窗
    showDishDetail: false,
    currentDish: {},
    
    // 示例数据
    sampleDishes: [
      {
        id: 1,
        name: '宫保鸡丁',
        image: '/images/doctor.png',
        calories: 320,
        protein: 28,
        carbs: 15,
        fat: 18,
        healthScore: 85
      },
      {
        id: 2,
        name: '蒸蛋羹',
        image: '/images/doctor-2.png',
        calories: 180,
        protein: 12,
        carbs: 8,
        fat: 10,
        healthScore: 92
      },
      {
        id: 3,
        name: '红烧肉',
        image: '/images/NoUpLoad.png',
        calories: 450,
        protein: 25,
        carbs: 12,
        fat: 35,
        healthScore: 65
      }
    ]
  },

  onLoad: function (options) {
    console.log('Diet page loaded');
    wx.setNavigationBarTitle({
      title: '健康小助手'
    });
    
    // 检查是否需要加载每日推荐（一天只加载一次）
    this.checkAndLoadSampleDishes();
  },

  onShow: function () {
    // 重置分析状态，但保留已选择的图片
    this.setData({
      analysisResult: null,
      isAnalyzing: false
    });
  },

  // 检查并加载每日推荐（一天只加载一次）
  checkAndLoadSampleDishes: function() {
    const today = new Date().toDateString();
    const lastLoadDate = wx.getStorageSync('lastSampleDishesLoadDate');
    const cachedDishes = wx.getStorageSync('cachedSampleDishes');
    
    // 如果是今天第一次加载，或者没有缓存数据，则从服务器获取
    if (lastLoadDate !== today || !cachedDishes) {
      console.log('今天第一次加载每日推荐，从服务器获取');
      this.loadSampleDishes();
    } else {
      console.log('使用缓存的每日推荐数据');
      this.setData({
        sampleDishes: cachedDishes
      });
    }
  },

  // 加载每日推荐
  loadSampleDishes: function() {
    console.log('开始加载每日推荐，API地址:', api.baseURL + '/api/v1/dishes/recommendations?limit=3');
    wx.request({
      url: api.baseURL + '/api/v1/dishes/recommendations?limit=3',
      method: 'GET',
      success: (res) => {
        console.log('每日推荐API响应:', res.data);
        if (res.data.success) {
          // 处理后端返回的数据，确保有image字段用于显示
          const dishes = res.data.data.map(dish => {
            console.log('处理菜品数据:', dish);
            let imageUrl = '';
            
            if (dish.image_data) {
              // image_data是Base64编码的图片数据，直接使用
              if (dish.image_data.startsWith('data:image')) {
                imageUrl = dish.image_data;
              } else if (dish.image_data.startsWith('http')) {
                imageUrl = dish.image_data;
              } else {
                // 如果不是Base64也不是URL，使用默认图片
                imageUrl = '/images/doctor.png';
              }
            } else if (dish.image) {
              if (dish.image.startsWith('http')) {
                imageUrl = dish.image;
              } else {
                imageUrl = api.baseURL + dish.image;
              }
            } else {
              // 如果没有图片，使用默认图片
              imageUrl = '/images/doctor.png';
            }
            
            return {
              ...dish,
              image: imageUrl,
              healthScore: dish.health_score || dish.healthScore || 80
            };
          });
          
          // 缓存数据并记录加载日期
          wx.setStorageSync('cachedSampleDishes', dishes);
          wx.setStorageSync('lastSampleDishesLoadDate', new Date().toDateString());
          
          this.setData({
            sampleDishes: dishes
          });
          console.log('每日推荐加载成功并缓存:', dishes);
          console.log('处理后的图片URLs:', dishes.map(dish => dish.image));
        } else {
          console.error('获取每日推荐失败:', res.data.message);
          wx.showToast({
            title: '获取推荐失败',
            icon: 'none',
            duration: 2000
          });
        }
      },
      fail: (error) => {
        console.error('请求每日推荐失败:', error);
        console.error('错误详情:', JSON.stringify(error));
        wx.showToast({
          title: '网络连接失败',
          icon: 'none',
          duration: 2000
        });
      }
    });
  },

  // 选择用餐类型
  selectMealType: function(e) {
    const mealType = e.currentTarget.dataset.type;
    // 如果点击的是已选中的用餐类型，则取消选中
    if (this.data.mealType === mealType) {
      this.setData({
        mealType: ''
      });
      console.log('取消选择用餐类型');
    } else {
      this.setData({
        mealType: mealType
      });
      console.log('选择用餐类型:', mealType);
    }
  },

  // 选择分析模式
  selectAnalysisMode: function(e) {
    const mode = e.currentTarget.dataset.mode;
    // 如果点击的是已选中的分析模式，则取消选中
    if (this.data.analysisMode === mode) {
      this.setData({
        analysisMode: ''
      });
      console.log('取消选择分析模式');
    } else {
      this.setData({
        analysisMode: mode
      });
      console.log('选择分析模式:', mode);
      
      // 如果选择的是一键推荐，直接调用推荐功能
      if (mode === 'recommend') {
        this.getPersonalizedRecommendations();
      }
    }
  },



  // 图片加载错误处理
  onImageError: function(e) {
    const index = e.currentTarget.dataset.index;
    if (index !== undefined) {
      // 处理每日推荐图片错误
      const sampleDishes = this.data.sampleDishes;
      
      // 设置备用图片 - 使用本地图片
      const fallbackImages = [
        '/images/doctor.png',
        '/images/doctor-2.png', 
        '/images/NoUpLoad.png'
      ];
      
      // 循环使用备用图片
      const fallbackIndex = index % fallbackImages.length;
      sampleDishes[index].image = fallbackImages[fallbackIndex];
      
      this.setData({
        sampleDishes: sampleDishes
      });
    } else {
      // 处理菜单图片错误
      wx.showToast({
        title: '图片加载失败',
        icon: 'none'
      });
    }
  },

  // 拍照分析菜单
  takePhotoAnalysis: function() {
    if (!this.data.mealType || !this.data.analysisMode) {
      wx.showModal({
        title: '提示',
        content: '请先选择用餐类型和分析模式',
        showCancel: false,
        confirmText: '知道了'
      });
      return;
    }
    
    this.chooseImageFromCamera();
  },

  // 从相机选择图片
  chooseImageFromCamera: function() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['camera'],
      success: (res) => {
        const imagePath = res.tempFiles[0].tempFilePath;
        
        // 设置图片路径并保存到本地存储
        this.setData({
          menuImage: imagePath
        });
        wx.setStorageSync('dietMenuImage', imagePath);
        
        // 显示成功提示
        wx.showToast({
          title: '拍照成功',
          icon: 'success',
          duration: 1500
        });
      },
      fail: (error) => {
        console.error('拍照失败:', error);
        wx.showToast({
          title: '拍照失败',
          icon: 'none'
        });
      }
    });
  },

  // 从相册选择菜单图片
  chooseFromAlbum: function() {
    if (!this.data.mealType || !this.data.analysisMode) {
      wx.showModal({
        title: '提示',
        content: '请先选择用餐类型和分析模式',
        showCancel: false,
        confirmText: '知道了'
      });
      return;
    }
    
    this.chooseImageFromAlbum();
  },

  // 从相册选择图片
  chooseImageFromAlbum: function() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album'],
      success: (res) => {
        const imagePath = res.tempFiles[0].tempFilePath;
        
        // 设置图片路径并保存到本地存储
        this.setData({
          menuImage: imagePath
        });
        wx.setStorageSync('dietMenuImage', imagePath);
        
        // 显示成功提示
        wx.showToast({
          title: '选择成功',
          icon: 'success',
          duration: 1500
        });
      },
      fail: (error) => {
        console.error('选择图片失败:', error);
        wx.showToast({
          title: '选择图片失败',
          icon: 'none'
        });
      }
    });
  },

  // 重新选择图片
  reSelectImage: function() {
    this.setData({
      menuImage: ''
    });
    // 清除保存的图片路径
    wx.removeStorageSync('dietMenuImage');
  },



  // 开始分析
  startAnalysis: function() {
    if (!this.data.menuImage) {
      wx.showToast({
        title: '请先选择图片',
        icon: 'none'
      });
      return;
    }
    
    if (!this.data.mealType) {
      wx.showToast({
        title: '请选择用餐类型',
        icon: 'none'
      });
      return;
    }
    
    if (!this.data.analysisMode) {
      wx.showToast({
        title: '请选择分析模式',
        icon: 'none'
      });
      return;
    }
    
    this.analyzeMenu(this.data.menuImage);
  },

  // 分析菜单（调用真实AI接口）
  analyzeMenu: function(imagePath) {
    if (!imagePath) {
      wx.showToast({
        title: '请先拍照或选择图片',
        icon: 'none'
      });
      return;
    }

    this.setData({
      isAnalyzing: true
    });

    const userID = wx.getStorageSync('userID') || 'default_user';

    // 转换图片为Base64
    this.convertImageToBase64(imagePath).then(imageData => {
      // 调用AI分析API
      this.callDietAnalysisAPI(userID, imageData);
    }).catch(error => {
      this.setData({
        isAnalyzing: false
      });
      
      console.error('图片转换失败:', error);
      wx.showModal({
        title: '图片处理失败',
        content: '图片格式不支持或处理失败，请重试',
        showCancel: false,
        confirmText: '确定'
      });
    });
  },

  // 将图片转换为Base64
  convertImageToBase64: function(imagePath) {
    return new Promise((resolve, reject) => {
      // 检查是否是URL
      if (imagePath.startsWith('http://') || imagePath.startsWith('https://')) {
        // 如果是URL，直接下载并转换为Base64
        wx.downloadFile({
          url: imagePath,
          success: (res) => {
            if (res.statusCode === 200) {
              wx.getFileSystemManager().readFile({
                filePath: res.tempFilePath,
                encoding: 'base64',
                success: (fileRes) => {
                  resolve(fileRes.data);
                },
                fail: (error) => {
                  reject(error);
                }
              });
            } else {
              reject(new Error('下载图片失败'));
            }
          },
          fail: (error) => {
            reject(error);
          }
        });
      } else {
        // 如果是本地路径，直接读取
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
      }
    });
  },

  // 调用饮食分析API
  callDietAnalysisAPI: function(userID, imageData) {
    const requestData = {
      user_id: userID,
      image_data: imageData,
      meal_type: this.data.mealType || 'lunch',
      analysis_mode: this.data.analysisMode || 'menu'
    };

    wx.request({
      url: api.baseURL + '/api/v1/ai/analyze-diet',
      method: 'POST',
      data: requestData,
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        this.setData({
          isAnalyzing: false
        });

        if (res.data.success) {
          const analysisData = res.data.data;
          console.log('后端返回的原始数据:', analysisData);
          
          // 创建分析结果对象
          const analysisResult = {
            recommendations: analysisData.recommendations || [],
            nutrition: analysisData.nutrition || {},
            healthScore: analysisData.health_score || 0,
            tips: analysisData.tips || [],
            dishAnalysis: analysisData.dish_analysis || [],
            nextMealRecommendation: analysisData.next_meal_recommendation || ''
          };
          
          console.log('创建的分析结果对象:', analysisResult);

          // 记录饮食分析
          usageStatsManager.recordDietAnalysis();

          // 分析完成后清除图片和本地存储
          this.setData({
            menuImage: ''
          });
          wx.removeStorageSync('dietMenuImage');

          // 跳转到结果页面
            wx.navigateTo({
            url: `/pages/diet-result/diet-result?result=${encodeURIComponent(JSON.stringify(analysisResult))}&mode=${this.data.analysisMode}`
            });
        } else {
          // AI分析失败，显示错误信息
          wx.showModal({
            title: '分析失败',
            content: res.data.message || 'AI分析服务暂时不可用，请稍后重试',
            showCancel: false,
            confirmText: '确定'
          });
          
          // 分析失败时也清除图片，让用户重新选择
          this.setData({
            menuImage: ''
          });
          wx.removeStorageSync('dietMenuImage');
        }
      },
      fail: (error) => {
        this.setData({
          isAnalyzing: false
        });
        
        console.error('饮食分析请求失败:', error);
        wx.showModal({
          title: '分析失败',
          content: '网络连接失败，请检查网络后重试',
          showCancel: false,
          confirmText: '确定'
        });
        
        // 网络请求失败时也清除图片，让用户重新选择
        this.setData({
          menuImage: ''
        });
        wx.removeStorageSync('dietMenuImage');
      }
    });
  },

  // 获取用户ID
  getUserID() {
    const app = getApp()
    return app.globalData.userID || wx.getStorageSync('userID') || null
  },

  // 查看菜品详情
  useSampleDish: function(e) {
    const { dish } = e.currentTarget.dataset;
    
    // 显示菜品详情弹窗
    this.showDishDetail(dish);
  },

  // 显示菜品详情
  showDishDetail: function(dish) {
    this.setData({
      currentDish: dish,
      showDishDetail: true
    });
  },

  // 关闭菜品详情
  closeDishDetail: function() {
    this.setData({
      showDishDetail: false,
      currentDish: {}
    });
  },
    
  // 阻止事件冒泡
  stopPropagation: function() {
    // 空函数，用于阻止事件冒泡
  },

  // 查看菜品详情
  viewDishDetail: function(e) {
    const { dish } = e.currentTarget.dataset;
    
    wx.showModal({
      title: dish.name,
      content: `热量: ${dish.calories}大卡\n蛋白质: ${dish.protein}g\n碳水: ${dish.carbs}g\n脂肪: ${dish.fat}g\n健康指数: ${dish.healthScore}分`,
      showCancel: false,
      confirmText: '知道了'
    });
  },

  // 重新分析
  reAnalyze: function() {
    this.setData({
      menuImage: '',
      analysisResult: null,
      recommendations: [],
      nutritionInfo: {},
      healthScore: 0
    });
  },

  // 保存推荐结果
  saveRecommendations: function() {
    if (this.data.recommendations.length === 0) {
      wx.showToast({
        title: '暂无推荐结果',
        icon: 'none'
      });
      return;
    }

    // 保存到本地存储
    wx.setStorageSync('lastDietRecommendations', {
      date: new Date().toLocaleDateString(),
      recommendations: this.data.recommendations,
      nutrition: this.data.nutritionInfo,
      healthScore: this.data.healthScore
    });

    wx.showToast({
      title: '已保存推荐结果',
      icon: 'success'
    });
  },

  // 保存到历史记录
  saveToHistory: function(analysisResult, imagePath) {
    const record = {
      timestamp: Date.now(),
      menuImage: imagePath,
      dishCount: analysisResult.recommendations.length,
      healthScore: analysisResult.health_score,
      nutrition: analysisResult.nutrition,
      recommendations: analysisResult.recommendations
    };

    // 获取现有历史记录
    const history = wx.getStorageSync('dietHistory') || [];
    history.unshift(record);
    
    // 最多保存20个历史记录
    if (history.length > 20) {
      history.splice(20);
    }

    // 保存到本地存储
    try {
      wx.setStorageSync('dietHistory', history);
      console.log('饮食分析记录已保存');
    } catch (error) {
      console.error('保存饮食分析记录失败:', error);
    }
  },

  // 分享推荐结果
  shareRecommendations: function() {
    if (this.data.recommendations.length === 0) {
      wx.showToast({
        title: '暂无推荐结果',
        icon: 'none'
      });
      return;
    }

    wx.showShareMenu({
      withShareTicket: true,
      success: () => {
        console.log('分享成功');
      }
    });
  },

  // 分享动作记录
  shareActionRecord(e) {
    const recordId = e.currentTarget.dataset.id;
    const record = this.data.actionRecords.find(r => r.id === recordId);
    
    if (record) {
      wx.showShareMenu({
        withShareTicket: true,
        menus: ['shareAppMessage', 'shareTimeline']
      });
      
      // 设置分享内容
      wx.updateShareMenu({
        title: `我的${record.actionName}运动记录 - ${record.score}分`,
        desc: `在${record.timeStr}完成的${record.actionName}运动，获得${record.score}分的好成绩！`,
        path: '/pages/tools/tools'
      });
    }
  },



  // 一键推荐功能
  getPersonalizedRecommendations: function() {
    if (!this.data.mealType) {
      wx.showToast({
        title: '请先选择用餐类型',
        icon: 'none'
      });
      // 重置按钮状态，取消选中状态
      this.setData({
        analysisMode: ''
      });
      return;
    }

    this.setData({
      isAnalyzing: true
    });

    // 获取用户ID
    const userId = this.getUserID();
    if (!userId) {
      this.setData({
        isAnalyzing: false
      });
      wx.showToast({
        title: '请先登录',
        icon: 'none'
      });
      return;
    }

    // 调用智能推荐API
    api.aiAPI.smartRecommendation(userId, 'next_meal', this.data.mealType)
      .then(response => {
        this.setData({
          isAnalyzing: false
        });

        if (response.success) {
          const result = response.data;
          console.log('智能推荐API返回的原始数据:', result);
          
          // 转换数据格式以匹配现有的结果页面
          const analysisResult = {
            recommendations: result.recommendations || [],
            nutrition: result.nutrition || {},
            health_score: result.health_score || 0,
            tips: result.tips || [],
            analysis_mode: 'recommend'
          };
          
          console.log('转换后的分析结果:', analysisResult);
          console.log('营养信息详情:', analysisResult.nutrition);
          console.log('推荐菜品详情:', analysisResult.recommendations);

          // 如果营养数据为空，从推荐菜品中计算总营养
          if (!analysisResult.nutrition || Object.keys(analysisResult.nutrition).length === 0 || 
              (analysisResult.nutrition.total_calories === 0 && analysisResult.nutrition.protein === 0)) {
            let totalCalories = 0;
            let totalProtein = 0;
            let totalCarbs = 0;
            let totalFat = 0;
            
            if (analysisResult.recommendations && analysisResult.recommendations.length > 0) {
              analysisResult.recommendations.forEach(dish => {
                totalCalories += dish.calories || 0;
                totalProtein += dish.protein || 0;
                totalCarbs += dish.carbs || 0;
                totalFat += dish.fat || 0;
              });
            }
            
            analysisResult.nutrition = {
              total_calories: totalCalories,
              protein: totalProtein,
              carbs: totalCarbs,
              fat: totalFat,
              fiber: 0 // 添加膳食纤维字段
            };
          }

          // 确保营养数据字段名正确
          if (analysisResult.nutrition) {
            // 统一字段名，确保与结果页面期望的格式一致
            if (analysisResult.nutrition.total_calories === undefined && analysisResult.nutrition.calories !== undefined) {
              analysisResult.nutrition.total_calories = analysisResult.nutrition.calories;
            }
            if (analysisResult.nutrition.protein === undefined && analysisResult.nutrition.proteins !== undefined) {
              analysisResult.nutrition.protein = analysisResult.nutrition.proteins;
            }
            if (analysisResult.nutrition.carbs === undefined && analysisResult.nutrition.carbohydrates !== undefined) {
              analysisResult.nutrition.carbs = analysisResult.nutrition.carbohydrates;
            }
          }

          this.setData({
            analysisResult: analysisResult
          });

          // 跳转到结果页面
          wx.navigateTo({
            url: `/pages/diet-result/diet-result?result=${encodeURIComponent(JSON.stringify(analysisResult))}&mode=recommend`
          });

          wx.showToast({
            title: '推荐生成成功',
            icon: 'success'
          });
        } else {
          wx.showToast({
            title: response.message || '推荐生成失败',
            icon: 'none'
          });
        }
      })
      .catch(error => {
        this.setData({
          isAnalyzing: false
        });
        console.error('获取智能推荐失败:', error);
        wx.showToast({
          title: '网络错误，请重试',
          icon: 'none'
        });
    });
  },

  // 图片加载错误处理
  onImageError: function(e) {
    const index = e.currentTarget.dataset.index;
    const sampleDishes = this.data.sampleDishes;
    
    // 设置默认图片
    sampleDishes[index].image_data = 'data:image/jpeg;base64,/9j/4AAQSkZJRgABAQEAYABgAAD/2wBDAAEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQH/2wBDAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQH/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxAAPwA/8A';
    
    this.setData({
      sampleDishes: sampleDishes
    });
    
    console.log('图片加载失败，使用默认图片:', index);
  }
}) 