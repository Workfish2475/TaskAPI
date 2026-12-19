package routes

import (
	"context"
	"net/http"
	"strings"
	"time"
	"todoAPI/models"
	"todoAPI/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func buildDailySummaryPrompt(tasks []models.Task) string {
	var b strings.Builder
	b.WriteString("Provide a brief summary of what the user's day looks like from these tasks due today:\n")
	for _, task := range tasks {
		b.WriteString("- ")
		b.WriteString(task.Title)
		b.WriteString("\n")
	}
	return b.String()
}

func getTodaysTasks(ctx context.Context, db *gorm.DB) ([]models.Task, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := start.AddDate(0, 0, 1)

	var tasks []models.Task
	err := db.WithContext(ctx).
		Where("completed = ? AND due_date >= ? AND due_date < ?", false, start.UTC(), end.UTC()).
		Find(&tasks).Error
	return tasks, err
}

func aiDailySummary(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		provider, err := services.ParseProvider(c.DefaultQuery("provider", "anthropic"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		tasks, err := getTodaysTasks(ctx, db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		service, err := services.NewModelService(provider)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		summary, err := service.GetSuggestions(ctx, buildDailySummaryPrompt(tasks))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"suggestions": summary})
	}
}

func suggestedTasks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		provider, err := services.ParseProvider(c.DefaultQuery("provider", "anthropic"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		tasks, err := getTodaysTasks(ctx, db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		service, err := services.NewModelService(provider)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		taskSuggestions, err := service.GetSuggestionsFromTasks(ctx, tasks)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"suggestions": taskSuggestions})
	}
}

func RegisterServiceRoutes(r *gin.RouterGroup, db *gorm.DB) {
	group := r.Group("/services")

	group.GET("/summary", aiDailySummary(db))
	group.GET("/suggestions", suggestedTasks(db))
}
