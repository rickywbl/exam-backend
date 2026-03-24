package handler

import (
	"exam-backend/internal/model"
	"exam-backend/internal/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetQuestions 获取题目列表
func GetQuestions(c *gin.Context) {
	moduleID := c.Query("module_id")
	knowledgeID := c.Query("knowledge_id")
	difficulty := c.Query("difficulty")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	query := repository.DB.Model(&model.Question{}).Where("status = ?", 1)

	if moduleID != "" {
		query = query.Where("module_id = ?", moduleID)
	}
	if knowledgeID != "" {
		query = query.Where("knowledge_id = ?", knowledgeID)
	}
	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}

	var total int64
	query.Count(&total)

	var questions []model.Question
	query.Offset(offset).Limit(limit).Find(&questions)

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"questions": questions,
	})
}

// GetQuestion 获取单题详情
func GetQuestion(c *gin.Context) {
	id := c.Param("id")

	var question model.Question
	if err := repository.DB.First(&question, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
		return
	}

	// 增加浏览次数
	repository.DB.Model(&question).UpdateColumn("view_count", question.ViewCount+1)

	c.JSON(http.StatusOK, question)
}

// SubmitAnswer 提交答案
func SubmitAnswer(c *gin.Context) {
	userIDInterface, _ := c.Get("user_id")
	userID, ok := userIDInterface.(int64)
	if !ok {
		userID = 0 // 或者返回错误
	}

	var req struct {
		QuestionID int64  `json:"question_id" binding:"required"`
		Answer     string `json:"answer" binding:"required"`
		TimeSpent  int    `json:"time_spent"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取题目
	var question model.Question
	if err := repository.DB.First(&question, req.QuestionID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
		return
	}

	// 判断是否正确
	isCorrect := question.Answer == req.Answer

	// 记录答题
	// TODO: 保存到 practice_questions 表

	// 如果错误，加入错题本
	if !isCorrect {
		var wrongQuestion model.WrongQuestion
		err := repository.DB.Where("user_id = ? AND question_id = ?", userID, req.QuestionID).First(&wrongQuestion).Error
		if err != nil {
			// 新错题
			wrongQuestion = model.WrongQuestion{
				UserID:      userID,
				QuestionID:  req.QuestionID,
				WrongCount:  1,
				Status:      "pending",
			}
			repository.DB.Create(&wrongQuestion)
		} else {
			// 已存在，增加错误次数
			repository.DB.Model(&wrongQuestion).Updates(map[string]interface{}{
				"wrong_count": wrongQuestion.WrongCount + 1,
			})
		}
	}

	// 更新题目答题统计
	repository.DB.Model(&question).Updates(map[string]interface{}{
		"answer_count": question.AnswerCount + 1,
	})

	c.JSON(http.StatusOK, gin.H{
		"is_correct": isCorrect,
		"correct_answer": question.Answer,
		"analysis": question.Analysis,
	})
}

// AdminGetQuestions 管理后台 - 获取题目列表
func AdminGetQuestions(c *gin.Context) {
	moduleID := c.Query("module_id")
	status := c.Query("status")
	keyword := c.Query("keyword")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	query := repository.DB.Model(&model.Question{})

	if moduleID != "" {
		query = query.Where("module_id = ?", moduleID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if keyword != "" {
		query = query.Where("content LIKE ?", "%"+keyword+"%")
	}

	var total int64
	query.Count(&total)

	var questions []model.Question
	query.Offset(offset).Limit(limit).Find(&questions)

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"questions": questions,
	})
}

// AdminCreateQuestion 管理后台 - 创建题目
func AdminCreateQuestion(c *gin.Context) {
	type Option struct {
		Key  string `json:"key"`
		Text string `json:"text"`
	}
	
	var req struct {
		ModuleID     int64    `json:"module_id" binding:"required"`
		KnowledgeID  *int64   `json:"knowledge_id"`
		Type         int      `json:"type" binding:"required"`
		Content      string   `json:"content" binding:"required"`
		ContentType  string   `json:"content_type"`
		Options      string   `json:"options" binding:"required"`
		Answer       string   `json:"answer" binding:"required"`
		Analysis     string   `json:"analysis"`
		Difficulty   int      `json:"difficulty"`
		SourceYear   *int     `json:"source_year"`
		SourceRegion string   `json:"source_region"`
		Tags         string   `json:"tags"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用 GORM 的 Create 方法，让 GORM 处理 JSON 序列化
	// 使用原生 SQL 插入，避免 GORM 的 JSON 序列化问题
	var question model.Question
	err := repository.DB.Exec(
		`INSERT INTO questions (module_id, knowledge_id, type, content, content_type, options, answer, analysis, difficulty, source_year, source_region, tags, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7, $8, $9, $10, $11, $12, $13, NOW(), NOW()) RETURNING *`,
		req.ModuleID, req.KnowledgeID, req.Type, req.Content, req.ContentType,
		req.Options, req.Answer, req.Analysis, req.Difficulty, req.SourceYear, req.SourceRegion, req.Tags, 1,
	).Scan(&question).Error
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败：" + err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, question)
}

// AdminUpdateQuestion 管理后台 - 更新题目
func AdminUpdateQuestion(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		ModuleID     int64   `json:"module_id"`
		KnowledgeID  *int64  `json:"knowledge_id"`
		Content      string  `json:"content"`
		Options      string  `json:"options"`
		Answer       string  `json:"answer"`
		Analysis     string  `json:"analysis"`
		Difficulty   int     `json:"difficulty"`
		Status       int     `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := make(map[string]interface{})
	if req.ModuleID > 0 {
		updates["module_id"] = req.ModuleID
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Options != "" {
		updates["options"] = req.Options
	}
	if req.Answer != "" {
		updates["answer"] = req.Answer
	}
	if req.Analysis != "" {
		updates["analysis"] = req.Analysis
	}
	if req.Difficulty > 0 {
		updates["difficulty"] = req.Difficulty
	}
	if req.Status > 0 {
		updates["status"] = req.Status
	}

	if err := repository.DB.Model(&model.Question{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// AdminDeleteQuestion 管理后台 - 删除题目
func AdminDeleteQuestion(c *gin.Context) {
	id := c.Param("id")

	if err := repository.DB.Delete(&model.Question{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
