Component({
  properties: {
    visible: {
      type: Boolean,
      value: false
    },
    currentStep: {
      type: Number,
      value: 0
    }
  },

  data: {
    guideSteps: [
      {
        id: 'ai-chat',
        title: '开始AI对话',
        description: '点击"开始对话"按钮，与AI助手聊天获取健康建议',
        position: { top: '210rpx', left: '40rpx', width: 'calc(100% - 80rpx)', height: '300rpx' }
      },
      {
        id: 'diet',
        title: '拍照分析饮食',
        description: '点击"饮食推荐"，然后拍照上传菜品图片进行营养分析',
        position: { top: '530rpx', left: '30rpx', width: 'calc(33.33% - 20rpx)', height: '330rpx' }
      },
      {
        id: 'exercise',
        title: '录制运动视频',
        description: '点击"运动指导"，录制您的运动视频，AI会分析姿势',
        position: { top: '530rpx', left: 'calc(33.33% + 10rpx)', width: 'calc(33.33% - 20rpx)', height: '330rpx' }
      },
      {
        id: 'tcm',
        title: '中医体质分析',
        description: '点击"中医养生"，描述您的症状，获得中医调理建议',
        position: { top: '530rpx', left: 'calc(66.66% )', width: 'calc(33.33% - 30rpx)', height: '330rpx' }
      },
      {
        id: 'health-status',
        title: '查看健康状态',
        description: '点击"身体感受"和"健康打卡"来记录您的每日状态',
        position: { top: '900rpx', left: '40rpx', width: 'calc(100% - 80rpx)', height: '340rpx' }
      }
    ]
  },

  methods: {
    // 下一步
    nextStep() {
      const { currentStep, guideSteps } = this.data;
      if (currentStep < guideSteps.length - 1) {
        this.setData({
          currentStep: currentStep + 1
        });
      } else {
        this.completeGuide();
      }
    },

    // 上一步
    prevStep() {
      const { currentStep } = this.data;
      if (currentStep > 0) {
        this.setData({
          currentStep: currentStep - 1
        });
      }
    },

    // 跳过引导
    skipGuide() {
      this.completeGuide();
    },

    // 完成引导
    completeGuide() {
      // 保存引导完成状态
      wx.setStorageSync('guideCompleted', true);
      this.triggerEvent('complete');
    },

    // 点击高亮区域
    onHighlightClick() {
      this.nextStep();
    }
  }
}); 