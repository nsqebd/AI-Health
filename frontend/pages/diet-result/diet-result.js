const app = getApp()

Page({
  data: {
    // 分析结果
    analysisResult: null,
    analysisMode: '',
    
    // 悬浮AI助手
    floatingAIVisible: true,
    
    // 错误信息
    errorMessage: ''
  },

  onLoad(options) {
    console.log('饮食分析结果页面加载，参数:', options);
    
    // 从页面参数或全局数据获取分析结果
    if (options.result) {
      try {
        const result = JSON.parse(decodeURIComponent(options.result))
        console.log('结果页面接收到的数据:', result);
        console.log('营养信息:', result.nutrition);
        
        // 确保分析结果数据结构完整
        const processedResult = this.processAnalysisResult(result);
        
        this.setData({
          analysisResult: processedResult,
          analysisMode: options.mode || 'menu' // 从URL参数获取mode
        })
      } catch (error) {
        console.error('解析分析结果失败:', error)
        this.setData({
          errorMessage: '分析结果数据格式错误'
        })
      }
    } else {
      // 从全局数据获取
      const globalResult = app.globalData.dietAnalysisResult
      if (globalResult) {
        const processedResult = this.processAnalysisResult(globalResult);
        this.setData({
          analysisResult: processedResult,
          analysisMode: globalResult.analysis_mode || 'menu'
        })
      } else {
        this.setData({
          errorMessage: '未找到分析结果'
        })
      }
    }
  },

  // 处理分析结果数据，确保数据结构完整
  processAnalysisResult(result) {
    console.log('开始处理分析结果:', result);
    
    // 确保营养数据格式正确
    if (result.nutrition) {
      // 统一字段名
      if (result.nutrition.total_calories === undefined && result.nutrition.calories !== undefined) {
        result.nutrition.total_calories = result.nutrition.calories;
      }
      if (result.nutrition.protein === undefined && result.nutrition.proteins !== undefined) {
        result.nutrition.protein = result.nutrition.proteins;
      }
      if (result.nutrition.carbs === undefined && result.nutrition.carbohydrates !== undefined) {
        result.nutrition.carbs = result.nutrition.carbohydrates;
      }
      
      console.log('处理后的营养数据:', result.nutrition);
      
      // 如果营养数据仍然为空，从推荐菜品中计算
      if ((result.nutrition.total_calories === 0 || result.nutrition.total_calories === undefined) && 
          (result.nutrition.protein === 0 || result.nutrition.protein === undefined)) {
        console.log('营养数据为空，从推荐菜品中计算...');
        let totalCalories = 0;
        let totalProtein = 0;
        let totalCarbs = 0;
        let totalFat = 0;
        
        if (result.recommendations && result.recommendations.length > 0) {
          console.log('找到推荐菜品，开始计算营养...');
          result.recommendations.forEach((dish, index) => {
            const calories = dish.calories || 0;
            const protein = dish.protein || 0;
            const carbs = dish.carbs || 0;
            const fat = dish.fat || 0;
            
            totalCalories += calories;
            totalProtein += protein;
            totalCarbs += carbs;
            totalFat += fat;
            
            console.log(`菜品${index + 1}(${dish.name}): 热量=${calories}, 蛋白质=${protein}, 碳水=${carbs}, 脂肪=${fat}`);
          });
          
          console.log(`营养计算完成: 总热量=${totalCalories}, 总蛋白质=${totalProtein}, 总碳水=${totalCarbs}, 总脂肪=${totalFat}`);
        }
        
        // 只有当计算出的营养数据大于0时才使用，否则保持原有的营养数据
        if (totalCalories > 0 || totalProtein > 0 || totalCarbs > 0 || totalFat > 0) {
          result.nutrition = {
            total_calories: totalCalories,
            protein: totalProtein,
            carbs: totalCarbs,
            fat: totalFat,
            fiber: result.nutrition.fiber || 8
          };
          console.log('使用计算出的营养数据:', result.nutrition);
        } else {
          console.log('计算出的营养数据为0，保持原有营养数据');
        }
      }
    } else {
      // 如果没有营养数据，创建默认的
      console.log('没有营养数据，创建默认营养数据');
      result.nutrition = {
        total_calories: 600,
        protein: 25,
        carbs: 80,
        fat: 15,
        fiber: 8
      };
    }

    // 确保推荐数据存在
    if (!result.recommendations || result.recommendations.length === 0) {
      console.log('没有推荐数据，创建默认推荐');
      result.recommendations = [
        {
          id: 1,
          name: '健康饮食建议',
          type: '建议',
          reason: '基于您的饮食情况提供的健康建议',
          calories: 200,
          health_score: 75
        }
      ];
    }

    // 确保健康评分存在
    if (!result.health_score && result.health_score !== 0) {
      console.log('没有健康评分，设置默认值');
      result.health_score = 75;
    }

    // 确保健康建议存在
    if (!result.tips || result.tips.length === 0) {
      console.log('没有健康建议，设置默认建议');
      result.tips = [
        '建议多喝水，保持身体水分',
        '增加蔬菜水果摄入，补充维生素',
        '控制盐分和油脂摄入，保持饮食清淡'
      ];
    }

    // 确保菜品分析数据存在
    if (!result.dishAnalysis) {
      console.log('没有菜品分析数据，设置空数组');
      result.dishAnalysis = [];
    }

    // 确保下一餐推荐存在
    if (!result.nextMealRecommendation) {
      console.log('没有下一餐推荐，设置默认推荐');
      result.nextMealRecommendation = '建议下一餐选择清淡的蔬菜类菜品';
    }

    console.log('处理后的分析结果:', result);
    return result;
  },

  onShow() {
    this.setData({
      floatingAIVisible: true
    })
  },

  // 获取健康评分文本
  getHealthScoreText(score) {
    if (score >= 90) {
      return '优秀！您的饮食搭配非常健康，继续保持！'
    } else if (score >= 80) {
      return '良好！您的饮食搭配比较健康，可以进一步优化。'
    } else if (score >= 70) {
      return '一般！建议调整饮食搭配，增加营养均衡性。'
    } else if (score >= 60) {
      return '需要改善！建议咨询营养师，制定个性化饮食计划。'
    } else {
      return '需要重点关注！建议及时调整饮食习惯，注意营养均衡。'
    }
  },

  // 返回上一页
  goBack() {
    wx.navigateBack({
      delta: 1
    })
  },

  // 分享结果
  shareResult() {
    wx.showToast({
      title: '分享功能开发中',
      icon: 'none'
    })
  },

  // 重新分析
  reAnalyze() {
    wx.navigateBack({
      delta: 1
    })
  },

  // 保存结果
  saveResult() {
    if (!this.data.analysisResult) {
      this.showError('没有可保存的结果')
      return
    }

    // 保存到本地存储
    try {
      const savedResults = wx.getStorageSync('dietAnalysisHistory') || []
      const newResult = {
        ...this.data.analysisResult,
        timestamp: new Date().toISOString(),
        id: Date.now().toString()
      }
      savedResults.unshift(newResult)
      
      // 只保留最近20条记录
      if (savedResults.length > 20) {
        savedResults.splice(20)
      }
      
      wx.setStorageSync('dietAnalysisHistory', savedResults)
      
      // 计算并保存今日摄入热量
      this.updateTodayCalories()
      
      wx.showToast({
        title: '保存成功',
        icon: 'success'
      })
    } catch (error) {
      console.error('保存失败:', error)
      this.showError('保存失败，请重试')
    }
  },

  // 更新今日摄入热量
  updateTodayCalories() {
    try {
      // 获取当前分析结果的总热量
      let totalCalories = 0
      if (this.data.analysisResult && this.data.analysisResult.nutrition) {
        totalCalories = this.data.analysisResult.nutrition.total_calories || 0
      } else if (this.data.analysisResult && this.data.analysisResult.dishAnalysis) {
        // 如果没有总营养信息，计算所有菜品的总热量
        totalCalories = this.data.analysisResult.dishAnalysis.reduce((sum, dish) => {
          return sum + (dish.calories || 0)
        }, 0)
      }

      if (totalCalories > 0) {
        // 获取今日已摄入的热量
        const today = new Date().toDateString()
        const dailyCalories = wx.getStorageSync('dailyCalories') || {}
        
        // 累加今日摄入热量
        if (!dailyCalories[today]) {
          dailyCalories[today] = 0
        }
        dailyCalories[today] += totalCalories
        
        // 保存到本地存储
        wx.setStorageSync('dailyCalories', dailyCalories)
        
        // 更新全局数据
        if (app.globalData) {
          app.globalData.todayCalories = dailyCalories[today]
        }
        
        console.log('今日摄入热量已更新:', dailyCalories[today])
      }
    } catch (error) {
      console.error('更新今日摄入热量失败:', error)
    }
  },

  // 显示悬浮AI聊天
  showChatFromFloating() {
    // 触发全局聊天弹窗
    if (app.globalData.showChatPopup) {
      app.globalData.showChatPopup()
    }
  },

  // 显示错误信息
  showError(message) {
    wx.showToast({
      title: message,
      icon: 'none',
      duration: 2000
    })
  },

  // 分享小程序
  onShareAppMessage() {
    return {
      title: '饮食分析结果',
      path: '/pages/index/index',
      imageUrl: '/images/share-diet.jpg'
    }
  },

  // 分享到朋友圈
  onShareTimeline() {
    return {
      title: '饮食分析结果',
      imageUrl: '/images/share-diet.jpg'
    }
  }
}) 