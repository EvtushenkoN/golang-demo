package telegram

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"encoding/json"

	"github.com/gin-gonic/gin"

	"github.com/EvtushenkoN/golang-demo/internal/message"
)

const secretHeader = "X-Telegram-Bot-Api-Secret-Token"

// Handler is what the webhook needs from the core. It is declared here,
// on the consumer side, so commands.Dispatcher satisfies it without
// either package importing the other.
type Handler interface {
	Handle(ctx context.Context, msg message.Incoming) ([]message.Outgoing, error)
}

// Webhook receives updates from Telegram and replies in the response body.
// Fields are set in NewWebhook and only read afterwards: methods run
// concurrently from many goroutines.
type Webhook struct {
	logger  *slog.Logger
	secret  string
	handler Handler
}

func NewWebhook(logger *slog.Logger, secret string, handler Handler) *Webhook {
	return &Webhook{logger: logger, secret: secret, handler: handler}
}

// Register mounts the webhook on a gin engine or route group.
func (wh *Webhook) Register(r gin.IRouter) {
	r.POST("/webhook", wh.requireSecret, wh.handle)
}

// requireSecret rejects requests that don't come from Telegram.
func (wh *Webhook) requireSecret(c *gin.Context) {
	got := c.GetHeader(secretHeader)
	if subtle.ConstantTimeCompare([]byte(got), []byte(wh.secret)) != 1 {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	c.Next()
}

// handle always answers 200: any other status makes Telegram redeliver the update.
func (wh *Webhook) handle(c *gin.Context) {
	var u Update
	/*
	if err := c.ShouldBindJSON(&u); err != nil {
		wh.logger.Warn("bad update", "err", err)
		c.Status(http.StatusOK)
		return
	}
	*/
	raw, err := c.GetRawData()
	if err != nil {
		wh.logger.Warn("bad update", "err", err)
		c.Status(http.StatusOK)
		return 
	}
	wh.logger.Info("raw update", "body", string(raw)) // временно

	if err := json.Unmarshal(raw, &u); err != nil {
		wh.logger.Warn("bad update", "err", err)
		c.Status(http.StatusOK)
		return
	}

	msg, ok := toIncoming(u)
	if !ok {
		c.Status(http.StatusOK) // not something we handle
		return
	}
	log := wh.logger.With("update_id", u.UpdateID, "chat_id", msg.Address.ChatID, "message_thread_id", msg.Address.MessageThreadID)

	// c.Request.Context(), not c: the core must not depend on gin.
	replies, err := wh.handler.Handle(c.Request.Context(), msg)
	if err != nil {
		log.Error("handle message", "err", err)
		replies = []message.Outgoing{{Address: msg.Address, Text: "Что-то пошло не так, попробуй ещё раз."}}
	}
	if len(replies) == 0 {
		c.Status(http.StatusOK)
		return
	}
	if len(replies) > 1 {
		// A webhook response carries one method call. More replies will
		// need telegram.Client.SendMessage.
		log.Warn("extra replies dropped", "count", len(replies)-1)
	}

	body, err := toSendMessage(replies[0])
	if err != nil {
		log.Error("build reply", "err", err)
		c.Status(http.StatusOK)
		return
	}
	log.Info("Message passed")
	c.JSON(http.StatusOK, body)
}