package handlers

import (
	"net/http"

	"myai-backend/models"
	"myai-backend/services"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *services.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	OpenID   string `json:"open_id" binding:"required"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   string `json:"gender"`
	Age      int    `json:"age"`
	Height   string `json:"height"`
	Weight   string `json:"weight"`
}

// RegisterResponse 注册响应
type RegisterResponse struct {
	UserID   string `json:"user_id"`
	OpenID   string `json:"open_id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   string `json:"gender"`
	Age      int    `json:"age"`
	Height   string `json:"height"`
	Weight   string `json:"weight"`
}

// Register 用户注册
func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 检查用户是否已存在
	existingUser, err := h.userService.GetUserByOpenID(req.OpenID)
	if err == nil && existingUser != nil {
		// 用户已存在，返回用户信息
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "用户已存在",
			"data": RegisterResponse{
				UserID:   existingUser.ID,
				OpenID:   existingUser.OpenID,
				Nickname: existingUser.Nickname,
				Avatar:   existingUser.Avatar,
				Gender:   existingUser.Gender,
				Age:      existingUser.Age,
				Height:   existingUser.Height,
				Weight:   existingUser.Weight,
			},
		})
		return
	}

	// 创建新用户
	user := &models.User{
		OpenID:   req.OpenID,
		Nickname: req.Nickname,
		Avatar:   req.Avatar,
		Gender:   req.Gender,
		Age:      req.Age,
		Height:   req.Height,
		Weight:   req.Weight,
	}

	if err := h.userService.CreateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "创建用户失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "用户注册成功",
		"data": RegisterResponse{
			UserID:   user.ID,
			OpenID:   user.OpenID,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Gender:   user.Gender,
			Age:      user.Age,
			Height:   user.Height,
			Weight:   user.Weight,
		},
	})
}

// GetUserRequest 获取用户请求
type GetUserRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// GetUser 获取用户信息
func (h *UserHandler) GetUser(c *gin.Context) {
	var req GetUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	user, err := h.userService.GetUserByID(req.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取用户信息成功",
		"data": RegisterResponse{
			UserID:   user.ID,
			OpenID:   user.OpenID,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Gender:   user.Gender,
			Age:      user.Age,
			Height:   user.Height,
			Weight:   user.Weight,
		},
	})
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	UserID   string `json:"user_id" binding:"required"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   string `json:"gender"`
	Age      int    `json:"age"`
	Height   string `json:"height"`
	Weight   string `json:"weight"`
}

// UpdateUser 更新用户信息
func (h *UserHandler) UpdateUser(c *gin.Context) {
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	user, err := h.userService.GetUserByID(req.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "用户不存在",
		})
		return
	}

	// 更新用户信息
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Gender != "" {
		user.Gender = req.Gender
	}
	if req.Age > 0 {
		user.Age = req.Age
	}
	if req.Height != "" {
		user.Height = req.Height
	}
	if req.Weight != "" {
		user.Weight = req.Weight
	}

	if err := h.userService.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "更新用户失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "更新用户信息成功",
		"data": RegisterResponse{
			UserID:   user.ID,
			OpenID:   user.OpenID,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Gender:   user.Gender,
			Age:      user.Age,
			Height:   user.Height,
			Weight:   user.Weight,
		},
	})
}

// UpdateNicknameRequest 更新昵称请求
type UpdateNicknameRequest struct {
	UserID   string `json:"user_id" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
}

// UpdateNickname 更新用户昵称
func (h *UserHandler) UpdateNickname(c *gin.Context) {
	var req UpdateNicknameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	user, err := h.userService.GetUserByID(req.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "用户不存在",
		})
		return
	}

	// 更新用户昵称
	user.Nickname = req.Nickname

	if err := h.userService.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "更新昵称失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "昵称更新成功",
		"data": gin.H{
			"user_id":  user.ID,
			"nickname": user.Nickname,
		},
	})
}
