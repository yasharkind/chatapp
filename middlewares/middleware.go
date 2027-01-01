package middlewares

import (
	"chatapp/base/appconfig"
	"net/http"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func CorsMiddleware(config *appconfig.Config) gin.HandlerFunc {
	_cors_config := cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://127.0.0.1:3000",
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	if config.Server.Prod {
		if config.Server.TLS {
			_cors_config.AllowOrigins = []string{"https://touhou.ir"}
		} else {
			_cors_config.AllowOrigins = []string{"http://touhou.ir"}
		}
	}
	return cors.New(_cors_config)
}

func RateLimiter(max int) gin.HandlerFunc {
	type client struct {
		limiter *rate.Limiter
	}

	var (
		mu      sync.Mutex
		clients = make(map[string]*client)
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		if _, exists := clients[ip]; !exists {
			// Allow {max} requests per second with a burst of {2*max}
			clients[ip] = &client{limiter: rate.NewLimiter(rate.Limit(max), 2*max)}
		}
		cl := clients[ip]
		mu.Unlock()

		if !cl.limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}

		c.Next()
	}
}
