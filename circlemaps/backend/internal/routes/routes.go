package routes

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/circlemaps/backend/internal/handlers"
	"github.com/circlemaps/backend/internal/middleware"
)

func Register(router *gin.Engine, handler *handlers.Handler, jwtSecret string) {
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	auth := api.Group("/auth")
	auth.POST("/register", handler.Register)
	auth.POST("/login", handler.Login)

	locations := api.Group("/locations")
	locations.GET("/nearby", handler.NearbyLocations)
	locations.GET("/:id", handler.GetLocation)

	protected := api.Group("")
	protected.Use(middleware.Auth(jwtSecret))
	protected.GET("/profile", handler.GetProfile)
	protected.PUT("/profile", handler.UpdateProfile)
	protected.POST("/preferences", handler.SavePreferences)
	protected.POST("/scan", handler.ScanItem)
	protected.GET("/scans", handler.ListScans)
	protected.POST("/ai/chat", handler.AIChat)
	protected.GET("/ai/chat/history", handler.AIChatHistory)
	protected.DELETE("/ai/chat/history", handler.ClearAIChatHistory)
	protected.GET("/activities", handler.ListActivities)
	protected.POST("/activities", handler.CreateActivity)
	protected.GET("/impact", handler.GetImpact)
	protected.GET("/saved-places", handler.ListSavedPlaces)
	protected.POST("/saved-places/:locationId", handler.SavePlace)
	protected.DELETE("/saved-places/:locationId", handler.DeleteSavedPlace)
	protected.GET("/notifications", handler.ListNotifications)
	protected.PATCH("/notifications/read-all", handler.ReadAllNotifications)
}
