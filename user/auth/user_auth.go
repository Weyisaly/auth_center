package auth

import (
	"auth_center/common"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type OTPEntry struct {
	PhoneNumber string
	Code        string
	ExpiresAt   time.Time
}

type OTPManager struct {
	mu      sync.Mutex
	otpMap  map[string]OTPEntry
	clients map[*websocket.Conn]bool
}

var otpManager = &OTPManager{
	otpMap:  make(map[string]OTPEntry),
	clients: make(map[*websocket.Conn]bool),
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (m *OTPManager) AddOTP(phoneNumber, code string) {
	m.mu.Lock()
	m.otpMap[phoneNumber] = OTPEntry{
		PhoneNumber: phoneNumber,
		Code:        code,
		ExpiresAt:   time.Now().Add(2 * time.Minute),
	}
	m.mu.Unlock()
	go m.notifyClients()
}

func (m *OTPManager) RemoveOTP(phoneNumber string) {
	m.mu.Lock()
	if _, exists := m.otpMap[phoneNumber]; exists {
		delete(m.otpMap, phoneNumber)
	}
	m.mu.Unlock()
	go m.notifyClients()
}

func (m *OTPManager) VerifyOTP(phone, code string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	otp, exists := m.otpMap[phone]
	if !exists {
		log.Println("VerifyOTP: OTP tapylmady ->", phone)
		return false
	}

	if otp.ExpiresAt.Before(time.Now()) {
		log.Println("VerifyOTP: OTP möhleti geçdi ->", phone)
		delete(m.otpMap, phone)
		go m.notifyClients()
		return false
	}

	if otp.Code != code {
		log.Println("VerifyOTP: Nädogry OTP ->", phone)
		return false
	}

	delete(m.otpMap, phone)
	go m.notifyClients()
	log.Println("VerifyOTP: OTP dogry ->", phone)
	return true
}

func (m *OTPManager) notifyClients() {
	m.mu.Lock()
	defer m.mu.Unlock()

	var otpList []OTPEntry
	for _, otp := range m.otpMap {
		otpList = append(otpList, otp)
	}

	for client := range m.clients {
		go func(client *websocket.Conn) {
			err := client.WriteJSON(otpList)
			if err != nil {
				log.Println("WebSocket write error:", err)
				client.Close()
				m.mu.Lock()
				delete(m.clients, client)
				m.mu.Unlock()
			}
		}(client)
	}
}

func HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	otpManager.mu.Lock()
	otpManager.clients[conn] = true
	otpManager.mu.Unlock()

	conn.WriteJSON(otpManager.otpMap)

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			otpManager.mu.Lock()
			delete(otpManager.clients, conn)
			otpManager.mu.Unlock()
			break
		}
	}
}

func RequestOTP(c *gin.Context) {
	type Request struct {
		PhoneNumber string `form:"phone_number" binding:"required"`
	}

	var req Request
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Telefon belgisi hökmany"})
		return
	}

	otpCode := utils.GenerateOTP()
	otpManager.AddOTP(req.PhoneNumber, otpCode)

	c.JSON(http.StatusOK, gin.H{"message": "OTP iberildi", "otp": otpCode})
}

func VerifyOTP(c *gin.Context) {
	type Request struct {
		PhoneNumber string `form:"phone_number" binding:"required"`
		Code        string `form:"code" binding:"required"`
	}

	var req Request
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Telefon belgisi we kod hökmany"})
		return
	}

	if !otpManager.VerifyOTP(req.PhoneNumber, req.Code) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Nädogry ýa-da möhleti geçen OTP"})
		return
	}

	userID := uint(rand.Intn(10000))
	access, refresh, err := utils.GenerateUserTokens(req.PhoneNumber, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Token döretmek şowsuz boldy"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
	})
}

func RefreshToken(c *gin.Context) {
	type Request struct {
		RefreshToken string `form:"refresh_token" binding:"required"`
	}

	var req Request
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Refresh token hökmany"})
		return
	}

	access, refresh, err := utils.RefreshTokens(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
	})
}

func SocketRotes(router *gin.Engine) {
	router.POST("/add-otp", func(c *gin.Context) {
		var req OTPEntry
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}
		otpManager.AddOTP(req.PhoneNumber, req.Code)
		c.JSON(http.StatusOK, gin.H{"message": "OTP added"})
	})
	router.POST("/remove-otp", func(c *gin.Context) {
		var req struct {
			PhoneNumber string `json:"phone_number"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}
		otpManager.RemoveOTP(req.PhoneNumber)
		c.JSON(http.StatusOK, gin.H{"message": "OTP removed"})
	})
}
