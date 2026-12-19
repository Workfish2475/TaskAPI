package routes

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

func RateLimiter() gin.HandlerFunc {
	type client struct {
		limiter  *rate.Limiter
		lastSeen time.Time
	}

	rateLimit := 10
	if val, err := strconv.Atoi(os.Getenv("RATE_LIMIT")); err == nil {
		rateLimit = val
	}

	burstLimit := 20
	if val, err := strconv.Atoi(os.Getenv("BURST_LIMIT")); err == nil {
		burstLimit = val
	}

	clientLimit := 10
	if val, err := strconv.Atoi(os.Getenv("clientLimit")); err == nil {
		clientLimit = val
	}

	var (
		mu      sync.Mutex
		clients = make(map[string]*client)
	)

	const maxIdle = 10 * time.Minute

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()

		if len(clients) > clientLimit {
			for k := range clients {
				if now.Sub(clients[k].lastSeen) > maxIdle {
					delete(clients, k)
				}
			}
		}

		if _, exists := clients[ip]; !exists {
			clients[ip] = &client{limiter: rate.NewLimiter(rate.Limit(rateLimit), burstLimit)}
		}
		cl := clients[ip]
		cl.lastSeen = now
		mu.Unlock()

		if !cl.limiter.Allow() {
			c.Header("X-RateLimit-Limit", strconv.Itoa(rateLimit))
			c.Header("X-RateLimit-Burst", strconv.Itoa(burstLimit))
			c.Header("X-RateLimit-Remaining", "0")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}

		remaining := max(0, int(cl.limiter.Tokens()))
		c.Header("X-RateLimit-Limit", strconv.Itoa(rateLimit))
		c.Header("X-RateLimit-Burst", strconv.Itoa(burstLimit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Next()
	}
}

func tokenAuthMiddleware() gin.HandlerFunc {

	expectedToken := os.Getenv("API_TOKEN")

	return func(c *gin.Context) {
		if expectedToken == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "auth not configured"})
			return
		}

		authHeader := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		providedToken := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
		if providedToken == "" ||
			subtle.ConstantTimeCompare([]byte(providedToken), []byte(expectedToken)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		c.Next()
	}
}

func authedHealthCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"authed endpoint status": "ok"})
	}
}

func ValidateConfig() error {
	if os.Getenv("API_TOKEN") == "" {
		return errors.New("API_TOKEN must be set")
	}
	return nil
}

func ConfigureClientIP(r *gin.Engine) error {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TRUSTED_PLATFORM"))) {
	case "":
		r.TrustedPlatform = ""
	case "fly":
		r.TrustedPlatform = gin.PlatformFlyIO
	case "cloudflare":
		r.TrustedPlatform = gin.PlatformCloudflare
	default:
		return errors.New("TRUSTED_PLATFORM must be one of: fly, cloudflare")
	}

	var proxies []string
	for _, p := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			proxies = append(proxies, p)
		}
	}

	return r.SetTrustedProxies(proxies)
}

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {

	api := r.Group("/api")
	api.Use(RateLimiter(), tokenAuthMiddleware())

	api.GET("health-check", authedHealthCheck())

	RegisterTagRoutes(api, db)
	RegisterListRoutes(api, db)
	RegisterTaskRoutes(api, db)
	RegisterMetricsRoutes(api, db)
	RegisterServiceRoutes(api, db)
}
