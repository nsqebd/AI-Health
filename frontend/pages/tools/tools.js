const app = getApp()
// 引入API配置
const api = require('../../config/api.js')
const { usageStatsManager } = require('../../utils/usage-stats.js')

Page({
  data: {
    // 媒体相关
    videoPath: '',
    imagePath: '',
    isRecording: false,
    recordHint: '点击录制运动视频',
    showCamera: false,
    useAlternativeVideoConfig: false,
    
    // 分析结果
    analysisResult: '',
    isAnalyzing: false,
    analyzingText: '',
    
    // 动作记录
    actionRecords: [],
    displayedRecords: [], // 当前显示的记录
    recordsPageSize: 5, // 每页显示数量
    currentPage: 1, // 当前页码
    hasMoreRecords: false, // 是否还有更多记录
    
    // 搜索过的动作记录
    searchedActions: [],
    
    // 页面状态
    chatVisible: false,
    floatingAIVisible: true,
    
    // 相机相关
    cameraContext: null
  },

  onLoad() {
    console.log('场景化工具页面加载')
    wx.setNavigationBarTitle({
      title: '健康小助手'
    })
    

    
    this.initPage()
  },

  onShow() {
    // 页面显示时初始化相机
    this.initCamera()
  },

  onHide() {
    // 页面隐藏时停止录制
    if (this.data.isRecording) {
      this.stopRecord()
    }
  },

  // 初始化页面
  initPage() {
    this.loadActionRecords()
    // 不再需要单独加载搜索过的动作，会在loadActionRecords完成后自动生成
  },

  // 初始化相机
  initCamera() {
    this.data.cameraContext = wx.createCameraContext()
  },

  // 显示相机
  showCamera() {
    this.setData({
      showCamera: true,
      videoPath: '',
      imagePath: ''
    })
  },

  // 选择视频
  chooseVideo() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['video'],
      sourceType: ['album'],
      maxDuration: 60,
      success: (res) => {
        const videoPath = res.tempFiles[0].tempFilePath
        console.log('选择的视频路径:', videoPath)
        
        // 直接设置视频路径，不依赖getVideoInfo
        this.setData({
          videoPath: videoPath,
          imagePath: '',
          showCamera: false,
          useAlternativeVideoConfig: false,
          videoInfo: res.tempFiles[0] // 保存视频信息用于后续分析
        })
        
        // 输出视频文件信息用于调试
        console.log('视频文件信息:', res.tempFiles[0])
        console.log('视频大小:', res.tempFiles[0].size, 'bytes')
        console.log('视频时长:', res.tempFiles[0].duration, 'ms')
      },
      fail: (error) => {
        console.error('选择视频失败:', error)
        wx.showToast({
          title: '选择视频失败',
          icon: 'none'
        })
      }
    })
  },

  // 视频播放事件
  onVideoPlay(e) {
    console.log('视频开始播放:', e)
  },

  // 视频加载事件
  onVideoLoad(e) {
    console.log('视频加载完成:', e)
  },

  // 视频元数据加载事件
  onVideoLoadedMetadata(e) {
    console.log('视频元数据加载完成:', e)
    console.log('视频时长:', e.detail.duration)
    console.log('视频尺寸:', e.detail.width, 'x', e.detail.height)
  },

  // 视频错误事件
  onVideoError(e) {
    console.error('视频播放错误:', e)
    console.error('错误详情:', e.detail)
    
    // 如果还没有尝试过备用配置，先尝试备用配置
    if (!this.data.useAlternativeVideoConfig) {
      console.log('尝试备用视频配置')
      this.tryAlternativeVideoPlayback()
    } else {
      // 如果备用配置也失败了，显示错误信息
      wx.showModal({
        title: '视频播放失败',
        content: '视频格式可能不兼容。建议：\n1. 使用MP4格式\n2. 重新录制视频\n3. 检查视频文件是否损坏',
        showCancel: true,
        cancelText: '重新选择',
        confirmText: '知道了',
        success: (res) => {
          if (res.cancel) {
            this.retakeMedia()
          }
        }
      })
    }
  },

  // 尝试修复视频播放
  tryFixVideoPlayback() {
    const currentVideoPath = this.data.videoPath
    if (!currentVideoPath) return

    console.log('尝试修复视频播放:', currentVideoPath)
    
    // 方法1: 重新设置视频路径
    this.setData({
      videoPath: ''
    })
    
    setTimeout(() => {
      this.setData({
        videoPath: currentVideoPath
      })
    }, 100)
  },

  // 备用视频播放方案
  tryAlternativeVideoPlayback() {
    const currentVideoPath = this.data.videoPath
    if (!currentVideoPath) return

    console.log('尝试备用视频播放方案')
    
    // 使用不同的视频配置
    this.setData({
      videoPath: '',
      useAlternativeVideoConfig: true
    })
    
    setTimeout(() => {
      this.setData({
        videoPath: currentVideoPath
      })
    }, 200)
  },

  // 选择图片
  chooseImage() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const imagePath = res.tempFiles[0].tempFilePath
        this.setData({
          imagePath: imagePath,
          videoPath: '',
          showCamera: false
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

  // 加载动作记录
  loadActionRecords() {
    try {
      // 从后端API读取数据（会先读Redis缓存，缓存没有再读数据库）
      this.loadFromBackend()
    } catch (error) {
      console.error('加载动作记录失败:', error)
    }
  },

  // 从后端API加载记录
  loadFromBackend() {
    try {
      const userID = wx.getStorageSync('userID') || 'default_user';
      
      wx.request({
        url: api.baseURL + '/api/v1/analysis/records',
        method: 'GET',
        data: {
          user_id: userID,
          type: 'video',
          limit: 50
        },
        success: (res) => {
          if (res.data.success && res.data.data.records) {
            const dbRecords = res.data.data.records;
            console.log('从后端加载到记录:', dbRecords.length, '条');
            
            // 转换数据库记录为前端格式
            const convertedRecords = this.convertDbRecordsToLocal(dbRecords);
            
            this.setData({
              actionRecords: convertedRecords
            });
            this.updateDisplayedRecords();
            
            // 更新搜索过的动作统计
            this.generateSearchedActionsFromRecords();
          } else {
            console.log('没有找到记录或请求失败');
            this.setData({
              actionRecords: []
            });
            this.updateDisplayedRecords();
            this.generateSearchedActionsFromRecords();
          }
        },
        fail: (error) => {
          console.error('从后端加载记录失败:', error);
          // 加载失败时显示空列表
          this.setData({
            actionRecords: []
          });
          this.updateDisplayedRecords();
          this.generateSearchedActionsFromRecords();
        }
      });
    } catch (error) {
      console.error('从后端加载记录异常:', error);
      this.setData({
        actionRecords: []
      });
      this.updateDisplayedRecords();
      this.generateSearchedActionsFromRecords();
    }
  },

  // 转换数据库记录为前端格式
  convertDbRecordsToLocal(dbRecords) {
    return dbRecords.map(dbRecord => {
      let requestData = {};
      let responseData = {};
      
      try {
        requestData = JSON.parse(dbRecord.request_data || '{}');
        responseData = JSON.parse(dbRecord.response_data || '{}');
      } catch (e) {
        console.error('解析数据库记录失败:', e);
        return null; // 解析失败，跳过此记录
      }
      
      // 从response_data.data.action_name中获取动作名称
      let actionName = '';
      if (responseData.data && responseData.data.action_name) {
        actionName = responseData.data.action_name;
      } else if (responseData.action_name) {
        actionName = responseData.action_name;
      } else if (responseData.actionName) {
        actionName = responseData.actionName;
      } else if (requestData.actionName) {
        actionName = requestData.actionName;
      } else if (requestData.action_name) {
        actionName = requestData.action_name;
      }
      
      // 如果没有找到动作名称，跳过此记录
      if (!actionName) {
        console.warn('未找到动作名称，跳过记录:', dbRecord.id);
        return null;
      }
      
      // 获取评分，优先从data中获取
      let score = 0;
      if (responseData.data && responseData.data.overall_score) {
        score = responseData.data.overall_score;
      } else if (responseData.overall_score) {
        score = responseData.overall_score;
      } else if (responseData.score) {
        score = responseData.score;
      }
      
      if (!score) {
        console.warn('未找到评分，跳过记录:', dbRecord.id);
        return null;
      }
      
      return {
        id: dbRecord.id,
        actionName: actionName,
        score: score,
        mediaType: requestData.mediaType || 'video',
        mediaPath: requestData.mediaPath || '',
        analysisResult: responseData.analysis_result || '',
        timeStr: this.formatTime(new Date(dbRecord.created_at).getTime()),
        timestamp: new Date(dbRecord.created_at).getTime(),
        fromDatabase: true,
        // 保存完整的分析数据，包括exercise_plan
        fullAnalysisData: responseData.data || responseData
      };
    }).filter(record => record !== null); // 过滤掉null记录
  },

  // 更新显示的记录
  updateDisplayedRecords() {
    const { actionRecords, recordsPageSize, currentPage } = this.data
    const startIndex = 0
    const endIndex = currentPage * recordsPageSize
    const displayedRecords = actionRecords.slice(startIndex, endIndex)
    const hasMoreRecords = endIndex < actionRecords.length

    this.setData({
      displayedRecords,
      hasMoreRecords
    })
  },

  // 显示更多记录
  showMoreRecords() {
    const { currentPage } = this.data
    this.setData({
      currentPage: currentPage + 1
    })
    this.updateDisplayedRecords()
  },

  // 加载搜索过的动作记录
  loadSearchedActions() {
    try {
      // 从actionRecords中生成搜索过的动作统计
      this.generateSearchedActionsFromRecords();
    } catch (error) {
      console.error('加载搜索过的动作记录失败:', error)
    }
  },

  // 从记录中生成搜索过的动作统计
  generateSearchedActionsFromRecords() {
    const { actionRecords } = this.data;
    
    // 统计每个动作的出现次数和最新时间
    const actionStats = {};
    
    actionRecords.forEach(record => {
      const actionName = record.actionName;
      if (!actionStats[actionName]) {
        actionStats[actionName] = {
          name: actionName,
          searchCount: 0,
          lastTime: 0
        };
      }
      actionStats[actionName].searchCount++;
      if (record.timestamp > actionStats[actionName].lastTime) {
        actionStats[actionName].lastTime = record.timestamp;
      }
    });
    
    // 转换为数组并排序（按搜索次数降序，次数相同时按时间降序）
    const searchedActions = Object.values(actionStats)
      .sort((a, b) => {
        if (b.searchCount !== a.searchCount) {
          return b.searchCount - a.searchCount;
        }
        return b.lastTime - a.lastTime;
      })
      .slice(0, 10) // 只显示前10个
      .map(action => ({
        ...action,
        timeStr: this.formatTime(action.lastTime)
      }));
    
    this.setData({
      searchedActions: searchedActions
    });
  },

  // 切换录制状态
  toggleRecord() {
    if (this.data.isRecording) {
      this.stopRecord()
    } else {
      this.startRecord()
    }
  },

  // 开始录制
  startRecord() {
    if (!this.data.cameraContext) {
      wx.showToast({
        title: '相机未就绪',
        icon: 'none'
      })
      return
    }

    this.data.cameraContext.startRecord({
      success: () => {
        this.setData({
          isRecording: true,
          recordHint: '录制中... 点击停止'
        })
        
        // 30秒后自动停止录制
        setTimeout(() => {
          if (this.data.isRecording) {
            this.stopRecord()
          }
        }, 30000)
      },
      fail: (error) => {
        console.error('开始录制失败:', error)
        wx.showToast({
          title: '录制失败',
          icon: 'none'
        })
      }
    })
  },

  // 停止录制
  stopRecord() {
    if (!this.data.cameraContext || !this.data.isRecording) {
      return
    }

    this.data.cameraContext.stopRecord({
      success: (res) => {
        console.log('录制完成:', res.tempVideoPath)
        this.setData({
          isRecording: false,
          videoPath: res.tempVideoPath,
          recordHint: '录制完成'
        })

        // 保存到历史记录
        this.saveToHistory(res.tempVideoPath)
      },
      fail: (error) => {
        console.error('停止录制失败:', error)
        this.setData({
          isRecording: false,
          recordHint: '录制失败，请重试'
        })
      }
    })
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

  // 重新选择媒体
  retakeMedia() {
    this.setData({
      videoPath: '',
      imagePath: '',
      analysisResult: '',
      isAnalyzing: false,
      showCamera: false,
      recordHint: '点击录制运动视频'
    })
  },

  // 分析媒体文件
  analyzeMedia() {
    if (!this.data.videoPath && !this.data.imagePath) {
      wx.showToast({
        title: '请先选择视频或图片',
        icon: 'none'
      });
      return;
    }

    this.setData({
      isAnalyzing: true,
      analyzingText: 'AI正在分析您的运动姿势...'
    });

    const userID = wx.getStorageSync('userID') || 'default_user';
    const mediaPath = this.data.videoPath || this.data.imagePath;
    const mediaType = this.data.videoPath ? 'video' : 'image';

    // 模拟分析过程
    setTimeout(() => {
      // 调用真实AI分析API
      this.callAnalysisAPI(userID, mediaPath, mediaType);
    }, 1000);
  },

  // 调用AI分析API
  callAnalysisAPI(userID, mediaPath, mediaType) {
    // 无论是图片还是视频，都需要转换为Base64
    if (mediaType === 'image') {
      this.convertImageToBase64(mediaPath).then(base64Data => {
        this.sendAnalysisRequest(userID, base64Data, mediaType, mediaPath);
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
      // 对于视频，直接转换为Base64进行AI分析
      this.convertVideoToBase64(mediaPath).then(base64Data => {
        this.sendAnalysisRequest(userID, base64Data, mediaType, mediaPath);
      }).catch(error => {
        console.error('视频转换失败:', error);
        wx.showToast({
          title: '视频处理失败',
          icon: 'none'
        });
        this.setData({
          isAnalyzing: false
        });
      });
    }
  },

  // 处理视频分析（直接使用视频数据）
  handleVideoAnalysis(userID, videoPath) {
    console.log('处理视频分析:', videoPath);
    
    this.setData({
      isAnalyzing: true,
      analyzingText: '正在分析运动视频...'
    });

    // 直接转换视频为Base64进行AI分析
    this.convertVideoToBase64(videoPath).then(base64Data => {
      console.log('视频转换成功，数据长度:', base64Data.length);
      
      this.setData({
        analyzingText: '正在分析运动姿势...'
      });

      // 直接使用视频数据进行AI分析
      return this.sendAnalysisRequest(userID, base64Data, 'video', videoPath);
      
    }).then(response => {
      if (response.success) {
        const analysisData = response.data;
        
        // 创建分析结果对象
        const analysisResult = {
          action_name: analysisData.action_name || '运动动作',
          overall_score: analysisData.overall_score || 0,
          score_level: analysisData.score_level || '一般',
          analysis_result: analysisData.analysis_result || '',
          posture_analysis: analysisData.posture_analysis || [],
          movement_tips: analysisData.movement_tips || [],
          safety_warnings: analysisData.safety_warnings || [],
          exercise_plan: analysisData.exercise_plan || {},
          mediaType: 'video',
          media_path: videoPath,
          timeStr: this.formatTime(Date.now()),
          timestamp: Date.now(),
          fromAPI: true
        };

        this.setData({
          analysisResult: analysisResult,
          isAnalyzing: false
        });

        // 记录运动分析
        usageStatsManager.recordExerciseAnalysis();

        // 注意：后端已经自动保存了分析记录，不需要重复保存
        // this.saveActionRecord(analysisResult);

        wx.showToast({
          title: '分析完成',
          icon: 'success'
        });

        // 跳转到结果页面
        setTimeout(() => {
          wx.navigateTo({
            url: `/pages/tools-result/tools-result?result=${encodeURIComponent(JSON.stringify(analysisResult))}`
          });
          // 清理分析结果，避免返回时显示
          this.setData({
            analysisResult: null
          });
        }, 1000);
      } else {
        throw new Error(response.message || 'AI分析失败');
      }
    }).catch(error => {
      console.error('视频分析失败:', error);
      this.setData({
        isAnalyzing: false
      });
      
      wx.showModal({
        title: '分析失败',
        content: '视频分析失败，请尝试重新录制或使用图片分析',
        showCancel: false,
        confirmText: '确定'
      });
    });
  },

  // 提取视频关键帧
  extractVideoFrames(videoPath) {
    return new Promise((resolve, reject) => {
      console.log('开始提取视频帧:', videoPath);
      
      // 使用更简单的方法：基于视频时长生成关键帧
      const videoInfo = this.data.videoInfo;
      if (videoInfo && videoInfo.duration) {
        this.generateKeyFramesFromDuration(videoInfo.duration).then(frames => {
          resolve(frames);
        }).catch(reject);
      } else {
        // 如果没有视频信息，使用默认方法
        this.generateMockFrames(videoPath).then(frames => {
          resolve(frames);
        }).catch(reject);
      }
    });
  },

  // 基于视频时长生成关键帧
  generateKeyFramesFromDuration(duration) {
    return new Promise((resolve) => {
      const frames = [];
      const frameCount = 3;
      
      // 根据视频时长选择关键时间点
      const timePoints = this.calculateKeyTimePoints(duration, frameCount);
      
      timePoints.forEach((time, index) => {
        frames.push({
          timestamp: time * 1000,
          data: this.generateMockFrameData(),
          quality: 0.8 + Math.random() * 0.2,
          timePoint: time
        });
      });
      
      console.log('生成关键帧:', frames.length, '个，时间点:', timePoints);
      resolve(frames);
    });
  },

  // 计算关键时间点
  calculateKeyTimePoints(duration, count) {
    const timePoints = [];
    
    if (duration <= 5) {
      // 短视频：0秒、中间、结束
      timePoints.push(0, duration / 2, duration);
    } else if (duration <= 15) {
      // 中等视频：0秒、1/3、2/3、结束
      timePoints.push(0, duration / 3, duration * 2 / 3, duration);
    } else {
      // 长视频：0秒、1/4、1/2、3/4、结束
      timePoints.push(0, duration / 4, duration / 2, duration * 3 / 4, duration);
    }
    
    // 确保不超过请求的数量
    return timePoints.slice(0, count);
  },

  // 使用canvas截取视频帧
  captureVideoFrames(videoPath) {
    return new Promise((resolve, reject) => {
      const frames = [];
      const frameCount = 3; // 提取3个关键帧
      
      // 使用微信小程序的截图功能
      this.captureVideoScreenshots(videoPath, frameCount).then(screenshots => {
        screenshots.forEach((screenshot, index) => {
          frames.push({
            timestamp: index * 1000,
            data: screenshot,
            quality: 0.8 + Math.random() * 0.2
          });
        });
        resolve(frames);
      }).catch(error => {
        console.error('截图失败，使用备用方案:', error);
        // 备用方案：生成模拟帧
        this.generateMockFrames(videoPath).then(resolve).catch(reject);
      });
    });
  },

  // 截取视频截图
  captureVideoScreenshots(videoPath, count) {
    return new Promise((resolve, reject) => {
      const screenshots = [];
      let capturedCount = 0;
      
      // 创建视频上下文
      const videoContext = wx.createVideoContext('videoPlayer');
      
      // 设置视频源
      this.setData({
        tempVideoPath: videoPath
      });
      
      // 等待视频加载
      setTimeout(() => {
        // 尝试在不同时间点截图
        const timePoints = [0, 2, 4]; // 0秒、2秒、4秒
        
        timePoints.forEach((time, index) => {
          setTimeout(() => {
            // 跳转到指定时间
            videoContext.seek(time);
            
            // 等待跳转完成
            setTimeout(() => {
              // 使用canvas截图
              this.captureScreenshot().then(screenshot => {
                screenshots[index] = screenshot;
                capturedCount++;
                
                if (capturedCount === count) {
                  resolve(screenshots);
                }
              }).catch(error => {
                console.error('截图失败:', error);
                // 使用模拟数据
                screenshots[index] = this.generateMockFrameData();
                capturedCount++;
                
                if (capturedCount === count) {
                  resolve(screenshots);
                }
              });
            }, 500);
          }, index * 1000);
        });
      }, 1000);
    });
  },

  // 使用canvas截图
  captureScreenshot() {
    return new Promise((resolve, reject) => {
      const query = wx.createSelectorQuery();
      query.select('#videoCanvas').fields({ node: true, size: true }).exec((res) => {
        if (res[0]) {
          const canvas = res[0].node;
          const ctx = canvas.getContext('2d');
          
          // 设置canvas尺寸
          canvas.width = 300;
          canvas.height = 400;
          
          // 绘制视频帧到canvas
          const video = wx.createVideoContext('videoPlayer');
          
          // 获取canvas数据
          wx.canvasToTempFilePath({
            canvas: canvas,
            success: (res) => {
              // 将临时文件转换为base64
              wx.getFileSystemManager().readFile({
                filePath: res.tempFilePath,
                encoding: 'base64',
                success: (fileRes) => {
                  resolve('data:image/jpeg;base64,' + fileRes.data);
                },
                fail: reject
              });
            },
            fail: reject
          });
        } else {
          reject(new Error('Canvas创建失败'));
        }
      });
    });
  },

  // 生成模拟帧数据
  generateMockFrames(videoPath) {
    return new Promise((resolve) => {
      const frames = [];
      const frameCount = 3;
      
      for (let i = 0; i < frameCount; i++) {
        frames.push({
          timestamp: i * 1000,
          data: this.generateMockFrameData(),
          quality: 0.8 + Math.random() * 0.2
        });
      }
      
      resolve(frames);
    });
  },

  // 生成模拟帧数据（base64格式）
  generateMockFrameData() {
    // 生成一个有效的base64图片数据
    // 这是一个1x1像素的PNG图片的base64编码
    return 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==';
  },

  // 生成更真实的模拟帧数据（基于运动类型）
  generateRealisticFrameData(sportType = 'general') {
    // 根据运动类型生成不同的模拟数据
    const frameDataMap = {
      'squat': 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
      'pushup': 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
      'plank': 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
      'general': 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=='
    };
    
    return frameDataMap[sportType] || frameDataMap['general'];
  },

  // 选择最佳帧
  selectBestFrame(frames) {
    if (frames.length === 0) return null;
    
    // 智能选择最佳帧：优先选择中间时间点的帧
    // 因为运动动作通常在中间时刻最明显
    let bestFrame = frames[0];
    let bestScore = 0;
    
    frames.forEach(frame => {
      let score = frame.quality;
      
      // 根据时间点调整分数
      if (frame.timePoint !== undefined) {
        // 优先选择中间时间点的帧
        const timeScore = 1 - Math.abs(frame.timePoint - 2) / 4; // 假设视频时长约4秒
        score = score * 0.7 + timeScore * 0.3;
      }
      
      if (score > bestScore) {
        bestScore = score;
        bestFrame = frame;
      }
    });
    
    console.log('选择最佳帧:', bestFrame);
    return bestFrame;
  },

  // 分析视频帧
  analyzeVideoFrame(userID, frame, originalVideoPath) {
    return new Promise((resolve, reject) => {
      console.log('分析视频帧，质量:', frame.quality);
      
      // 使用帧数据进行AI分析
      this.sendAnalysisRequest(userID, frame.data, 'image', originalVideoPath).then(response => {
        if (response.success) {
          const analysisData = response.data;
          
          // 创建分析结果对象
          const analysisResult = {
            action_name: analysisData.action_name || '运动动作',
            overall_score: analysisData.overall_score || 0,
            score_level: analysisData.score_level || '一般',
            analysis_result: analysisData.analysis_result || '',
            posture_analysis: analysisData.posture_analysis || [],
            movement_tips: analysisData.movement_tips || [],
            safety_warnings: analysisData.safety_warnings || [],
            exercise_plan: analysisData.exercise_plan || {},
            mediaType: 'video',
            media_path: originalVideoPath,
            frame_quality: frame.quality,
            timeStr: this.formatTime(Date.now()),
            timestamp: Date.now(),
            fromAPI: true
          };
          
          resolve(analysisResult);
        } else {
          reject(new Error(response.message || 'AI分析失败'));
        }
      }).catch(reject);
    });
  },

  // 将图片转换为Base64（函数已在上面定义，删除重复）

  // 发送分析请求
  sendAnalysisRequest(userID, mediaData, mediaType, originalPath) {
    console.log('发送分析请求，媒体类型:', mediaType);
    console.log('媒体数据长度:', mediaData ? mediaData.length : 0);
    
    const requestData = {
      user_id: userID,
      analysis_type: '运动姿势分析'
    };

    // 根据媒体类型设置不同的字段，并确保格式正确
    if (mediaType === 'image') {
      // 图片数据：添加data URL前缀
      if (!mediaData.startsWith('data:image/')) {
        requestData.image_data = 'data:image/jpeg;base64,' + mediaData;
      } else {
        requestData.image_data = mediaData;
      }
      console.log('设置图片数据字段');
    } else {
      // 视频数据：添加data URL前缀
      if (!mediaData.startsWith('data:video/')) {
        requestData.video_data = 'data:video/mp4;base64,' + mediaData;
      } else {
        requestData.video_data = mediaData;
      }
      console.log('设置视频数据字段');
    }

    wx.request({
      url: api.baseURL + '/api/v1/ai/analyze-video',
      method: 'POST',
      data: requestData,
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        console.log('AI分析响应:', res.data);
        this.setData({
          isAnalyzing: false
        });

        if (res.data.success) {
          const analysisData = res.data.data;
          console.log('分析数据:', analysisData);
          
          // 创建分析结果对象，包含完整的分析数据
          const analysisResult = {
            action_name: analysisData.action_name || '运动动作',
            overall_score: analysisData.overall_score || 0,
            score_level: analysisData.score_level || '一般',
            analysis_result: analysisData.analysis_result || '',
            posture_analysis: analysisData.posture_analysis || [],
            movement_tips: analysisData.movement_tips || [],
            safety_warnings: analysisData.safety_warnings || [],
            exercise_plan: analysisData.exercise_plan || {},
            mediaType: mediaType,
            media_path: originalPath,
            timeStr: this.formatTime(Date.now()),
            timestamp: Date.now(),
            fromAPI: true
          };
          
          console.log('创建的分析结果:', analysisResult);

          this.setData({
            analysisResult: analysisResult
          });

          // 记录运动分析
          usageStatsManager.recordExerciseAnalysis();

          // 注意：后端已经自动保存了分析记录，不需要重复保存
          // this.saveActionRecord(analysisResult);

          wx.showToast({
            title: '分析完成',
            icon: 'success'
          });

          // 跳转到结果页面
          setTimeout(() => {
            const resultUrl = `/pages/tools-result/tools-result?result=${encodeURIComponent(JSON.stringify(analysisResult))}`;
            console.log('跳转到结果页面:', resultUrl);
            wx.navigateTo({
              url: resultUrl,
              success: () => {
                console.log('页面跳转成功');
              },
              fail: (error) => {
                console.error('页面跳转失败:', error);
                // 如果跳转失败，显示结果在当前页面
                this.setData({
                  analysisResult: analysisResult
                });
              }
            });
            // 清理分析结果，避免返回时显示
            this.setData({
              analysisResult: null
            });
          }, 1000);
        } else {
          // AI分析失败，显示错误信息
          wx.showModal({
            title: '分析失败',
            content: res.data.message || 'AI分析服务暂时不可用，请稍后重试',
            showCancel: false,
            confirmText: '确定'
          });
        }
      },
      fail: (error) => {
        this.setData({
          isAnalyzing: false
        });
        
        console.error('AI分析请求失败:', error);
        wx.showModal({
          title: '分析失败',
          content: '网络连接失败，请检查网络后重试',
          showCancel: false,
          confirmText: '确定'
        });
      }
    });
  },

  // 将视频转换为Base64
  convertVideoToBase64(videoPath) {
    return new Promise((resolve, reject) => {
      console.log('开始转换视频为Base64:', videoPath);
      
      wx.getFileSystemManager().readFile({
        filePath: videoPath,
        encoding: 'base64',
        success: (res) => {
          console.log('视频转换成功，数据长度:', res.data.length);
          // 检查base64数据是否有效
          if (res.data && res.data.length > 0) {
          resolve(res.data);
          } else {
            reject(new Error('视频数据为空'));
          }
        },
        fail: (error) => {
          console.error('视频转换失败:', error);
          reject(error);
        }
      });
    });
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

  // 调用视频分析API
  callVideoAnalysisAPI(videoData) {
    const userID = wx.getStorageSync('userID') || 'default_user';
    
    // 显示分析中状态
    this.setData({
      isAnalyzing: true,
      analyzingText: '正在分析运动视频...'
    });
    
    api.aiAPI.analyzeVideo(userID, videoData, '', '运动姿势分析', '运动视频分析').then(response => {
      if (response.success) {
        const data = response.data;
        
        // 添加分析时间
        data.analysis_time = new Date().toISOString();
        
        // 保存到全局数据
        app.globalData.exerciseAnalysisResult = data;
        
        // 跳转到结果页面
        wx.navigateTo({
          url: '/pages/tools-result/tools-result'
        });

        // 记录运动分析
        usageStatsManager.recordExerciseAnalysis()

        // 添加到聊天记录
        app.addChatMessage({
          type: 'video',
          content: this.data.videoPath,
          sender: 'user',
          timestamp: Date.now()
        });

        app.addChatMessage({
          type: 'text',
          content: `运动分析结果：${data.analysis_result}`,
          sender: 'ai',
          timestamp: Date.now()
        });
      } else {
        throw new Error(response.message || '分析失败');
      }
    }).catch(error => {
      console.error('视频分析失败:', error);
      wx.showModal({
        title: '分析失败',
        content: error.message || 'AI分析服务暂时不可用，请稍后重试',
        showCancel: false,
        confirmText: '确定'
      });
    }).finally(() => {
      this.setData({
        isAnalyzing: false,
        analyzingText: ''
      });
    });
  },

  // 调用图片分析API
  callImageAnalysisAPI(imageData) {
    const userID = wx.getStorageSync('userID') || 'default_user';
    
    // 显示分析中状态
    this.setData({
      isAnalyzing: true,
      analyzingText: '正在分析运动图片...'
    });
    
    api.aiAPI.analyzeVideo(userID, '', '', '运动姿势分析', '运动图片分析', imageData).then(response => {
      if (response.success) {
        const data = response.data;
        
        // 添加分析时间
        data.analysis_time = new Date().toISOString();
        
        // 保存到全局数据
        app.globalData.exerciseAnalysisResult = data;
        
        // 跳转到结果页面
        wx.navigateTo({
          url: '/pages/tools-result/tools-result'
        });

        // 记录运动分析
        usageStatsManager.recordExerciseAnalysis()

        // 添加到聊天记录
        app.addChatMessage({
          type: 'image',
          content: this.data.imagePath,
          sender: 'user',
          timestamp: Date.now()
        });

        app.addChatMessage({
          type: 'text',
          content: `运动分析结果：${data.analysis_result}`,
          sender: 'ai',
          timestamp: Date.now()
        });
      } else {
        throw new Error(response.message || '分析失败');
      }
    }).catch(error => {
      console.error('图片分析失败:', error);
      wx.showModal({
        title: '分析失败',
        content: error.message || 'AI分析服务暂时不可用，请稍后重试',
        showCancel: false,
        confirmText: '确定'
      });
    }).finally(() => {
      this.setData({
        isAnalyzing: false,
        analyzingText: ''
      });
    });
  },











  // 相机错误处理
  onCameraError(error) {
    console.error('相机错误:', error)
    wx.showToast({
      title: '相机启动失败',
      icon: 'none'
    })
  },

  // 从悬浮AI打开聊天
  showChatFromFloating() {
    this.setData({
      chatVisible: true,
      floatingAIVisible: false
    })
  },

  // 在聊天中查看详细建议
  viewInChat() {
    // 跳转到结果页面查看详细信息
    if (this.data.analysisResult) {
      wx.navigateTo({
        url: `/pages/tools-result/tools-result?result=${encodeURIComponent(JSON.stringify(this.data.analysisResult))}`
      });
    }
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
    this.setData({
      stickyMode: e.detail.sticky
    })
  },

  // 保存动作记录
  saveActionRecord(analysisData) {
    try {
      const record = {
        id: Date.now().toString(),
        actionName: analysisData.action_name || '运动动作',
        score: analysisData.overall_score || 85,
        mediaType: this.data.videoPath ? 'video' : 'image',
        mediaPath: this.data.videoPath || this.data.imagePath,
        analysisResult: analysisData.analysis_result,
        timeStr: this.formatTime(Date.now()),
        timestamp: Date.now()
      };

      // 保存到后端API（会先写数据库，再写Redis缓存）
      this.saveToBackend(record, analysisData);
      
      console.log('动作记录已保存:', record);
    } catch (error) {
      console.error('保存动作记录失败:', error);
    }
  },

  // 保存到后端API
  saveToBackend(record, analysisData) {
    try {
      const userID = wx.getStorageSync('userID') || 'default_user';
      const requestData = {
        user_id: userID,
        type: 'video', // 运动分析类型
        request_data: JSON.stringify({
          mediaType: record.mediaType,
          mediaPath: record.mediaPath,
          actionName: record.actionName,
          timestamp: record.timestamp
        }),
        response_data: JSON.stringify(analysisData),
        status: 'completed'
      };

      wx.request({
        url: api.baseURL + '/api/v1/analysis/save',
        method: 'POST',
        data: requestData,
        header: {
          'Content-Type': 'application/json'
        },
        success: (res) => {
          if (res.data.success) {
            console.log('运动分析记录已保存到数据库和Redis缓存');
            // 更新使用统计
            usageStatsManager.recordExerciseAnalysis();
            // 重新加载记录列表
            this.loadActionRecords();
          } else {
            console.error('保存到后端失败:', res.data.message);
            wx.showToast({
              title: '保存失败',
              icon: 'none'
            });
          }
        },
        fail: (error) => {
          console.error('保存到后端请求失败:', error);
          wx.showToast({
            title: '保存失败',
            icon: 'none'
          });
        }
      });
    } catch (error) {
      console.error('保存到后端异常:', error);
      wx.showToast({
        title: '保存失败',
        icon: 'none'
      });
    }
  },



  // 查看动作详情
  viewActionDetail(e) {
    const recordId = e.currentTarget.dataset.id;
    const record = this.data.actionRecords.find(r => r.id === recordId);
    
    if (record) {
      // 如果有完整的分析数据，直接使用
      let resultData;
      if (record.fullAnalysisData) {
        resultData = {
          ...record.fullAnalysisData,
          analysis_time: new Date(record.timestamp).toISOString(),
          media_type: record.mediaType,
          media_path: record.mediaPath
        };
      } else {
        // 否则使用基本数据
        resultData = {
          action_name: record.actionName,
          overall_score: record.score,
          score_level: record.score >= 90 ? '优秀' : record.score >= 80 ? '良好' : record.score >= 70 ? '一般' : '需要改进',
          analysis_result: record.analysisResult,
          analysis_time: new Date(record.timestamp).toISOString(),
          media_type: record.mediaType,
          media_path: record.mediaPath
        };
      }
      
      app.globalData.exerciseAnalysisResult = resultData;
      
      wx.navigateTo({
        url: '/pages/tools-result/tools-result'
      });
    }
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

  // 获取动作图标
  getActionIcon(actionName) {
    const actionIcons = {
      '深蹲': '🏋️',
      '俯卧撑': '💪',
      '仰卧起坐': '🔄',
      '平板支撑': '🛡️',
      '跑步': '🏃',
      '跳跃': '🦘',
      '拉伸': '🧘',
      '举重': '🏋️‍♂️',
      '瑜伽': '🧘‍♀️',
      '游泳': '🏊',
      '骑行': '🚴',
      '健身': '💪'
    };
    
    for (const [key, icon] of Object.entries(actionIcons)) {
      if (actionName.includes(key)) {
        return icon;
      }
    }
    return '🏃'; // 默认图标
  },

  // 查看搜索过的动作记录
  viewSearchedAction(e) {
    const action = e.currentTarget.dataset.action;
    
    wx.showModal({
      title: `${action.name}运动记录`,
      content: `搜索次数：${action.searchCount}次\n最近搜索：${action.timeStr}\n\n您经常练习这个动作，继续保持！`,
      showCancel: false,
      confirmText: '知道了'
    });
  },

  // 保存搜索过的动作记录（已废弃，现在从后端数据自动生成）
  saveSearchedAction(actionName) {
    // 不再需要手动保存，现在从后端记录自动生成统计
    console.log('搜索过的动作记录已废弃，现在从后端数据自动生成');
  },

  // 删除动作记录
  deleteActionRecord(e) {
    const recordId = e.currentTarget.dataset.id;
    
    wx.showModal({
      title: '确认删除',
      content: '确定要删除这条运动记录吗？删除后无法恢复。',
      success: (res) => {
        if (res.confirm) {
          this.performDeleteRecord(recordId);
        }
      }
    });
  },

  // 执行删除记录
  performDeleteRecord(recordId) {
    wx.request({
      url: api.baseURL + '/api/v1/analysis/records/' + recordId,
      method: 'DELETE',
      success: (res) => {
        if (res.data.success) {
          wx.showToast({
            title: '删除成功',
            icon: 'success'
          });
          // 重新从后端加载记录列表，不从本地缓存读取
          this.loadFromBackend();
        } else {
          wx.showToast({
            title: '删除失败',
            icon: 'none'
          });
        }
      },
      fail: (error) => {
        console.error('删除记录失败:', error);
        wx.showToast({
          title: '删除失败',
          icon: 'none'
        });
      }
    });
  },

  // 清除所有记录
  clearAllRecords() {
    const userID = wx.getStorageSync('userID') || 'default_user';
    
    wx.showModal({
      title: '确认清除',
      content: '确定要清除所有运动记录吗？此操作不可恢复。',
      success: (res) => {
        if (res.confirm) {
          this.performClearAllRecords(userID);
        }
      }
    });
  },

  // 执行清除所有记录
  performClearAllRecords(userID) {
    wx.request({
      url: api.baseURL + '/api/v1/analysis/records',
      method: 'DELETE',
      data: {
        user_id: userID
      },
      success: (res) => {
        if (res.data.success) {
          wx.showToast({
            title: '清除成功',
            icon: 'success'
          });
          // 清空本地记录
          this.setData({
            actionRecords: []
          });
          this.updateDisplayedRecords();
        } else {
          wx.showToast({
            title: '清除失败',
            icon: 'none'
          });
        }
      },
      fail: (error) => {
        console.error('清除记录失败:', error);
        wx.showToast({
          title: '清除失败',
          icon: 'none'
        });
      }
    });
  }
}) 