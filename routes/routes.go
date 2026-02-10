package routes

import (
	"github.com/ghasasira/abanonya_back/auth"
	"github.com/ghasasira/abanonya_back/handlers"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB, jwtSecret, appURL string) {
	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db, jwtSecret)
	profileHandler := handlers.NewProfileHandler(db, appURL)
	likeHandler := handlers.NewLikeHandler(db)
	matchHandler := handlers.NewMatchHandler(db)
	chatHandler := handlers.NewChatHandler(db)
	exploreHandler := handlers.NewExploreHandler(db)

	// Public routes
	public := router.Group("/api")
	{
		public.POST("/register", authHandler.Register)
		public.POST("/login", authHandler.Login)
	}

	// Protected routes (require authentication)
	protected := router.Group("/api")
	protected.Use(auth.AuthMiddleware(jwtSecret, db))
	{
		// Auth
		protected.POST("/logout", authHandler.Logout)
		protected.GET("/me", authHandler.Me)

		// Profile
		protected.GET("/profiles/:id", profileHandler.ShowProfile)
		protected.PUT("/profile", profileHandler.UpdateProfile)
		protected.POST("/profile/photos", profileHandler.UploadPhoto)
		protected.DELETE("/profile/photos/:id", profileHandler.DeletePhoto)
		protected.PUT("/profile/photos/reorder", profileHandler.ReorderPhotos)

		// Likes
		protected.POST("/users/:id/like", likeHandler.Like)
		protected.DELETE("/users/:id/like", likeHandler.Unlike)
		protected.POST("/users/:id/pass", likeHandler.Pass)
		protected.GET("/my-likes", likeHandler.MyLikes)
		protected.GET("/who-likes-me", likeHandler.WhoLikesMe)

		// Matches
		protected.GET("/matches", matchHandler.GetMatches)
		protected.GET("/matches/:id", matchHandler.GetMatch)
		protected.DELETE("/matches/:id", matchHandler.Unmatch)

		// Chat
		protected.GET("/conversations", chatHandler.GetConversations)
		protected.GET("/conversations/:id", chatHandler.GetConversation)
		protected.POST("/conversations/:id/messages", chatHandler.SendMessage)
		protected.POST("/conversations/:id/read", chatHandler.MarkAsRead)
		protected.GET("/matches/:id/conversation", chatHandler.GetConversationByMatch)

		// Explore
		protected.GET("/explore", exploreHandler.Explore)
	}

	// Static files for uploaded photos
	router.Static("/uploads", "./uploads")
}
