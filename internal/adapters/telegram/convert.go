package telegram

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/EvtushenkoN/golang-demo/internal/message"
)

// toIncoming translates a Telegram update into the internal format.
// Returns false for updates we don't handle: no message, no text,
// no sender, or a message from another bot.
func toIncoming(u Update) (message.Incoming, bool) {
	m := u.Message
	if m == nil || m.Text == "" || m.From == nil || m.From.IsBot {
		return message.Incoming{}, false
	}
	addr := message.Address{
		Platform: message.Telegram,
		ChatID:   strconv.FormatInt(m.Chat.ID, 10),
	}
	if m.IsTopicMessage {
		addr.MessageThreadID = strconv.FormatInt(m.MessageThreadID, 10)
	}
	return message.Incoming{
		ID:      strconv.FormatInt(m.MessageID, 10),
		Address: addr,
		From: message.User{
			ID:   strconv.FormatInt(m.From.ID, 10),
			Name: displayName(*m.From),
		},
		Text:   m.Text,
		SentAt: time.Unix(m.Date, 0).UTC(),
	}, true
}

// parseAddress turns an internal address back into Telegram ids.
func parseAddress(a message.Address) (chatID, threadID int64, err error) {
	if a.Platform != message.Telegram {
		return 0, 0, fmt.Errorf("not a telegram address: %q", a.Platform)
	}
	chatID, err = strconv.ParseInt(a.ChatID, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("bad chat id %q: %w", a.ChatID, err)
	}
	if a.MessageThreadID != "" {
		threadID, err = strconv.ParseInt(a.MessageThreadID, 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("bad thread id %q: %w", a.MessageThreadID, err)
		}
	}
	return chatID, threadID, nil
}

// toSendMessage translates an internal reply into a Telegram method call.
func toSendMessage(out message.Outgoing) (sendMessage, error) {
	if out.Address.Platform != message.Telegram {
		return sendMessage{}, fmt.Errorf("not a telegram address: %q", out.Address.Platform)
	}
	chatID, err := strconv.ParseInt(out.Address.ChatID, 10, 64)

	if err != nil {
		return sendMessage{}, fmt.Errorf("bad chat id %q: %w", out.Address.ChatID, err)
	}
	sm := sendMessage{Method: "sendMessage", ChatID: chatID, Text: out.Text}
	if out.Address.MessageThreadID != "" {
		MessageThreadID, err := strconv.ParseInt(out.Address.MessageThreadID, 10, 64)
		if err != nil {
			return sendMessage{}, fmt.Errorf("bad thread id: %w", err)
		}
		sm.MessageThreadID = MessageThreadID
	}
	return sm, nil
}

// displayName prefers the real name; username is optional in Telegram.
func displayName(u User) string {
	if name := strings.TrimSpace(u.FirstName + " " + u.LastName); name != "" {
		return name
	}
	return u.Username
}
