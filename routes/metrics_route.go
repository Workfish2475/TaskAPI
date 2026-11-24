package routes

import (
	"net/http"
	"time"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MetricPoint struct {
	Date       time.Time `json:"date"`
	Label      string    `json:"label"`
	Completed  int       `json:"completed"`
	Incomplete int       `json:"incomplete"`
	Total      int       `json:"total"`
}

type CategoryMetric struct {
	ID         uint   `json:"id"`
	Label      string `json:"label"`
	Color      string `json:"color,omitempty"`
	Completed  int    `json:"completed"`
	Incomplete int    `json:"incomplete"`
	Total      int    `json:"total"`
}

func getTasksByListTimespanMetrics(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		timespan := c.Param("timespan")
		start, end, ok := resolveTimespanWindow(timespan, time.Now())
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid timespan"})
			return
		}

		ctx := c.Request.Context()

		var lists []models.List
		if err := db.WithContext(ctx).Find(&lists).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var tasks []models.Task
		if err := db.WithContext(ctx).
			Model(&models.Task{}).
			Select("list_id", "completed", "due_date").
			Where("due_date >= ? AND due_date < ?", start, end).
			Find(&tasks).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		countsByList := make(map[uint]*CategoryMetric, len(lists))
		orderedIDs := make([]uint, 0, len(lists))
		for _, l := range lists {
			countsByList[l.ID] = &CategoryMetric{
				ID:    l.ID,
				Label: l.Name,
				Color: l.Color,
			}
			orderedIDs = append(orderedIDs, l.ID)
		}

		var totalCompleted int
		for _, t := range tasks {
			pt, exists := countsByList[t.ListID]
			if !exists {
				pt = &CategoryMetric{
					ID:    t.ListID,
					Label: "Uncategorized",
				}
				countsByList[t.ListID] = pt
				orderedIDs = append(orderedIDs, t.ListID)
			}
			pt.Total++
			if t.Completed {
				pt.Completed++
				totalCompleted++
			} else {
				pt.Incomplete++
			}
		}

		series := make([]CategoryMetric, 0, len(orderedIDs))
		for _, id := range orderedIDs {
			series = append(series, *countsByList[id])
		}

		c.JSON(http.StatusOK, gin.H{
			"timespan":        timespan,
			"start":           start,
			"end":             end,
			"total_completed": totalCompleted,
			"total_tasks":     len(tasks),
			"series":          series,
		})
	}
}

func getTasksByTagTimespanMetrics(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		timespan := c.Param("timespan")
		start, end, ok := resolveTimespanWindow(timespan, time.Now())
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid timespan"})
			return
		}

		ctx := c.Request.Context()

		var tags []models.Tag
		if err := db.WithContext(ctx).Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var tasks []models.Task
		if err := db.WithContext(ctx).
			Preload("Tags").
			Where("due_date >= ? AND due_date < ?", start, end).
			Find(&tasks).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		countsByTag := make(map[uint]*CategoryMetric, len(tags))
		orderedIDs := make([]uint, 0, len(tags))
		for _, tag := range tags {
			countsByTag[tag.ID] = &CategoryMetric{
				ID:    tag.ID,
				Label: tag.Name,
				Color: tag.Color,
			}
			orderedIDs = append(orderedIDs, tag.ID)
		}

		var totalCompleted int
		for _, task := range tasks {
			if task.Completed {
				totalCompleted++
			}
			for _, tag := range task.Tags {
				pt, exists := countsByTag[tag.ID]
				if !exists {
					continue
				}
				pt.Total++
				if task.Completed {
					pt.Completed++
				} else {
					pt.Incomplete++
				}
			}
		}

		series := make([]CategoryMetric, 0, len(orderedIDs))
		for _, id := range orderedIDs {
			series = append(series, *countsByTag[id])
		}

		c.JSON(http.StatusOK, gin.H{
			"timespan":        timespan,
			"start":           start,
			"end":             end,
			"total_completed": totalCompleted,
			"total_tasks":     len(tasks),
			"series":          series,
		})
	}
}

func resolveTimespanWindow(timespan string, now time.Time) (start, end time.Time, ok bool) {
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	switch timespan {
	case "today":
		return todayStart, todayStart.AddDate(0, 0, 1), true
	case "week":
		offset := (int(todayStart.Weekday()) + 6) % 7
		start = todayStart.AddDate(0, 0, -offset)
		return start, start.AddDate(0, 0, 7), true
	case "month":
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		return start, start.AddDate(0, 1, 0), true
	case "year":
		start = time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())
		return start, start.AddDate(1, 0, 0), true
	default:
		return time.Time{}, time.Time{}, false
	}
}

func bucketStart(t time.Time, timespan string) time.Time {
	loc := t.Location()
	switch timespan {
	case "today":
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, loc)
	case "year":
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc)
	default:
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	}
}

func nextBucket(curr time.Time, timespan string) time.Time {
	switch timespan {
	case "today":
		return curr.Add(time.Hour)
	case "year":
		return curr.AddDate(0, 1, 0)
	default:
		return curr.AddDate(0, 0, 1)
	}
}

func bucketLabel(curr time.Time, timespan string) string {
	switch timespan {
	case "today":
		return curr.Format("15:00")
	case "week":
		return curr.Format("Mon")
	case "month":
		return curr.Format("Jan 2")
	case "year":
		return curr.Format("Jan")
	default:
		return curr.Format("2006-01-02")
	}
}

func getTasksTimespanMetrics(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		timespan := c.Param("timespan")
		now := time.Now()
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		var start, end time.Time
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
			Model(&models.Task{}).
			Select("completed", "due_date").
			Where("due_date >= ? AND due_date < ?", start, end).
			Find(&tasks).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		buckets := make(map[int64]*MetricPoint)
		var orderedKeys []int64
		for cursor := start; cursor.Before(end); cursor = nextBucket(cursor, timespan) {
			key := cursor.Unix()
			orderedKeys = append(orderedKeys, key)
			buckets[key] = &MetricPoint{
				Date:  cursor,
				Label: bucketLabel(cursor, timespan),
			}
		}

		var totalCompleted int
		for _, task := range tasks {
			if task.DueDate == nil {
				continue
			}
			bStart := bucketStart(task.DueDate.In(now.Location()), timespan)
			pt, ok := buckets[bStart.Unix()]
			if !ok {
				continue
			}
			pt.Total++
			if task.Completed {
				pt.Completed++
				totalCompleted++
			} else {
				pt.Incomplete++
			}
		}

		series := make([]MetricPoint, 0, len(orderedKeys))
		for _, key := range orderedKeys {
			series = append(series, *buckets[key])
		}

		c.JSON(http.StatusOK, gin.H{
			"timespan":        timespan,
			"start":           start,
			"end":             end,
			"total_completed": totalCompleted,
			"total_tasks":     len(tasks),
			"series":          series,
		})
	}
}

func RegisterMetricsRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	metrics := rg.Group("/metrics")

	metrics.GET("/tasks/timespan/:timespan", getTasksTimespanMetrics(db))
	metrics.GET("/tasks/by-list/:timespan", getTasksByListTimespanMetrics(db))
	metrics.GET("/tasks/by-tag/:timespan", getTasksByTagTimespanMetrics(db))
}
