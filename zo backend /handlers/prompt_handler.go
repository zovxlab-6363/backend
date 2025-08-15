package handlers

import (
    "net/http"
    
    "zo-backend/database"
    "zo-backend/models"

    "github.com/gin-gonic/gin"
)

// GET /api/prompts - Get all prompts
func GetPrompts(c *gin.Context) {
    rows, err := database.DB.Query(`
        SELECT id, title, description, tool, category, prompt_text, is_trending, created_at 
        FROM prompts ORDER BY created_at DESC
    `)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch prompts"})
        return
    }
    defer rows.Close()

    var prompts []models.Prompt
    for rows.Next() {
        var prompt models.Prompt
        err := rows.Scan(&prompt.ID, &prompt.Title, &prompt.Description, 
                        &prompt.Tool, &prompt.Category, &prompt.PromptText, 
                        &prompt.IsTrending, &prompt.CreatedAt)
        if err != nil {
            continue
        }
        prompts = append(prompts, prompt)
    }

    c.JSON(http.StatusOK, gin.H{"prompts": prompts})
}

// GET /api/prompts/trending - Get trending prompts
func GetTrendingPrompts(c *gin.Context) {
    rows, err := database.DB.Query(`
        SELECT id, title, description, tool, category, prompt_text, is_trending, created_at 
        FROM prompts WHERE is_trending = true ORDER BY created_at DESC
    `)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch trending prompts"})
        return
    }
    defer rows.Close()

    var prompts []models.Prompt
    for rows.Next() {
        var prompt models.Prompt
        err := rows.Scan(&prompt.ID, &prompt.Title, &prompt.Description, 
                        &prompt.Tool, &prompt.Category, &prompt.PromptText, 
                        &prompt.IsTrending, &prompt.CreatedAt)
        if err != nil {
            continue
        }
        prompts = append(prompts, prompt)
    }

    c.JSON(http.StatusOK, gin.H{"trending_prompts": prompts})
}

// POST /api/prompts - Create new prompt
func CreatePrompt(c *gin.Context) {
    var req models.CreatePromptRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var id int
    err := database.DB.QueryRow(`
        INSERT INTO prompts (title, description, tool, category, prompt_text) 
        VALUES ($1, $2, $3, $4, $5) RETURNING id
    `, req.Title, req.Description, req.Tool, req.Category, req.PromptText).Scan(&id)

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create prompt"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "Prompt created successfully", "id": id})
}

// GET /api/prompts/tool/:tool - Get prompts by tool
func GetPromptsByTool(c *gin.Context) {
    tool := c.Param("tool")
    
    rows, err := database.DB.Query(`
        SELECT id, title, description, tool, category, prompt_text, is_trending, created_at 
        FROM prompts WHERE tool = $1 ORDER BY created_at DESC
    `, tool)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch prompts"})
        return
    }
    defer rows.Close()

    var prompts []models.Prompt
    for rows.Next() {
        var prompt models.Prompt
        err := rows.Scan(&prompt.ID, &prompt.Title, &prompt.Description, 
                        &prompt.Tool, &prompt.Category, &prompt.PromptText, 
                        &prompt.IsTrending, &prompt.CreatedAt)
        if err != nil {
            continue
        }
        prompts = append(prompts, prompt)
    }

    c.JSON(http.StatusOK, gin.H{"prompts": prompts, "tool": tool})
}

// GET /api/prompts/category/:category - Get prompts by category (NEW ENDPOINT!)
func GetPromptsByCategory(c *gin.Context) {
    category := c.Param("category")
    
    rows, err := database.DB.Query(`
        SELECT id, title, description, tool, category, prompt_text, is_trending, created_at 
        FROM prompts WHERE category = $1 ORDER BY created_at DESC
    `, category)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch prompts"})
        return
    }
    defer rows.Close()

    var prompts []models.Prompt
    for rows.Next() {
        var prompt models.Prompt
        err := rows.Scan(&prompt.ID, &prompt.Title, &prompt.Description, 
                        &prompt.Tool, &prompt.Category, &prompt.PromptText, 
                        &prompt.IsTrending, &prompt.CreatedAt)
        if err != nil {
            continue
        }
        prompts = append(prompts, prompt)
    }

    c.JSON(http.StatusOK, gin.H{"prompts": prompts, "category": category})
}