package routes

import (
	"net/http"
	"strings"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type listInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
}

func deleteList(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var list models.List
		if err := db.WithContext(c.Request.Context()).First(&list, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "list not found")
			return
		}

		// With ?include_tasks=true the list's tasks are deleted too. Otherwise
		// they are detached (list_id = 0) so nothing points at a missing list.
		includeTasks := c.Query("include_tasks") == "true"

		err := db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			if includeTasks {
				if err := deleteTasksWhere(tx, "list_id = ?", list.ID); err != nil {
					return err
				}
			} else {
				if err := tx.Model(&models.Task{}).
					Where("list_id = ?", list.ID).
					Update("list_id", 0).Error; err != nil {
					return err
				}
			}

			return tx.Delete(&list).Error
		})
		if err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "list deleted"})
	}
}

func updateList(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var list models.List
		if err := db.WithContext(c.Request.Context()).First(&list, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "list not found")
			return
		}

		var input struct {
			Name        *string `json:"name"`
			Description *string `json:"description"`
			Color       *string `json:"color"`
		}
		if !bindJSON(c, &input) {
			return
		}

		if input.Name != nil {
			if msg := validateRequiredName("name", *input.Name); msg != "" {
				respondBadRequest(c, msg)
				return
			}
			list.Name = strings.TrimSpace(*input.Name)
		}
		if input.Description != nil {
			if msg := validateDescription(*input.Description); msg != "" {
				respondBadRequest(c, msg)
				return
			}
			list.Description = *input.Description
		}
		if input.Color != nil {
			if msg := validateColor(*input.Color); msg != "" {
				respondBadRequest(c, msg)
				return
			}
			list.Color = *input.Color
		}

		if err := db.WithContext(c.Request.Context()).Save(&list).Error; err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, list)
	}
}

func createList(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input listInput
		if !bindJSON(c, &input) {
			return
		}

		if msg := firstError(
			validateRequiredName("name", input.Name),
			validateDescription(input.Description),
			validateColor(input.Color),
		); msg != "" {
			respondBadRequest(c, msg)
			return
		}

		list := models.List{
			Name:        strings.TrimSpace(input.Name),
			Description: input.Description,
			Color:       input.Color,
		}
		if err := db.WithContext(c.Request.Context()).Create(&list).Error; err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusCreated, list)
	}
}

func getLists(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var lists []models.List
		if err := db.WithContext(c.Request.Context()).Find(&lists).Error; err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, lists)
	}
}

func getList(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var list models.List
		if err := db.WithContext(c.Request.Context()).First(&list, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "list not found")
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
