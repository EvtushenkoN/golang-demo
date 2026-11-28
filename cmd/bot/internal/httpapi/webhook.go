package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *handler) webhook(c *gin.Context) {
	body, err := c.GetRawData()
	if err != nil {
		h.logger.Warn("read body", "err", err)
	} else {
		h.logger.Info("update received", "body", string(body))
	}

	// Always return 200 for now
	c.Status(http.StatusOK)
}