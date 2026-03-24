package main

import (
	"exam-backend/internal/config"
	"exam-backend/internal/handler"
	"exam-backend/internal/middleware"
	"exam-backend/internal/repository"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	if err := repository.InitDB(cfg); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}

	// 初始化 Redis
	if err := repository.InitRedis(cfg); err != nil {
		log.Fatalf("Failed to init Redis: %v", err)
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// 全局中间件
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggerMiddleware())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1 路由
	v1 := r.Group("/api/v1")
	{
		// 用户模块
		auth := v1.Group("/auth")
		{
			auth.POST("/login", handler.Login)
			auth.POST("/register", handler.Register)
			auth.POST("/logout", handler.Logout)
		}

		// 需要认证的路由
		authorized := v1.Group("")
		authorized.Use(middleware.JWTAuthMiddleware())
		{
			// 用户
			authorized.GET("/user/profile", handler.GetUserProfile)
			authorized.PUT("/user/profile", handler.UpdateUserProfile)

			// 题目
			authorized.GET("/questions", handler.GetQuestions)
			authorized.GET("/questions/:id", handler.GetQuestion)
			authorized.POST("/questions/answer", handler.SubmitAnswer)

			// 练习 - TODO: 待实现
			// authorized.POST("/practice/start", handler.StartPractice)
			// authorized.POST("/practice/submit", handler.SubmitPractice)
			// authorized.GET("/practice/history", handler.GetPracticeHistory)

			// 错题本 - TODO: 待实现
			// authorized.GET("/wrong/questions", handler.GetWrongQuestions)
			// authorized.DELETE("/wrong/questions/:id", handler.RemoveWrongQuestion)

			// 工具 - TODO: 待实现
			// authorized.GET("/tools/idioms", handler.GetIdioms)
			// authorized.GET("/tools/events", handler.GetCurrentEvents)
		}

		// 管理后台 API
		admin := v1.Group("/admin")
		admin.Use(middleware.JWTAuthMiddleware())
		// admin.Use(middleware.AdminAuthMiddleware()) // 暂时注释，所有登录用户都可访问管理后台
		{
			// 题目管理
			admin.GET("/questions", handler.AdminGetQuestions)
			admin.POST("/questions", handler.AdminCreateQuestion)
			admin.PUT("/questions/:id", handler.AdminUpdateQuestion)
			admin.DELETE("/questions/:id", handler.AdminDeleteQuestion)

			// 用户管理
			admin.GET("/users", handler.AdminGetUsers)
			admin.GET("/users/:id", handler.AdminGetUser)
			admin.POST("/users", handler.AdminCreateUser)
			admin.PUT("/users/:id", handler.AdminUpdateUser)
			admin.DELETE("/users/:id", handler.AdminDeleteUser)

			// 统计
			admin.GET("/stats/overview", handler.AdminGetOverview)
		}
	}

	// 启动服务器
	addr := ":" + cfg.Server.Port
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
