package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type handler struct {
	logger *slog.Logger
}

func NewRouter(logger *slog.Logger) *gin.Engine {
	h := &handler{logger: logger}

	r := gin.New()
	r.Use(gin.Recovery(), h.requestLogger)

	r.GET("/", h.health)
	r.GET("/healthz", h.health)

	return r
}

func (h *handler) health(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}

func (h *handler) requestLogger(c *gin.Context) {
	start := time.Now()
	c.Next()
	body, err := c.GetRawData()
	if err != nil {
		return
	}
	h.logger.Info("http request",
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", c.Writer.Status(),
		"duration", time.Since(start),
		"body", "raw", string(body),
	)
}