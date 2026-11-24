package routes

import (
	"net/http"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func deleteList(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var list models.List
		if err := db.First(&list, "id = ?", c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "list not found"})
			return
		}

		// If the query parameter "include_tasks" is set to true, delete all tasks associated with the list
		if c.Param("include_tasks") == "true" {
			var tasks []models.Task
			if err := db.Where("list_id = ?", list.ID).Find(&tasks).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			for _, task := range tasks {
				if err := db.Delete(&task).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
			}
		}

		if err := db.Delete(&list).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "list deleted"})
	}
}

func updateList(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var list models.List
		if err := db.First(&list, "id = ?", c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "list not found"})
			return
		}

		var input struct {
			Name        *string `json:"name"`
			Description *string `json:"description"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if input.Name != nil {
			list.Name = *input.Name
		}
		if input.Description != nil {
			list.Description = *input.Description
		}

		if err := db.Save(&list).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, list)
	}
}

func createList(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var list models.List
		if err := c.ShouldBindJSON(&list); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := db.Create(&list).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, list)
	}
}

func getLists(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var lists []models.List
		if err := db.Find(&lists).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, lists)
	}
}

func getList(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var list models.List
		if err := db.First(&list, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "list not found"})
			return
		}

		c.JSON(http.StatusOK, list)
	}
}

func RegisterListRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	lists := rg.Group("/lists")

	lists.GET("", getLists(db))
	lists.GET("/:id", getList(db))

	lists.POST("", createList(db))
	lists.POST("/:id", updateList(db))
	lists.DELETE("/:id", deleteList(db))
}
