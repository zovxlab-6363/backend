package models

import "time"

type Prompt struct {
    ID          int       `json:"id" db:"id"`
    Title       string    `json:"title" db:"title"`
    Description string    `json:"description" db:"description"`
    Tool        string    `json:"tool" db:"tool"`        // "canva", "midjourney", etc.
    Category    string    `json:"category" db:"category"` // "content", "research", "business"
    PromptText  string    `json:"prompt_text" db:"prompt_text"`
    IsTrending  bool      `json:"is_trending" db:"is_trending"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type CreatePromptRequest struct {
    Title       string `json:"title" binding:"required"`
    Description string `json:"description"`
    Tool        string `json:"tool" binding:"required"`
    Category    string `json:"category" binding:"required"`
    PromptText  string `json:"prompt_text" binding:"required"`
}