package httpserver

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Check is a readiness check (e.g. a database ping).
type Check struct {
	Name string
	Fn   func(context.Context) error
}

const readinessTimeout = 2 * time.Second

func livez(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }

func readyz(checks []Check) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), readinessTimeout)
		defer cancel()
		var failed []string
		for _, ch := range checks {
			if err := ch.Fn(ctx); err != nil {
				failed = append(failed, ch.Name)
			}
		}
		if len(failed) > 0 {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable", "failed": failed})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}
