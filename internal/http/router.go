package http

import (
	_ "go-demo/docs"
	"go-demo/ent"
	"go-demo/internal/http/handlers"
	"go-demo/internal/http/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func AppRouter(client *ent.Client) *gin.Engine {
	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health-check", handlers.HealthCheck)

		authg := v1.Group("/auth")
		{
			authg.POST("/register", handlers.Register(client))
			authg.POST("/login", handlers.Login(client))
			authg.POST("/refresh", handlers.Refresh())
			authg.POST("/me", middleware.AuthRequired(), handlers.Me(client))
		}
	}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return router
}
