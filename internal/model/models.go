package model

import (
	"time"
)

// User 用户表
type User struct {
	ID             int64      `json:"id" gorm:"primaryKey;column:id"`
	OpenID         string     `json:"openid" gorm:"column:openid;uniqueIndex"`
	UnionID        string     `json:"unionid" gorm:"column:unionid;uniqueIndex"`
	Phone          string     `json:"phone" gorm:"column:phone"`
	PasswordHash   string     `json:"-" gorm:"column:password_hash;type:varchar(255)"`
	Nickname       string     `json:"nickname" gorm:"column:nickname"`
	AvatarURL      string     `json:"avatar_url" gorm:"column:avatar_url"`
	Gender         int        `json:"gender" gorm:"column:gender"`
	ExamType       string     `json:"exam_type" gorm:"column:exam_type"`
	ExamProvince   string     `json:"exam_province" gorm:"column:exam_province"`
	TargetPosition string     `json:"target_position" gorm:"column:target_position"`
	RegistrationDate *time.Time `json:"registration_date" gorm:"column:registration_date"`
	ExamDate       *time.Time `json:"exam_date" gorm:"column:exam_date"`
	Level          int        `json:"level" gorm:"column:level"`
	Points         int64      `json:"points" gorm:"column:points"`
	VIPType        int        `json:"vip_type" gorm:"column:vip_type"`
	VIPExpireAt    *time.Time `json:"vip_expire_at" gorm:"column:vip_expire_at"`
	Status         int        `json:"status" gorm:"column:status"`
	LastLoginAt    *time.Time `json:"last_login_at" gorm:"column:last_login_at"`
	LastLoginIP    string     `json:"last_login_ip" gorm:"column:last_login_ip"`
	CreatedAt      time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt      time.Time  `json:"updated_at" gorm:"column:updated_at"`
}

// Module 模块表
type Module struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Code        string    `json:"code" gorm:"unique"`
	Description string    `json:"description"`
	Icon        string    `json:"icon"`
	SortOrder   int       `json:"sort_order"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// KnowledgePoint 知识点表
type KnowledgePoint struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	ModuleID    int64     `json:"module_id"`
	ParentID    *int64    `json:"parent_id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Level       int       `json:"level"`
	Path        string    `json:"path"`
	Description string    `json:"description"`
	SortOrder   int       `json:"sort_order"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// Question 题目表
type Question struct {
	ID             int64      `json:"id" gorm:"primaryKey"`
	UUID           string     `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	ModuleID       int64      `json:"module_id"`
	KnowledgeID    *int64     `json:"knowledge_id"`
	Type           int        `json:"type"`
	Content        string     `json:"content"`
	ContentType    string     `json:"content_type"`
	MaterialID     *int64     `json:"material_id"`
	Options        string     `json:"options" gorm:"type:jsonb"`
	Answer         string     `json:"answer"`
	Analysis       string     `json:"analysis"`
	AnalysisVideo  string     `json:"analysis_video"`
	Difficulty     int        `json:"difficulty"`
	SourceYear     *int       `json:"source_year"`
	SourceRegion   string     `json:"source_region"`
	SourceExam     string     `json:"source_exam"`
	Tags           string     `json:"tags" gorm:"type:jsonb"`
	ViewCount      int64      `json:"view_count"`
	AnswerCount    int64      `json:"answer_count"`
	CorrectRate    float64    `json:"correct_rate"`
	Status         int        `json:"status"`
	CreatedBy      *int64     `json:"created_by"`
	ReviewedBy     *int64     `json:"reviewed_by"`
	ReviewedAt     *time.Time `json:"reviewed_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// Practice 练习记录表
type Practice struct {
	ID            int64      `json:"id" gorm:"primaryKey"`
	UserID        int64      `json:"user_id"`
	Type          string     `json:"type"`
	ModuleID      *int64     `json:"module_id"`
	KnowledgeID   *int64     `json:"knowledge_id"`
	QuestionCount int        `json:"question_count"`
	CorrectCount  int        `json:"correct_count"`
	Score         float64    `json:"score"`
	TimeSpent     int        `json:"time_spent"`
	StartTime     time.Time  `json:"start_time"`
	EndTime       *time.Time `json:"end_time"`
	Status        int        `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
}

// WrongQuestion 错题表
type WrongQuestion struct {
	ID           int64      `json:"id" gorm:"primaryKey"`
	UserID       int64      `json:"user_id"`
	QuestionID   int64      `json:"question_id"`
	WrongCount   int        `json:"wrong_count"`
	LastWrongAt  *time.Time `json:"last_wrong_at"`
	LastReviewAt *time.Time `json:"last_review_at"`
	Status       string     `json:"status"`
	Note         string     `json:"note"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Idiom 成语表
type Idiom struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	Word        string    `json:"word"`
	Pinyin      string    `json:"pinyin"`
	Explanation string    `json:"explanation"`
	Source      string    `json:"source"`
	Example     string    `json:"example"`
	Synonyms    string    `json:"synonyms" gorm:"type:jsonb"`
	Antonyms    string    `json:"antonyms" gorm:"type:jsonb"`
	Frequency   int       `json:"frequency"`
	Difficulty  int       `json:"difficulty"`
	Tags        string    `json:"tags" gorm:"type:jsonb"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// CurrentEvent 时政表
type CurrentEvent struct {
	ID          int64      `json:"id" gorm:"primaryKey"`
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Summary     string     `json:"summary"`
	EventDate   *time.Time `json:"event_date"`
	PublishDate *time.Time `json:"publish_date"`
	Category    string     `json:"category"`
	Importance  int        `json:"importance"`
	Source      string     `json:"source"`
	SourceURL   string     `json:"source_url"`
	Tags        string     `json:"tags" gorm:"type:jsonb"`
	ViewCount   int64      `json:"view_count"`
	Status      int        `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Admin 管理员表
type Admin struct {
	ID           int64      `json:"id" gorm:"primaryKey;column:id"`
	Username     string     `json:"username" gorm:"column:username;unique"`
	PasswordHash string     `json:"-" gorm:"column:password_hash"`
	Nickname     string     `json:"nickname" gorm:"column:nickname"`
	Avatar       string     `json:"avatar" gorm:"column:avatar"`
	RoleID       *int64     `json:"role_id" gorm:"column:role_id"`
	LastLoginAt  *time.Time `json:"last_login_at" gorm:"column:last_login_at"`
	LastLoginIP  string     `json:"last_login_ip" gorm:"column:last_login_ip"`
	Status       int        `json:"status" gorm:"column:status"`
	CreatedAt    time.Time  `json:"created_at" gorm:"column:created_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

func (Module) TableName() string {
	return "modules"
}

func (KnowledgePoint) TableName() string {
	return "knowledge_points"
}

func (Question) TableName() string {
	return "questions"
}

func (Practice) TableName() string {
	return "practices"
}

func (WrongQuestion) TableName() string {
	return "wrong_questions"
}

func (Idiom) TableName() string {
	return "idioms"
}

func (CurrentEvent) TableName() string {
	return "current_events"
}

func (Admin) TableName() string {
	return "admins"
}
