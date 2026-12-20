package router

import (
	"afl-plataforma-mobile-api/docs"
	"afl-plataforma-mobile-api/internal/config"
	"afl-plataforma-mobile-api/internal/handler"
	"afl-plataforma-mobile-api/internal/middleware"
	"afl-plataforma-mobile-api/internal/repository"
	"afl-plataforma-mobile-api/internal/utils"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func New(cfg *config.Config, db *gorm.DB) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiresIn)
	userRepo := repository.NewUserRepository(db)
	erbRepo := repository.NewERBRepository(db)
	profileRepo := repository.NewProfileRepository(db)

	authHandler := handler.NewAuthHandler(userRepo, jwtManager)
	userHandler := handler.NewUserHandler(userRepo)
	erbHandler := handler.NewERBHandler(erbRepo)
	profileHandler := handler.NewProfileHandler(profileRepo)
	authMiddleware := middleware.Auth(jwtManager)
	adminMiddleware := middleware.RequireAdmin(userRepo)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Swagger
	docs.SwaggerInfo.Host = "localhost:" + cfg.AppPort
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/signup", authHandler.Signup)
			auth.POST("/login", authHandler.Login)
		}

		users := api.Group("/users")
		users.Use(authMiddleware)
		{
			users.GET("", userHandler.List)
			users.GET("/me", userHandler.Me)
			users.PUT("/me", userHandler.UpdateMe)
			users.PUT("/me/password", userHandler.ChangePassword)
			users.PUT("/:id/approve", adminMiddleware, userHandler.Approve)
			users.PUT("/:id/reject", adminMiddleware, userHandler.Reject)
			users.PUT("/:id/role", adminMiddleware, userHandler.SetRole)
		}

		erbs := api.Group("/erbs")
		erbs.Use(authMiddleware)
		{
			erbs.POST("", erbHandler.Create)
			erbs.GET("", erbHandler.List)
			erbs.GET("/:id", erbHandler.Get)
			erbs.PUT("/:id", erbHandler.Update)
			erbs.DELETE("/:id", erbHandler.Delete)
		}

		profiles := api.Group("/profiles")
		profiles.Use(authMiddleware)
		{
			profiles.POST("/me", profileHandler.Create)
			profiles.GET("/me", profileHandler.Get)
			profiles.PUT("/me", profileHandler.Update)
			profiles.DELETE("/me", profileHandler.Delete)
		}
	}

	return r
}
