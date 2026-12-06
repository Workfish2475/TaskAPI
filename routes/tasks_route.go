package routes

import (
	"net/http"
	"strings"
	"time"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// tagRef lets clients reference existing tags as {"id": 1}. Only the ID is
// read; any other tag fields in the payload are ignored.
type tagRef struct {
	ID uint `json:"id"`
}

// createTaskInput lists exactly the fields a client may set when creating a
// task. Notably absent: id and the nested list object, so a request can't
// choose its own primary key or create records through associations.
type createTaskInput struct {
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	LastModified string     `json:"last_modified"`
	Priority     int        `json:"priority"`
	Color        string     `json:"color"`
	Completed    bool       `json:"completed"`
	ListID       uint       `json:"list_id"`
	Tags         []tagRef   `json:"tags"`
	StartDate    *time.Time `json:"start_date"`
	DueDate      *time.Time `json:"due_date"`
}

// deleteTasksWhere deletes the matching tasks along with their tag join rows.
func deleteTasksWhere(tx *gorm.DB, query string, args ...any) error {
	var ids []uint
	if err := tx.Model(&models.Task{}).Where(query, args...).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}

	if err := tx.Exec("DELETE FROM task_tags WHERE task_id IN ?", ids).Error; err != nil {
		return err
	}

	return tx.Where("id IN ?", ids).Delete(&models.Task{}).Error
}

func listExists(db *gorm.DB, id uint) (bool, error) {
	var count int64
	if err := db.Model(&models.List{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// resolveTags loads the tags referenced by refs. It reports ok=false when any
// referenced tag doesn't exist.
func resolveTags(db *gorm.DB, refs []tagRef) (tags []models.Tag, ok bool, err error) {
	if len(refs) == 0 {
		return nil, true, nil
	}

	seen := make(map[uint]struct{}, len(refs))
	ids := make([]uint, 0, len(refs))
	for _, ref := range refs {
		if _, dup := seen[ref.ID]; dup {
			continue
		}
		seen[ref.ID] = struct{}{}
		ids = append(ids, ref.ID)
	}

	if err := db.Where("id IN ?", ids).Find(&tags).Error; err != nil {
		return nil, false, err
	}

	return tags, len(tags) == len(ids), nil
}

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
			respondInternalError(c, err)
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
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, tasks)
	}
}

func deleteTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var task models.Task
		if err := db.WithContext(c.Request.Context()).First(&task, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "task not found")
			return
		}

		err := db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			return deleteTasksWhere(tx, "id = ?", task.ID)
		})
		if err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
	}
}

func updateTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var task models.Task
		if err := db.WithContext(c.Request.Context()).First(&task, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "task not found")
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

		if !bindJSON(c, &input) {
			return
		}

		if input.Title != nil {
			if msg := validateRequiredName("title", *input.Title); msg != "" {
				respondBadRequest(c, msg)
				return
			}
			task.Title = strings.TrimSpace(*input.Title)
		}
		if input.Description != nil {
			if msg := validateDescription(*input.Description); msg != "" {
				respondBadRequest(c, msg)
				return
			}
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
			if *input.ListID != 0 {
				exists, err := listExists(db.WithContext(c.Request.Context()), *input.ListID)
				if err != nil {
					respondInternalError(c, err)
					return
				}
				if !exists {
					respondBadRequest(c, "list not found")
					return
				}
			}
			task.ListID = *input.ListID
		}

		if err := db.WithContext(c.Request.Context()).Omit("List", "Tags").Save(&task).Error; err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, task)
	}
}

func createTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input createTaskInput
		if !bindJSON(c, &input) {
			return
		}

		if msg := firstError(
			validateRequiredName("title", input.Title),
			validateDescription(input.Description),
			validateColor(input.Color),
		); msg != "" {
			respondBadRequest(c, msg)
			return
		}

		ctxDB := db.WithContext(c.Request.Context())

		if input.ListID != 0 {
			exists, err := listExists(ctxDB, input.ListID)
			if err != nil {
				respondInternalError(c, err)
				return
			}
			if !exists {
				respondBadRequest(c, "list not found")
				return
			}
		}

		tags, ok, err := resolveTags(ctxDB, input.Tags)
		if err != nil {
			respondInternalError(c, err)
			return
		}
		if !ok {
			respondBadRequest(c, "one or more tags not found")
			return
		}

		task := models.Task{
			Title:        strings.TrimSpace(input.Title),
			Description:  input.Description,
			LastModified: input.LastModified,
			Priority:     input.Priority,
			Color:        input.Color,
			Completed:    input.Completed,
			ListID:       input.ListID,
			Tags:         tags,
			StartDate:    input.StartDate,
			DueDate:      input.DueDate,
		}

		if err := ctxDB.Create(&task).Error; err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusCreated, task)
	}
}

func getTasks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tasks []models.Task
		if err := db.WithContext(c.Request.Context()).Preload("List").Preload("Tags").Find(&tasks).Error; err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, tasks)
	}
}

func getTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var task models.Task
		if err := db.WithContext(c.Request.Context()).
			Preload("List").
			Preload("Tags").
			First(&task, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "task not found")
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
