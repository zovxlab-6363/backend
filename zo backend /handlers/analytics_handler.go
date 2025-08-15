package handlers

import (
	"net/http"
	"zo-backend/database"

	"github.com/gin-gonic/gin"
)

// AnalyticsOverview represents the main dashboard analytics
type AnalyticsOverview struct {
	TotalPrompts    int                    `json:"total_prompts"`
	TrendingPrompts int                    `json:"trending_prompts"`
	ToolStats       []ToolStat             `json:"tool_stats"`
	CategoryStats   []CategoryStat         `json:"category_stats"`
	RecentActivity  []ActivityItem         `json:"recent_activity"`
}

type ToolStat struct {
	Tool  string `json:"tool"`
	Count int    `json:"count"`
}

type CategoryStat struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type ActivityItem struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Action      string `json:"action"`
	Timestamp   string `json:"timestamp"`
}

// GET /api/analytics/overview - Get dashboard overview
func GetAnalyticsOverview(c *gin.Context) {
	var overview AnalyticsOverview

	// Get total prompts
	err := database.DB.QueryRow("SELECT COUNT(*) FROM prompts").Scan(&overview.TotalPrompts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch total prompts"})
		return
	}

	// Get trending prompts count
	err = database.DB.QueryRow("SELECT COUNT(*) FROM prompts WHERE is_trending = true").Scan(&overview.TrendingPrompts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch trending prompts"})
		return
	}

	// Get tool statistics
	toolRows, err := database.DB.Query(`
		SELECT tool, COUNT(*) as count 
		FROM prompts 
		GROUP BY tool 
		ORDER BY count DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tool stats"})
		return
	}
	defer toolRows.Close()

	for toolRows.Next() {
		var stat ToolStat
		err := toolRows.Scan(&stat.Tool, &stat.Count)
		if err != nil {
			continue
		}
		overview.ToolStats = append(overview.ToolStats, stat)
	}

	// Get category statistics
	categoryRows, err := database.DB.Query(`
		SELECT category, COUNT(*) as count 
		FROM prompts 
		GROUP BY category 
		ORDER BY count DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch category stats"})
		return
	}
	defer categoryRows.Close()

	for categoryRows.Next() {
		var stat CategoryStat
		err := categoryRows.Scan(&stat.Category, &stat.Count)
		if err != nil {
			continue
		}
		overview.CategoryStats = append(overview.CategoryStats, stat)
	}

	// Get recent activity (last 10 prompts)
	activityRows, err := database.DB.Query(`
		SELECT id, title, created_at 
		FROM prompts 
		ORDER BY created_at DESC 
		LIMIT 10
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch recent activity"})
		return
	}
	defer activityRows.Close()

	for activityRows.Next() {
		var item ActivityItem
		err := activityRows.Scan(&item.ID, &item.Title, &item.Timestamp)
		if err != nil {
			continue
		}
		item.Action = "Created"
		overview.RecentActivity = append(overview.RecentActivity, item)
	}

	c.JSON(http.StatusOK, overview)
}

// GET /api/analytics/tools - Get detailed tool analytics
func GetToolAnalytics(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT 
			tool,
			COUNT(*) as total_prompts,
			COUNT(CASE WHEN is_trending = true THEN 1 END) as trending_count,
			MAX(created_at) as last_updated
		FROM prompts 
		GROUP BY tool 
		ORDER BY total_prompts DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tool analytics"})
		return
	}
	defer rows.Close()

	var analytics []gin.H
	for rows.Next() {
		var tool string
		var totalPrompts, trendingCount int
		var lastUpdated string
		
		err := rows.Scan(&tool, &totalPrompts, &trendingCount, &lastUpdated)
		if err != nil {
			continue
		}
		
		analytics = append(analytics, gin.H{
			"tool":           tool,
			"total_prompts":  totalPrompts,
			"trending_count": trendingCount,
			"last_updated":   lastUpdated,
		})
	}

	c.JSON(http.StatusOK, gin.H{"tool_analytics": analytics})
}

// GET /api/analytics/categories - Get detailed category analytics
func GetCategoryAnalytics(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT 
			category,
			COUNT(*) as total_prompts,
			COUNT(CASE WHEN is_trending = true THEN 1 END) as trending_count,
			MAX(created_at) as last_updated
		FROM prompts 
		GROUP BY category 
		ORDER BY total_prompts DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch category analytics"})
		return
	}
	defer rows.Close()

	var analytics []gin.H
	for rows.Next() {
		var category string
		var totalPrompts, trendingCount int
		var lastUpdated string
		
		err := rows.Scan(&category, &totalPrompts, &trendingCount, &lastUpdated)
		if err != nil {
			continue
		}
		
		analytics = append(analytics, gin.H{
			"category":       category,
			"total_prompts":  totalPrompts,
			"trending_count": trendingCount,
			"last_updated":   lastUpdated,
		})
	}

	c.JSON(http.StatusOK, gin.H{"category_analytics": analytics})
}
