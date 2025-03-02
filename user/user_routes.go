package routes

import (
	"auth_center/user/auth"
	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.Engine) {
	userRoutes := router.Group("/users")
	{
		userRoutes.POST("/request-otp", auth.RequestOTP)
		userRoutes.POST("/verify-otp", auth.VerifyOTP)
		userRoutes.POST("/refresh-token", auth.RefreshToken)
	}
	auth.SocketRotes(router)
	userRoutes.GET("/ws", auth.HandleWebSocket)
}
