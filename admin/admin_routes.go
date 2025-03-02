package admin

import (
	admin "auth_center/admin/auth"
	"auth_center/middleware"
	"github.com/gin-gonic/gin"
)

func AdminRoutes(router *gin.Engine) {
	adminRoutes := router.Group("/admin")
	adminRoutes.Use(middleware.AdminMiddleware())

	authRoutes := adminRoutes.Group("/auth")
	{
		authRoutes.POST("/admin-register", admin.RegisterAdmin)
	}

	router.POST("/admin-register", admin.RegisterAdmin)
	router.POST("/admin-login", admin.LoginAdmin)
}
