package telegram

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"

	"sync"

	"github.com/gin-gonic/gin"

	"github.com/EvtushenkoN/golang-demo/internal/message"
)

const (
	secretHeader   = "X-Telegram-Bot-Api-Secret-Token"
	processTimeout = 60 * time.Second // one update: search + LLM + send
	sendTimeout    = 10 * time.Second // error reply after the main context expired

	errorText = "Что-то пошло не так, попробуй ещё раз."
	busyText  = "Матрица перегружена, попробуй через минуту."
)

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
	client  *Client

	sem chan struct{}  // limits updates processed at the same time
	wg  sync.WaitGroup // tracks goroutines for graceful shutdown
}

func NewWebhook(logger *slog.Logger, secret string, handler Handler, client *Client, maxConcurrent int) *Webhook {
	return &Webhook{
		logger:  logger,
		secret:  secret,
		handler: handler,
		client:  client,
		sem:     make(chan struct{}, maxConcurrent),
	}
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

	if err := c.ShouldBindJSON(&u); err != nil {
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

	select {
	case wh.sem <- struct{}{}:
	default:
		log.Warn("busy, update rejected", "slots", cap(wh.sem))
		wh.replyInBody(c, log, message.Outgoing{Address: msg.Address, Text: busyText})
		return
	}

	// msg is a value copy: the goroutine must not touch c, gin reuses it.
	wh.wg.Add(1)
	go wh.process(log, msg)

	c.Status(http.StatusOK)

}

// process runs in its own goroutine: calls the core and sends the replies.
func (wh *Webhook) process(log *slog.Logger, msg message.Incoming) {
	defer wh.wg.Done()
	defer func() { <-wh.sem }() // free the slot

	defer func() {
		if r := recover(); r != nil {
			log.Error("panic while processing update", "panic", r)
			wh.sendError(log, msg.Address)
		}
	}()

	// Not the request context: it is cancelled as soon as handle returns.
	ctx, cancel := context.WithTimeout(context.Background(), processTimeout)
	defer cancel()

	if err := wh.sendAction(ctx, msg.Address, "typing"); err != nil {
		log.Debug("chat action failed", "err", err) // cosmetic, not worth an error
	}

	replies, err := wh.handler.Handle(ctx, msg)
	if err != nil {
		log.Error("handle message", "err", err)
		wh.sendError(log, msg.Address)
		return
	}

	for _, out := range replies {
		if err := wh.send(ctx, out); err != nil {
			log.Error("send reply", "err", err)
			return
		}
	}
	log.Info("update processed", "replies", len(replies))
}

// sendError uses a fresh context: the main one may have already timed out.
func (wh *Webhook) sendError(log *slog.Logger, addr message.Address) {
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	if err := wh.send(ctx, message.Outgoing{Address: addr, Text: errorText}); err != nil {
		log.Error("send error reply", "err", err)
	}
}

func (wh *Webhook) send(ctx context.Context, out message.Outgoing) error {
	chatID, threadID, err := parseAddress(out.Address)
	if err != nil {
		return err
	}
	return wh.client.SendMessage(ctx, chatID, threadID, out.Text)
}

func (wh *Webhook) sendAction(ctx context.Context, addr message.Address, action string) error {
	chatID, threadID, err := parseAddress(addr)
	if err != nil {
		return err
	}
	return wh.client.SendChatAction(ctx, chatID, threadID, action)
}

func (wh *Webhook) replyInBody(c *gin.Context, log *slog.Logger, out message.Outgoing) {
	body, err := toSendMessage(out)
	if err != nil {
		log.Error("build reply", "err", err)
		c.Status(http.StatusOK)
		return
	}
	c.JSON(http.StatusOK, body)
}

// Wait waits for updates still being processed, but no longer than ctx allows.
// Call it after the HTTP server has stopped accepting requests.
func (wh *Webhook) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		wh.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}