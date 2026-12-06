package routes

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	maxBodyBytes         = 1 << 20 // 1 MiB
	maxNameLength        = 200
	maxDescriptionLength = 5000
)

var hexColorPattern = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// maxBodyMiddleware caps the size of request bodies so a single request can't
// exhaust memory. Handlers see the limit as a read error while decoding.
func maxBodyMiddleware(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

// respondInternalError logs the real error server-side and returns a generic
// message so database internals never reach the client.
func respondInternalError(c *gin.Context, err error) {
	log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}

// respondLookupError maps "record not found" to 404 and everything else to 500.
func respondLookupError(c *gin.Context, err error, notFoundMessage string) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": notFoundMessage})
		return
	}
	respondInternalError(c, err)
}

func respondBadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": message})
}

// isUniqueViolation reports whether err came from a UNIQUE constraint. Both
// SQLite drivers in use report this in the error text.
func isUniqueViolation(err error) bool {
	return errors.Is(err, gorm.ErrDuplicatedKey) ||
		strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// bindJSON decodes the request body into dst and writes the error response
// itself when decoding fails.
func bindJSON(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	if err == nil {
		return true
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
		return false
	}

	respondBadRequest(c, "invalid request body")
	return false
}

func validateRequiredName(field, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return field + " is required"
	}
	if utf8.RuneCountInString(value) > maxNameLength {
		return field + " must be at most 200 characters"
	}
	return ""
}

func validateDescription(value string) string {
	if utf8.RuneCountInString(value) > maxDescriptionLength {
		return "description must be at most 5000 characters"
	}
	return ""
}

// validateColor accepts an empty value (color is optional) or a hex color
// such as #FFF, #FF8800 or #FF8800CC.
func validateColor(value string) string {
	if value == "" || hexColorPattern.MatchString(value) {
		return ""
	}
	return "color must be a hex value such as #FF0000"
}

// firstError returns the first non-empty message, or "" if all are empty.
func firstError(messages ...string) string {
	for _, m := range messages {
		if m != "" {
			return m
		}
	}
	return ""
}
