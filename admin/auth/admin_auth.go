package auth

import (
	"auth_center/admin/model"
	"auth_center/common"
	"auth_center/database"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"net/http"
)

func RegisterAdmin(c *gin.Context) {
	type Request struct {
		Password    string `form:"password" binding:"required"`
		Login       string `form:"login" binding:"required"`
		Name        string `form:"name"`
		Surname     string `form:"surname"`
		UserRole    string `form:"user_role"`
		PhoneNumber string `form:"phone_number"`
	}

	var req Request
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "All fields are required"})
		return
	}

	var existingUser model.Admin
	if err := database.DB.Where("login = ?", req.Login).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User already exists"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	if req.UserRole == "" {
		req.UserRole = "admin"
	}

	user := model.Admin{
		Password:    string(hashedPassword),
		Login:       req.Login,
		Name:        req.Name,
		Surname:     req.Surname,
		UserRole:    req.UserRole,
		PhoneNumber: req.PhoneNumber,
	}
	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	access, refresh, err := utils.GenerateAdminTokens(user.PhoneNumber, user.UserRole, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate tokens"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
	})
}

func LoginAdmin(c *gin.Context) {
	type Request struct {
		Login    string `form:"login" binding:"required"`
		Password string `form:"password" binding:"required"`
	}

	var req Request
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Login and password are required"})
		return
	}

	var user model.Admin
	if err := database.DB.Where("login = ?", req.Login).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid login credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid login credentials"})
		return
	}

	access, refresh, err := utils.GenerateAdminTokens(user.PhoneNumber, user.UserRole, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate tokens"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
	})
}
