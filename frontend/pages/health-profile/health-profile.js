// 引入API配置
const api = require('../../config/api.js')

Page({
  data: {
    healthProfile: {
      height: '',
      weight: '',
      age: '',
      healthGoal: '',
      exerciseFrequency: '',
      dietPreference: '',
      sleepQuality: '',
      stressLevel: '',
      smoking: '',
      drinking: '',
      workType: ''
    },
    
    editingField: '',
    editingValue: '',
    showEditModal: false,
    
    // 选项选择相关
    showOptionsModal: false,
    currentOptions: {
      field: '',
      options: []
    },
    
    // 计算属性
    bmi: '--',
    bmiStatus: '请输入身高体重',
    bmiStatusClass: '',
    dailyCalories: '2000',
    dailyWater: '2000',
    weeklyExercise: '3-5',
    
    // 健康得分和等级
    healthScore: 85,
    scoreLevel: '良好',
    scoreLevelClass: 'good',
    
    // 健康标签
    healthTags: [],
    
    // 字段名称映射
    fieldNames: {
      height: '身高',
      weight: '体重',
      age: '年龄',
      healthGoal: '健康目标',
      exerciseFrequency: '运动频率',
      dietPreference: '饮食偏好',
      sleepQuality: '睡眠质量',
      stressLevel: '压力水平',
      smoking: '吸烟情况',
      drinking: '饮酒情况',
      workType: '工作类型'
    }
  },

  onLoad: function (options) {
    wx.setNavigationBarTitle({
      title: '健康小助手'
    });
    
    // 显示加载提示
    wx.showLoading({
      title: '加载中...'
    });
    
    this.loadHealthProfile().then(() => {
      wx.hideLoading();
    }).catch((error) => {
      wx.hideLoading();
      console.error('健康档案页面加载失败:', error);
      wx.showToast({
        title: '加载失败',
        icon: 'error',
        duration: 2000
      });
    });
  },

  onShow: function() {
    // 每次显示页面时都从数据库强制刷新数据
    this.forceRefreshFromDatabase();
    
    // 检查是否需要刷新
    const app = getApp();
    if (app && app.globalData && app.globalData.needRefreshHealthProfile) {
      app.globalData.needRefreshHealthProfile = false;
      this.forceRefreshFromDatabase();
    }
  },

  // 手动刷新数据
  refreshData: function() {
    wx.showLoading({
      title: '刷新中...'
    });
    
    // 强制从数据库重新加载数据
    this.forceRefreshFromDatabase().then(() => {
      wx.hideLoading();
      wx.showToast({
        title: '数据已同步',
        icon: 'success',
        duration: 1500
      });
    }).catch((error) => {
      wx.hideLoading();
      wx.showToast({
        title: '刷新失败',
        icon: 'error',
        duration: 2000
      });
      console.error('刷新失败:', error);
    });
  },

  // 强制从数据库刷新数据
  async forceRefreshFromDatabase() {
    try {
      const userID = this.getUserID();
      
      if (!userID || userID === 'null') {
        throw new Error('用户ID无效');
      }
      
      // 直接调用后端API，不使用本地存储合并
      await this.loadUserFromBackendDirectly(userID);
      
      // 计算健康指标
      this.calculateHealthMetrics();
      
      // 加载健康标签
      await this.loadHealthTags();
      
      return Promise.resolve();
    } catch (error) {
      console.error('强制刷新失败:', error);
      return Promise.reject(error);
    }
  },

  // 直接从后端加载数据，不合并本地存储
  async loadUserFromBackendDirectly(userID) {
    try {
      // 获取用户基本信息
      const userResponse = await this.getUserInfo(userID)
      
      if (userResponse.success && userResponse.data) {
        const userData = userResponse.data
        
        // 获取健康档案信息
        const healthResponse = await this.fetchHealthProfileFromAPI(userID)
        
        // 处理身高和体重数据，去除单位
        let height = userData.height || ''
        let weight = userData.weight || ''
        
        if (height && typeof height === 'string') {
          height = height.replace('cm', '').replace('CM', '').trim()
        }
        if (weight && typeof weight === 'string') {
          weight = weight.replace('kg', '').replace('KG', '').trim()
        }
        
        let healthProfile = {
          height: height,
          weight: weight,
          age: userData.age || '',
          gender: userData.gender || '',
          nickname: userData.nickname || '',
          healthGoal: '',
          exerciseFrequency: '',
          dietPreference: '',
          sleepQuality: '',
          stressLevel: '',
          smoking: '',
          drinking: '',
          workType: ''
        }
        
        if (healthResponse.success && healthResponse.data) {
          const healthData = healthResponse.data
          
          // 直接使用数据库中的值，包括空值
          healthProfile.healthGoal = healthData.health_goal || ''
          healthProfile.exerciseFrequency = healthData.exercise_frequency || ''
          healthProfile.dietPreference = healthData.diet_preference || ''
          healthProfile.sleepQuality = healthData.sleep_quality || ''
          healthProfile.stressLevel = healthData.stress_level || ''
          healthProfile.smoking = healthData.smoking || ''
          healthProfile.drinking = healthData.drinking || ''
          healthProfile.workType = healthData.work_type || ''
        }
        
        // 添加更新时间戳
        healthProfile.lastUpdate = new Date().toLocaleString('zh-CN');
        
        // 设置数据到页面
        this.setData({
          healthProfile: healthProfile
        })
        
        // 加载健康标签
        await this.loadHealthTags()
      }
    } catch (error) {
      console.error('直接从后端加载用户信息失败:', error)
      throw error
    }
  },

  // 刷新健康档案（供外部调用）
  refreshHealthProfile: function() {
    this.loadHealthProfile().then(() => {
      // 刷新完成
    }).catch((error) => {
      console.error('健康档案刷新失败:', error);
    });
  },

  // 加载健康档案
  async loadHealthProfile() {
    try {
      // 直接从数据库获取用户信息
      const userID = this.getUserID()
      
      if (userID && userID !== 'null') {
        await this.loadUserFromBackendDirectly(userID)
      }
      
      // 加载完数据后计算BMI和建议
      this.calculateHealthMetrics()
      
      // 加载健康标签
      this.loadHealthTags()
      
      // 返回Promise
      return Promise.resolve()
    } catch (error) {
      console.error('加载健康档案失败:', error)
      return Promise.reject(error)
    }
  },



  // 获取用户ID
  getUserID() {
    const app = getApp()
    let userID = app.globalData.userID || wx.getStorageSync('userID') || null
    
    // 如果用户ID为空，使用测试用户ID
    if (!userID || userID === 'null') {
      userID = '82aa8df6-bb49-4d63-a0b8-73387f45ae6e'
    }
    
    return userID
  },

  // 调用获取用户信息API
  async getUserInfo(userID) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: api.baseURL + '/api/v1/user/get',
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

  // 调用获取健康档案API
  async fetchHealthProfileFromAPI(userID) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: api.baseURL + '/api/v1/health-profile/get',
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

  // 调用更新健康档案API
  async updateHealthProfile(userID, updateData) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: api.baseURL + '/api/v1/health-profile/update',
        method: 'POST',
        data: {
          user_id: userID,
          ...updateData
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

  // 调用更新用户信息API
  async updateUserInfo(userID, updateData) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: api.user.update,
        method: 'POST',
        data: {
          user_id: userID,
          ...updateData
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



  // 计算健康指标
  calculateHealthMetrics: function() {
    const { height, weight, age } = this.data.healthProfile;
    
    if (height && weight) {
      // 计算BMI
      const heightInMeters = height / 100;
      const bmi = (weight / (heightInMeters * heightInMeters)).toFixed(1);
      
      // 判断BMI状态
      let bmiStatus = '';
      let bmiStatusClass = '';
      if (bmi < 18.5) {
        bmiStatus = '偏瘦';
        bmiStatusClass = 'underweight';
      } else if (bmi < 24) {
        bmiStatus = '正常';
        bmiStatusClass = 'normal';
      } else if (bmi < 28) {
        bmiStatus = '偏胖';
        bmiStatusClass = 'overweight';
      } else {
        bmiStatus = '肥胖';
        bmiStatusClass = 'obese';
      }
      
      // 计算每日建议卡路里（基于年龄、体重的简单估算）
      let dailyCalories = '2000';
      if (age && weight) {
        // 基础代谢率估算 (BMR)
        const bmr = 10 * weight + 6.25 * height - 5 * age + 5; // 男性公式
        dailyCalories = Math.round(bmr * 1.5).toString(); // 考虑日常活动
      }
      
      // 计算每日建议饮水量（基于体重）
      const dailyWater = Math.round(weight * 35).toString();
      
      // 根据BMI状态建议运动频率
      let weeklyExercise = '3-5';
      if (bmi < 18.5) {
        weeklyExercise = '2-3';
      } else if (bmi >= 28) {
        weeklyExercise = '5-7';
      }
      
      // 计算健康得分
      const healthScore = this.calculateHealthScore(bmi, age);
      const { scoreLevel, scoreLevelClass } = this.getScoreLevelInfo(healthScore);
      
      this.setData({
        bmi,
        bmiStatus,
        bmiStatusClass,
        dailyCalories,
        dailyWater,
        weeklyExercise,
        healthScore,
        scoreLevel,
        scoreLevelClass
      });
      
      // 生成健康标签
      this.generateHealthTags();
    } else {
      // 没有身高体重时，生成基础标签
      this.generateBasicTags();
    }
  },

  // 计算健康得分
  calculateHealthScore: function(bmi, age) {
    let score = 100;
    
    // BMI得分 (40分)
    if (bmi < 18.5) {
      score -= 15; // 偏瘦
    } else if (bmi >= 28) {
      score -= 20; // 肥胖
    } else if (bmi >= 24) {
      score -= 10; // 偏胖
    }
    // 正常BMI不扣分
    
    // 年龄得分 (20分)
    if (age) {
      if (age > 60) {
        score -= 5; // 老年需要特别关注
      } else if (age < 18) {
        score -= 3; // 青少年发育期
      }
    }
    
    // 随机生活习惯得分 (40分)
    const { exerciseFrequency, dietPreference, healthGoal } = this.data.healthProfile;
    
    if (exerciseFrequency && exerciseFrequency !== '偶尔运动') {
      score += 5; // 有规律运动加分
    }
    
    if (dietPreference && dietPreference !== '均衡饮食') {
      score -= 3; // 特殊饮食偏好需要注意
    }
    
    // 确保得分在0-100之间
    return Math.max(0, Math.min(100, Math.round(score)));
  },

  // 获取得分等级信息
  getScoreLevelInfo: function(score) {
    if (score >= 90) {
      return { scoreLevel: '优秀', scoreLevelClass: 'excellent' };
    } else if (score >= 80) {
      return { scoreLevel: '良好', scoreLevelClass: 'good' };
    } else if (score >= 70) {
      return { scoreLevel: '一般', scoreLevelClass: 'fair' };
    } else {
      return { scoreLevel: '需改善', scoreLevelClass: 'poor' };
    }
  },

  // 生成健康标签
  generateHealthTags: async function() {
    try {
      const userID = this.getUserID();
      if (!userID) {
        console.error('用户ID不存在');
        this.generateBasicTags();
        return;
      }

      // 调用后端API生成健康标签
      const response = await api.healthTagAPI.generateHealthTags(userID);
      
      if (response.success && response.data) {
        this.setData({
          healthTags: response.data
        });
      } else {
        console.error('生成健康标签失败:', response.message);
        this.generateBasicTags();
      }
    } catch (error) {
      console.error('生成健康标签出错:', error);
      this.generateBasicTags();
      }
  },

  // 从后端获取健康标签
  loadHealthTags: async function() {
    try {
      const userID = this.getUserID();
      if (!userID) {
        console.error('用户ID不存在');
        this.generateBasicTags();
        return;
      }

      const response = await api.healthTagAPI.getHealthTags(userID);
      
      if (response.success && response.data && response.data.length > 0) {
    this.setData({
          healthTags: response.data
        });
      } else {
        // 如果没有标签，生成新的
        await this.generateHealthTags();
      }
    } catch (error) {
      console.error('获取健康标签失败:', error);
      this.generateBasicTags();
    }
  },

  // 生成基础标签（当没有完整信息时）
  generateBasicTags: function() {
    const basicTags = [
      { id: 1, icon: '📝', text: '完善档案', type: 'suggestion' },
      { id: 2, icon: '🎯', text: '设定目标', type: 'suggestion' },
      { id: 3, icon: '💪', text: '健康生活', type: 'info' },
      { id: 4, icon: '📊', text: '数据监测', type: 'info' }
    ];
    
    this.setData({
      healthTags: basicTags
    });
    
    // 初始化默认健康得分
    this.setData({
      healthScore: 75,
      scoreLevel: '一般',
      scoreLevelClass: 'fair'
    });
  },

  // 获取字段中文名称
  getFieldName: function(field) {
    return this.data.fieldNames[field] || field;
  },

  // 获取预设选项
  getPresetOptions: function(field) {
    const presetOptions = {
      healthGoal: [
        '保持健康',
        '减重瘦身',
        '增重增肌',
        '改善体质',
        '预防疾病',
        '提高免疫力'
      ],
      exerciseFrequency: [
        '很少运动',
        '偶尔运动',
        '每周2-3次',
        '每周4-5次',
        '每天运动',
        '专业训练'
      ],
      dietPreference: [
        '均衡饮食',
        '清淡饮食',
        '素食主义',
        '低碳水饮食',
        '高蛋白饮食',
        '无糖饮食',
        '无麸质饮食'
      ],
      sleepQuality: [
        '睡眠质量很好',
        '睡眠质量一般',
        '经常失眠',
        '睡眠时间不足',
        '睡眠时间过长'
      ],
      stressLevel: [
        '压力很小',
        '压力一般',
        '压力较大',
        '压力很大',
        '经常焦虑'
      ],
      smoking: [
        '不吸烟',
        '偶尔吸烟',
        '经常吸烟',
        '已戒烟',
        '被动吸烟'
      ],
      drinking: [
        '不饮酒',
        '偶尔饮酒',
        '经常饮酒',
        '已戒酒',
        '社交饮酒'
      ],
      workType: [
        '久坐办公',
        '站立工作',
        '体力劳动',
        '居家办公',
        '户外工作',
        '轮班工作'
      ]
    };
    
    return presetOptions[field] || [];
  },

  // 获取输入框类型
  getInputType: function(field) {
    if (['height', 'weight', 'age'].includes(field)) {
      return 'number';
    }
    return 'text';
  },

  // 删除健康标签
  deleteHealthTag: function(e) {
    const tagId = e.currentTarget.dataset.id;
    const currentTags = this.data.healthTags;
    const updatedTags = currentTags.filter(tag => tag.id !== tagId);
    
    this.setData({
      healthTags: updatedTags
    });
    
    // 同步到后端
    this.updateHealthTagsOnBackend(updatedTags);
  },

  // 更新后端健康标签
  updateHealthTagsOnBackend: async function(tags) {
    try {
      const userID = this.getUserID();
      if (!userID) {
        return;
      }
      
      const response = await api.healthTagAPI.updateHealthTags(userID, tags);
      if (!response.success) {
        wx.showToast({
          title: '标签更新失败',
          icon: 'error',
          duration: 2000
        });
      }
    } catch (error) {
      wx.showToast({
        title: '标签更新失败',
        icon: 'error',
        duration: 2000
      });
    }
  },

  // 编辑字段
  editField: function(e) {
    const { field } = e.currentTarget.dataset;
    const currentValue = this.data.healthProfile[field] || '';
    
    this.setData({
      editingField: field,
      editingValue: currentValue,
      showEditModal: true
    });
  },

  // 输入值变化
  onInputChange: function(e) {
    this.setData({
      editingValue: e.detail.value
    });
  },

  // 选择预设选项
  selectPresetOption: function(e) {
    const option = e.currentTarget.dataset.option;
    this.setData({
      editingValue: option
    });
    
    // 显示选中反馈
    wx.showToast({
      title: '已选择: ' + option,
      icon: 'none',
      duration: 1000
    });
  },

  // 显示健康目标选项
  showGoalOptions: function() {
    this.setData({
      showOptionsModal: true,
      currentOptions: {
        field: 'healthGoal',
        options: this.getPresetOptions('healthGoal')
      }
    });
  },

  // 显示运动频率选项
  showExerciseOptions: function() {
    this.setData({
      showOptionsModal: true,
      currentOptions: {
        field: 'exerciseFrequency',
        options: this.getPresetOptions('exerciseFrequency')
      }
    });
  },

  // 显示饮食偏好选项
  showDietOptions: function() {
    this.setData({
      showOptionsModal: true,
      currentOptions: {
        field: 'dietPreference',
        options: this.getPresetOptions('dietPreference')
      }
    });
  },

  // 显示睡眠质量选项
  showSleepOptions: function() {
    this.setData({
      showOptionsModal: true,
      currentOptions: {
        field: 'sleepQuality',
        options: this.getPresetOptions('sleepQuality')
      }
    });
  },

  // 显示压力水平选项
  showStressOptions: function() {
    this.setData({
      showOptionsModal: true,
      currentOptions: {
        field: 'stressLevel',
        options: this.getPresetOptions('stressLevel')
      }
    });
  },

  // 显示吸烟情况选项
  showSmokingOptions: function() {
    this.setData({
      showOptionsModal: true,
      currentOptions: {
        field: 'smoking',
        options: this.getPresetOptions('smoking')
      }
    });
  },

  // 显示饮酒情况选项
  showDrinkingOptions: function() {
    this.setData({
      showOptionsModal: true,
      currentOptions: {
        field: 'drinking',
        options: this.getPresetOptions('drinking')
      }
    });
  },

  // 显示工作类型选项
  showWorkOptions: function() {
    this.setData({
      showOptionsModal: true,
      currentOptions: {
        field: 'workType',
        options: this.getPresetOptions('workType')
      }
    });
  },

  // 选择选项
  selectOption: function(e) {
    const option = e.currentTarget.dataset.option;
    const field = this.data.currentOptions.field;
    
    // 更新健康档案数据
    const healthProfile = { ...this.data.healthProfile };
    healthProfile[field] = option;
    
    this.setData({
      healthProfile: healthProfile,
      showOptionsModal: false
    });

    // 立即保存到数据库
    this.saveOptions(field, option);
  },

  // 取消选项选择
  cancelOptions: function() {
    this.setData({
      showOptionsModal: false
    });
  },

  // 保存选项到数据库
  saveOptions: function(field, value) {
    const that = this;
    try {
      const userID = this.getUserID();
      if (!userID) {
        console.error('用户ID不存在');
        return;
      }

      // 更新健康档案 - 使用正确的字段名映射
      const updateData = {};
      if (field === 'healthGoal') updateData.health_goal = value;
      if (field === 'exerciseFrequency') updateData.exercise_frequency = value;
      if (field === 'dietPreference') updateData.diet_preference = value;
      if (field === 'sleepQuality') updateData.sleep_quality = value;
      if (field === 'stressLevel') updateData.stress_level = value;
      if (field === 'smoking') updateData.smoking = value;
      if (field === 'drinking') updateData.drinking = value;
      if (field === 'workType') updateData.work_type = value;
      
      this.updateHealthProfile(userID, updateData).then(() => {
        wx.showToast({
          title: '保存成功',
          icon: 'success',
          duration: 1500
        });
      }).catch((error) => {
        console.error('保存选项失败:', error);
        wx.showToast({
          title: '保存失败',
          icon: 'error',
          duration: 2000
        });
      });

    } catch (error) {
      console.error('保存选项失败:', error);
      wx.showToast({
        title: '保存失败',
        icon: 'error',
        duration: 2000
      });
    }
  },

  // 保存编辑
  async saveEdit() {
    const { editingField, editingValue } = this.data;
    
    if (!editingValue.trim()) {
      wx.showToast({
        title: '请输入内容',
        icon: 'none'
      });
      return;
    }
    
    // 验证数值字段
    if (['height', 'weight', 'age'].includes(editingField)) {
      const numValue = parseFloat(editingValue.trim());
      if (isNaN(numValue) || numValue <= 0) {
        wx.showToast({
          title: '请输入有效数值',
          icon: 'none'
        });
        return;
      }
      
      // 范围检查
      if (editingField === 'height' && (numValue < 50 || numValue > 250)) {
        wx.showToast({
          title: '身高范围：50-250cm',
          icon: 'none'
        });
        return;
      }
      
      if (editingField === 'weight' && (numValue < 20 || numValue > 300)) {
        wx.showToast({
          title: '体重范围：20-300kg',
          icon: 'none'
        });
        return;
      }
      
      if (editingField === 'age' && (numValue < 1 || numValue > 150)) {
        wx.showToast({
          title: '年龄范围：1-150岁',
          icon: 'none'
        });
        return;
      }
    }
    
    // 先更新页面显示
    const healthProfile = { ...this.data.healthProfile };
    healthProfile[editingField] = editingValue.trim();
    
    this.setData({
      healthProfile,
      showEditModal: false
    });
    
    // 同步到数据库
    try {
      const userID = this.getUserID();
      if (['height', 'weight', 'age'].includes(editingField)) {
        // 基础信息更新到用户表
        const updateData = {};
        if (editingField === 'height') updateData.height = editingValue.trim() + 'cm';
        if (editingField === 'weight') updateData.weight = editingValue.trim() + 'kg';
        if (editingField === 'age') updateData.age = parseInt(editingValue.trim());
        
        const result = await this.updateUserInfo(userID, updateData);
      } else {
        // 生活习惯信息更新到健康档案表
        const updateData = {};
        if (editingField === 'healthGoal') updateData.health_goal = editingValue.trim();
        if (editingField === 'exerciseFrequency') updateData.exercise_frequency = editingValue.trim();
        if (editingField === 'dietPreference') updateData.diet_preference = editingValue.trim();
        if (editingField === 'sleepQuality') updateData.sleep_quality = editingValue.trim();
        if (editingField === 'stressLevel') updateData.stress_level = editingValue.trim();
        if (editingField === 'smoking') updateData.smoking = editingValue.trim();
        if (editingField === 'drinking') updateData.drinking = editingValue.trim();
        if (editingField === 'workType') updateData.work_type = editingValue.trim();
        
        const result = await this.updateHealthProfile(userID, updateData);
      }
      
      // 如果修改了身高、体重、年龄，重新计算健康指标
      if (['height', 'weight', 'age'].includes(editingField)) {
        this.calculateHealthMetrics();
      }
      
      wx.showToast({
        title: '保存成功',
        icon: 'success'
      });
      
    } catch (error) {
      console.error('同步到数据库失败:', error);
      wx.showToast({
        title: '保存失败',
        icon: 'error'
      });
    }
  },

  // 取消编辑
  cancelEdit: function() {
    this.setData({
      showEditModal: false,
      editingField: '',
      editingValue: ''
    });
  },





  // AI自动填充健康档案信息
  updateHealthProfileFromAI: function(aiData) {
    const healthProfile = { ...this.data.healthProfile };
    let hasUpdates = false;
    
    // 基础信息
    if (aiData.height && !healthProfile.height) {
      healthProfile.height = aiData.height;
      hasUpdates = true;
    }
    
    if (aiData.weight && !healthProfile.weight) {
      healthProfile.weight = aiData.weight;
      hasUpdates = true;
    }
    
    if (aiData.age && !healthProfile.age) {
      healthProfile.age = aiData.age;
      hasUpdates = true;
    }
    
    // 健康目标
    if (aiData.healthGoal && !healthProfile.healthGoal) {
      healthProfile.healthGoal = aiData.healthGoal;
      hasUpdates = true;
    }
    
    // 生活习惯
    if (aiData.exerciseFrequency && !healthProfile.exerciseFrequency) {
      healthProfile.exerciseFrequency = aiData.exerciseFrequency;
      hasUpdates = true;
    }
    
    if (aiData.dietPreference && !healthProfile.dietPreference) {
      healthProfile.dietPreference = aiData.dietPreference;
      hasUpdates = true;
    }
    
    if (aiData.sleepQuality && !healthProfile.sleepQuality) {
      healthProfile.sleepQuality = aiData.sleepQuality;
      hasUpdates = true;
    }
    
    if (aiData.stressLevel && !healthProfile.stressLevel) {
      healthProfile.stressLevel = aiData.stressLevel;
      hasUpdates = true;
    }
    
    if (aiData.smoking && !healthProfile.smoking) {
      healthProfile.smoking = aiData.smoking;
      hasUpdates = true;
    }
    
    if (aiData.drinking && !healthProfile.drinking) {
      healthProfile.drinking = aiData.drinking;
      hasUpdates = true;
    }
    
    if (aiData.workType && !healthProfile.workType) {
      healthProfile.workType = aiData.workType;
      hasUpdates = true;
    }
    
    if (hasUpdates) {
      this.setData({ healthProfile });
      this.calculateHealthMetrics();
      
      wx.showToast({
        title: 'AI已自动完善您的健康档案',
        icon: 'success',
        duration: 2000
      });
    }
  },



  // 保存所有健康档案
  async saveAllHealthProfile() {
    try {
      wx.showLoading({
        title: '保存中...'
      });
      
      const userID = this.getUserID();
      const healthProfile = this.data.healthProfile;
      
      // 更新用户基础信息
      const userUpdateData = {};
      if (healthProfile.height) userUpdateData.height = healthProfile.height + 'cm';
      if (healthProfile.weight) userUpdateData.weight = healthProfile.weight + 'kg';
      if (healthProfile.age) userUpdateData.age = parseInt(healthProfile.age);
      
      if (Object.keys(userUpdateData).length > 0) {
        const userResult = await this.updateUserInfo(userID, userUpdateData);
      }
      
      // 更新健康档案信息
      const healthUpdateData = {};
      if (healthProfile.healthGoal) healthUpdateData.health_goal = healthProfile.healthGoal;
      if (healthProfile.exerciseFrequency) healthUpdateData.exercise_frequency = healthProfile.exerciseFrequency;
      if (healthProfile.dietPreference) healthUpdateData.diet_preference = healthProfile.dietPreference;
      if (healthProfile.sleepQuality) healthUpdateData.sleep_quality = healthProfile.sleepQuality;
      if (healthProfile.stressLevel) healthUpdateData.stress_level = healthProfile.stressLevel;
      if (healthProfile.smoking) healthUpdateData.smoking = healthProfile.smoking;
      if (healthProfile.drinking) healthUpdateData.drinking = healthProfile.drinking;
      if (healthProfile.workType) healthUpdateData.work_type = healthProfile.workType;
      
      if (Object.keys(healthUpdateData).length > 0) {
        const healthResult = await this.updateHealthProfile(userID, healthUpdateData);
      }
      
      // 重新计算健康指标
      this.calculateHealthMetrics();
      
      wx.hideLoading();
      wx.showToast({
        title: '保存成功',
        icon: 'success',
        duration: 2000
      });
      
    } catch (error) {
      wx.hideLoading();
      console.error('保存健康档案失败:', error);
      wx.showToast({
        title: '保存失败',
        icon: 'error',
        duration: 2000
      });
    }
  },

  // 测试数据同步
  async testDataSync() {
    try {
      wx.showLoading({
        title: '测试同步中...'
      });
      
      const userID = this.getUserID();
      
      // 测试更新用户信息
      const userUpdateResult = await this.updateUserInfo(userID, {
        height: '180cm',
        weight: '75kg',
        age: 28
      });
      
      // 测试更新健康档案
      const healthUpdateResult = await this.updateHealthProfile(userID, {
        health_goal: '增重增肌',
        exercise_frequency: '每周5-6次',
        diet_preference: '高蛋白饮食'
      });
      
      // 强制刷新数据
      await this.forceRefreshFromDatabase();
      
      wx.hideLoading();
      wx.showToast({
        title: '同步测试完成',
        icon: 'success',
        duration: 2000
      });
      
    } catch (error) {
      wx.hideLoading();
      console.error('数据同步测试失败:', error);
      wx.showToast({
        title: '同步测试失败',
        icon: 'error',
        duration: 2000
      });
    }
  },

  // 测试数据设置
  testDataSetting() {
    const testData = {
      height: '175',
      weight: '70',
      age: '25',
      gender: '男',
      nickname: '测试用户',
      healthGoal: '保持健康',
      exerciseFrequency: '一周运动2-3次',
      dietPreference: '均衡饮食',
      sleepQuality: '睡眠质量一般',
      stressLevel: '压力较大',
      smoking: '不吸烟',
      drinking: '不饮酒',
      workType: '久坐办公'
    }
    
    this.setData({
      healthProfile: testData
    })
  }

}); 