package routes

import (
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

func aiDailySummary(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		provider, err := services.ParseProvider(c.DefaultQuery("provider", "anthropic"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		now := time.Now()
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 0, 1)

		var tasks []models.Task
		err = db.WithContext(ctx).
			Where("completed = ? AND due_date >= ? AND due_date < ?", false, start.UTC(), end.UTC()).
			Find(&tasks).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

func RegisterServiceRoutes(r *gin.RouterGroup, db *gorm.DB) {
	group := r.Group("/services")

	group.GET("/summary", aiDailySummary(db))
}
