package httpapi

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const secretHeader = "X-Telegram-Bot-Api-Secret-Token"

type handler struct {
	logger *slog.Logger
	secret string
}

func NewRouter(logger *slog.Logger, secret string) *gin.Engine {
	h := &handler{logger: logger, secret: secret}

	r := gin.New()
	r.Use(gin.Recovery(), h.requestLogger)

	r.GET("/", h.health)
	r.GET("/healthz", h.health)
	r.POST("/webhook", h.requireSecret, h.webhook)

	return r
}

func (h *handler) health(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}

func (h *handler) requireSecret(c *gin.Context) {
	got := c.GetHeader(secretHeader)
	if subtle.ConstantTimeCompare([]byte(got), []byte(h.secret)) != 1 {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	c.Next()
}

func (h *handler) requestLogger(c *gin.Context) {
	start := time.Now()
	c.Next()
	h.logger.Info("http request",
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", c.Writer.Status(),
		"duration", time.Since(start),
	)
}