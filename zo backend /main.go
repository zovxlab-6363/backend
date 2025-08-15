package main

import (
    "log"
    "os"
    "zo-backend/database"
    "zo-backend/handlers"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found")
    }

    // Initialize database
    database.InitDB()
    defer database.DB.Close()

    // Setup Gin router
    router := gin.Default()

    // Add CORS middleware
    router.Use(func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    })

    // API routes
    api := router.Group("/api")
    {
        // Prompts endpoints
        api.GET("/prompts", handlers.GetPrompts)
        api.GET("/prompts/trending", handlers.GetTrendingPrompts)
        api.GET("/prompts/tool/:tool", handlers.GetPromptsByTool)
        api.GET("/prompts/category/:category", handlers.GetPromptsByCategory)
        api.POST("/prompts", handlers.CreatePrompt)
        
        // Analytics endpoints
        api.GET("/analytics/overview", handlers.GetAnalyticsOverview)
        api.GET("/analytics/tools", handlers.GetToolAnalytics)
        api.GET("/analytics/categories", handlers.GetCategoryAnalytics)
    }











    // Health check
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "healthy", "message": "ZOVX Backend is running!"})
    })

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    log.Printf("🚀 ZOVX Backend starting on port %s", port)
    log.Println("📡 Available endpoints:")
    log.Println("   GET  /health")
    log.Println("   GET  /api/prompts")
    log.Println("   GET  /api/prompts/trending")
    log.Println("   GET  /api/prompts/tool/:tool")
    log.Println("   GET  /api/prompts/category/:category")
    log.Println("   POST /api/prompts")
    log.Println("   GET  /api/analytics/overview")
    log.Println("   GET  /api/analytics/tools")
    log.Println("   GET  /api/analytics/categories")
    
    router.Run(":" + port)
}