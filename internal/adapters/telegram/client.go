package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const defaultBaseURL = "https://api.telegram.org"

// Client calls the Telegram Bot API. Safe for concurrent use.
type Client struct {
	http    *http.Client
	baseURL string
	token   string
}

func NewClient(token string) *Client {
	return &Client{
		http:    &http.Client{Timeout: 15 * time.Second},
		baseURL: defaultBaseURL,
		token:   token,
	}
}

// apiResponse is the envelope of every Bot API response.
type apiResponse struct {
	OK          bool   `json:"ok"`
	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`
	Parameters  struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

type sendMessageParams struct {
	ChatID          int64  `json:"chat_id"`
	MessageThreadID int64  `json:"message_thread_id,omitempty"`
	Text            string `json:"text"`
}

type chatActionParams struct {
	ChatID          int64  `json:"chat_id"`
	MessageThreadID int64  `json:"message_thread_id,omitempty"`
	Action          string `json:"action"`
}

func (c *Client) SendMessage(ctx context.Context, chatID, threadID int64, text string) error {
	return c.call(ctx, "sendMessage", sendMessageParams{ChatID: chatID, MessageThreadID: threadID, Text: text})
}

// SendChatAction shows a status like "typing" for about 5 seconds.
func (c *Client) SendChatAction(ctx context.Context, chatID, threadID int64, action string) error {
	return c.call(ctx, "sendChatAction", chatActionParams{ChatID: chatID, MessageThreadID: threadID, Action: action})
}

// call sends a Bot API method. The token is part of the URL, so errors
// never include the URL: it would leak the token into logs.
func (c *Client) call(ctx context.Context, method string, params any) error {
	body, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("telegram %s: encode: %w", method, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/bot"+c.token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("telegram %s: build request", method) // don't wrap: may contain the URL
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // drop the URL with the token, keep the cause
		}
		return fmt.Errorf("telegram %s: send: %w", method, err)
	}
	defer resp.Body.Close()

	var out apiResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return fmt.Errorf("telegram %s: status %d, decode response: %w", method, resp.StatusCode, err)
	}
	if !out.OK {
		if out.Parameters.RetryAfter > 0 {
			return fmt.Errorf("telegram %s: %d %s (retry after %ds)", method, out.ErrorCode, out.Description, out.Parameters.RetryAfter)
		}
		return fmt.Errorf("telegram %s: %d %s", method, out.ErrorCode, out.Description)
	}
	return nil
}
