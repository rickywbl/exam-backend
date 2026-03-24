package handler

import (
	"exam-backend/internal/model"
	"exam-backend/internal/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// AdminGetUsers 管理后台 - 获取用户列表
func AdminGetUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")

	offset := (page - 1) * pageSize

	query := repository.DB.Model(&model.User{})
	if keyword != "" {
		query = query.Where("phone LIKE ? OR nickname LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	var total int64
	query.Count(&total)

	var users []model.User
	query.Offset(offset).Limit(pageSize).Order("id DESC").Find(&users)

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"page":  page,
		"users": users,
	})
}

// AdminGetUser 管理后台 - 获取用户详情
func AdminGetUser(c *gin.Context) {
	id := c.Param("id")

	var user model.User
	if err := repository.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// AdminCreateUser 管理后台 - 创建用户
func AdminCreateUser(c *gin.Context) {
	var req struct {
		Phone      string `json:"phone" binding:"required"`
		Password   string `json:"password" binding:"required"`
		Nickname   string `json:"nickname"`
		AvatarURL  string `json:"avatar_url"`
		ExamType   string `json:"exam_type"`
		ExamProvince string `json:"exam_province"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查手机号是否已存在
	var existingUser model.User
	if err := repository.DB.Where("phone = ?", req.Phone).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "手机号已注册"})
		return
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
		return
	}

	user := model.User{
		Phone:        req.Phone,
		PasswordHash: string(hashedPassword),
		Nickname:     req.Nickname,
		AvatarURL:    req.AvatarURL,
		ExamType:     req.ExamType,
		ExamProvince: req.ExamProvince,
		Status:       1,
	}

	if err := repository.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":      user.ID,
		"message": "创建成功",
	})
}

// AdminUpdateUser 管理后台 - 更新用户
func AdminUpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Nickname     string `json:"nickname"`
		AvatarURL    string `json:"avatar_url"`
		ExamType     string `json:"exam_type"`
		ExamProvince string `json:"exam_province"`
		Status       int    `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := map[string]interface{}{
		"nickname":      req.Nickname,
		"avatar_url":    req.AvatarURL,
		"exam_type":     req.ExamType,
		"exam_province": req.ExamProvince,
		"status":        req.Status,
	}

	if err := repository.DB.Model(&model.User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "更新成功",
	})
}

// AdminDeleteUser 管理后台 - 删除用户
func AdminDeleteUser(c *gin.Context) {
	id := c.Param("id")

	if err := repository.DB.Delete(&model.User{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除成功",
	})
}

// AdminGetOverview 管理后台 - 获取统计概览
func AdminGetOverview(c *gin.Context) {
	var userCount int64
	repository.DB.Model(&model.User{}).Count(&userCount)

	var questionCount int64
	repository.DB.Model(&model.Question{}).Where("status = ?", 1).Count(&questionCount)

	var practiceCount int64
	repository.DB.Model(&model.Practice{}).Count(&practiceCount)

	c.JSON(http.StatusOK, gin.H{
		"user_count":    userCount,
		"question_count": questionCount,
		"practice_count": practiceCount,
	})
}
