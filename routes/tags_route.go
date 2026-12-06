package routes

import (
	"net/http"
	"strings"
	"todoAPI/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const tagNameTakenMessage = "a tag with that name already exists"

func deleteTag(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tag models.Tag
		if err := db.WithContext(c.Request.Context()).First(&tag, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "tag not found")
			return
		}

		err := db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec("DELETE FROM task_tags WHERE tag_id = ?", tag.ID).Error; err != nil {
				return err
			}
			return tx.Delete(&tag).Error
		})
		if err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "tag deleted"})
	}
}

func updateTag(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tag models.Tag
		if err := db.WithContext(c.Request.Context()).First(&tag, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "tag not found")
			return
		}

		var input struct {
			Name  *string `json:"name"`
			Color *string `json:"color"`
		}
		if !bindJSON(c, &input) {
			return
		}

		if input.Name != nil {
			if msg := validateRequiredName("name", *input.Name); msg != "" {
				respondBadRequest(c, msg)
				return
			}
			tag.Name = strings.TrimSpace(*input.Name)
		}

		if input.Color != nil {
			if msg := validateColor(*input.Color); msg != "" {
				respondBadRequest(c, msg)
				return
			}
			tag.Color = *input.Color
		}

		if err := db.WithContext(c.Request.Context()).Save(&tag).Error; err != nil {
			if isUniqueViolation(err) {
				c.JSON(http.StatusConflict, gin.H{"error": tagNameTakenMessage})
				return
			}
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, tag)
	}
}

func createTag(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Name  string `json:"name"`
			Color string `json:"color"`
		}
		if !bindJSON(c, &input) {
			return
		}

		if msg := firstError(
			validateRequiredName("name", input.Name),
			validateColor(input.Color),
		); msg != "" {
			respondBadRequest(c, msg)
			return
		}

		tag := models.Tag{Name: strings.TrimSpace(input.Name), Color: input.Color}
		if err := db.WithContext(c.Request.Context()).Create(&tag).Error; err != nil {
			if isUniqueViolation(err) {
				c.JSON(http.StatusConflict, gin.H{"error": tagNameTakenMessage})
				return
			}
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusCreated, tag)
	}
}

func getTags(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tags []models.Tag
		if err := db.WithContext(c.Request.Context()).Find(&tags).Error; err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, tags)
	}
}

func getTag(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tag models.Tag
		if err := db.WithContext(c.Request.Context()).First(&tag, "id = ?", c.Param("id")).Error; err != nil {
			respondLookupError(c, err, "tag not found")
			return
		}

		c.JSON(http.StatusOK, tag)
	}
}

func RegisterTagRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	tags := rg.Group("/tags")

	tags.GET("", getTags(db))
	tags.GET("/:id", getTag(db))

	tags.POST("", createTag(db))
	tags.PATCH("/:id", updateTag(db))
	tags.DELETE("/:id", deleteTag(db))
}
