package routes

import (
	"net/http"
	"time"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func getTasksSince(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		sinceParam := c.Query("date")

		if sinceParam == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "date query parameter is required",
			})
			return
		}

		var since time.Time
		var err error

		since, err = time.Parse(time.RFC3339, sinceParam)

		if err != nil {
			since, err = time.Parse("2006-01-02", sinceParam)
		}

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid date parameter; expected YYYY-MM-DD or RFC3339 datetime",
			})
			return
		}

		since = since.UTC()

		var tasks []models.Task

		err = db.WithContext(c.Request.Context()).
			Preload("List").
			Preload("Tags").
			Where("completed = ? AND due_date >= ?", false, since).
			Find(&tasks).Error

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, tasks)
	}
}

func getTasksTimespan(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		timespan := c.Param("timespan")
		now := time.Now()
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		var start, end time.Time
		var includeCompleted bool = false

		if c.Param("includeCompleted") == "true" {
			includeCompleted = true
		}

		switch timespan {
		case "today":
			start = todayStart
			end = todayStart.AddDate(0, 0, 1)
		case "week":
			offset := (int(todayStart.Weekday()) + 6) % 7
			start = todayStart.AddDate(0, 0, -offset)
			end = start.AddDate(0, 0, 7)
		case "month":
			start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			end = start.AddDate(0, 1, 0)
		case "year":
			start = time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())
			end = start.AddDate(1, 0, 0)
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid timespan"})
			return
		}

		var tasks []models.Task
		err := db.WithContext(c.Request.Context()).
			Preload("List").
			Preload("Tags").
			Where("completed = ? AND due_date >= ? AND due_date < ?", includeCompleted, start, end).
			Find(&tasks).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, tasks)
	}
}

func deleteTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var task models.Task
		if err := db.First(&task, "id = ?", c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}

		if err := db.Delete(&task).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
	}
}

func updateTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var task models.Task
		if err := db.WithContext(c.Request.Context()).First(&task, "id = ?", c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}

		var input struct {
			Title       *string    `json:"title"`
			Description *string    `json:"description"`
			Completed   *bool      `json:"completed"`
			DueDate     *time.Time `json:"due_date"`
			StartDate   *time.Time `json:"start_date"`
			ListID      *uint      `json:"list_id"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if input.Title != nil {
			task.Title = *input.Title
		}
		if input.Description != nil {
			task.Description = *input.Description
		}
		if input.Completed != nil {
			task.Completed = *input.Completed
		}
		if input.DueDate != nil {
			task.DueDate = input.DueDate
		}
		if input.StartDate != nil {
			task.StartDate = input.StartDate
		}
		if input.ListID != nil {
			task.ListID = *input.ListID
		}

		if err := db.WithContext(c.Request.Context()).Save(&task).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, task)
	}
}

func createTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var task models.Task
		if err := c.ShouldBindJSON(&task); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := db.Create(&task).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, task)
	}
}

func getTasks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tasks []models.Task
		if err := db.Preload("List").Preload("Tags").Find(&tasks).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, tasks)
	}
}

func getTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var task models.Task
		if err := db.Preload("List").Preload("Tags").First(&task, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}

		c.JSON(http.StatusOK, task)
	}
}

func RegisterTaskRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	tasks := rg.Group("/tasks")

	tasks.GET("", getTasks(db))
	tasks.GET("/:id", getTask(db))
	tasks.GET("/since", getTasksSince(db))

	tasks.POST("", createTask(db))
	tasks.POST("/:id", updateTask(db))
	tasks.DELETE("/:id", deleteTask(db))
}
