package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/XiaoMi/xiaomi-miloco/go-miloco/internal/server/dao"
	"github.com/XiaoMi/xiaomi-miloco/go-miloco/internal/server/proxy"
	"github.com/XiaoMi/xiaomi-miloco/go-miloco/internal/server/service"
	"github.com/XiaoMi/xiaomi-miloco/go-miloco/pkg/database"
)

func main() {
	// 1. Initialize Database
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data/miloco.db"
	}
	if err := database.Init(database.Config{Path: dbPath}); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}

	// 2. Initialize DAO, Proxy and Services
	kvDao := dao.NewKVDao()
	
	uuid := os.Getenv("MIOT_UUID")
	redirectURI := os.Getenv("MIOT_REDIRECT_URI")
	miotProxy := proxy.NewMiotProxy(uuid, redirectURI, kvDao)

	aiEngineHost := os.Getenv("AI_ENGINE_HOST")
	aiEnginePort := os.Getenv("AI_ENGINE_PORT")
	if aiEngineHost == "" { aiEngineHost = "localhost" }
	if aiEnginePort == "" { aiEnginePort = "8001" }
	
	aiService := service.NewAIService("http://" + aiEngineHost + ":" + aiEnginePort)

	// 3. Setup Router
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/login", func(c *gin.Context) {
			type LoginRequest struct {
				Code string `json:"code" binding:"required"`
			}
			var req LoginRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			
			if err := miotProxy.Login(req.Code); err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Login failed: " + err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
		
		api.GET("/devices", func(c *gin.Context) {
			c.JSON(http.StatusOK, miotProxy.GetDevices())
		})
		
		api.POST("/refresh", func(c *gin.Context) {
			// Run in background but acknowledge receipt
			go func() {
				if err := miotProxy.RefreshAll(); err != nil {
					log.Printf("Background refresh failed: %v", err)
				}
			}()
			c.JSON(http.StatusOK, gin.H{"status": "refreshing"})
		})

		// Chat endpoint
		api.POST("/chat", func(c *gin.Context) {
			type ChatRequest struct {
				Message string `json:"message" binding:"required"`
			}
			
			var chatReq ChatRequest
			if err := c.ShouldBindJSON(&chatReq); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			
			// Call AI Engine
			resp, err := aiService.ChatPrompt(chatReq.Message)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "AI Service unavailable: " + err.Error()})
				return
			}
			
			c.JSON(http.StatusOK, resp)
		})
	}

	port := os.Getenv("BACKEND_PORT")
	if port == "" {
		port = "8000"
	}
	
	log.Printf("Starting Miloco Server on :%s", port)
	r.Run(":" + port)
}
