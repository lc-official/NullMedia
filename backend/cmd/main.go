package main

import (
	"log"

	"next-media/internal/config"
	"next-media/internal/database"
	"next-media/internal/handler"
	"next-media/internal/middleware"
	redisClient "next-media/internal/redis"
	"next-media/internal/repository"
	"next-media/internal/service"

	_ "next-media/docs"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Next Media API
// @version 1.0
// @description 管理平台API文档
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@next-media.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @host localhost:8080
// @BasePath /api
// @schemes http https
func main() {
	godotenv.Load()

	cfg := config.Load()

	if err := database.Connect(cfg.DatabaseURL); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	if err := redisClient.Connect(cfg.RedisURL); err != nil {
		log.Fatalf("Failed to connect to redis: %v", err)
	}
	defer redisClient.Close()

	userRepo := repository.NewUserRepository()
	productRepo := repository.NewProductRepository()
	codeRepo := repository.NewCodeRepository()
	codeUsageRepo := repository.NewCodeUsageRepository(database.DB)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpireHours)
	productService := service.NewProductService(productRepo)
	codeService := service.NewCodeService(codeRepo, productRepo, codeUsageRepo)

	rsaService, err := service.NewRSAService("keys/private.pem", "keys/public.pem")
	if err != nil {
		log.Fatalf("Failed to initialize RSA service: %v", err)
	}

	if err := authService.CreateInitialAdmin("admin", "admin123"); err != nil {
		log.Printf("Warning: Failed to create initial admin: %v", err)
	}

	authHandler := handler.NewAuthHandler(authService)
	productHandler := handler.NewProductHandler(productService)
	codeHandler := handler.NewCodeHandler(codeService)
	securityHandler := handler.NewSecurityHandler(rsaService, codeService)

	r := gin.Default()
	r.Use(middleware.CORS())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.GET("/profile", middleware.AuthMiddleware(authService), authHandler.Profile)
			auth.POST("/update", middleware.AuthMiddleware(authService), authHandler.UpdateUser)
		}

		products := api.Group("/products")
		products.Use(middleware.AuthMiddleware(authService))
		{
			products.GET("", productHandler.GetAll)
			products.POST("", productHandler.Create)
			products.PUT("/:id", productHandler.Update)
			products.DELETE("/:id", productHandler.Delete)
		}

		codes := api.Group("/codes")
		codes.Use(middleware.AuthMiddleware(authService, "/api/codes/usage"))
		{
			codes.GET("", codeHandler.GetAll)
			codes.POST("/generate", codeHandler.Generate)
			codes.PUT("/:id", codeHandler.Update)
			codes.DELETE("/:id", codeHandler.Delete)
			codes.GET("/usage", codeHandler.GetUsageStats)
		}

		security := api.Group("/security")
		{
			security.Use(middleware.RSAMiddleware(rsaService))
			security.GET("/public-key", securityHandler.GetPublicKey)
			security.POST("/verify", securityHandler.Verify)
		}
	}

	log.Printf("Server starting on port %s", cfg.ServerPort)
	log.Printf("Swagger UI: http://localhost:%s/swagger/index.html", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
