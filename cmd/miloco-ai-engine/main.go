package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/XiaoMi/xiaomi-miloco/go-miloco/internal/ai_engine/core"
)

var engine *core.MicoEngine

type Request struct {
	Config string `json:"config,omitempty"` // For init
	Data   string `json:"data"`            // For prompt/generate
}

func main() {
	// Initialize engine with default config or from env
	config := "{}" 
	var err error
	
	// Uses the appropriate wrapper (mock or real) based on build tags
	engine, err = core.NewMicoEngine(config)
	if err != nil {
		log.Fatalf("Failed to start engine: %v", err)
	}
	defer engine.Close()

	r := gin.Default()

	r.POST("/init", func(c *gin.Context) {
		// Re-init logic
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.POST("/prompt", func(c *gin.Context) {
		var req Request
		if err := c.BindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		
		result, finished, err := engine.RequestPrompt(req.Data)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"content": result, "finished": finished})
	})

	r.POST("/generate", func(c *gin.Context) {
		var req Request
		if err := c.BindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		
		result, finished, err := engine.RequestGenerate(req.Data)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"content": result, "finished": finished})
	})

	port := os.Getenv("AI_ENGINE_PORT")
	if port == "" {
		port = "8001"
	}

	log.Printf("Starting AI Engine on :%s", port)
	r.Run(":" + port)
}
