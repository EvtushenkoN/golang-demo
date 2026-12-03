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
			Platform: 			message.Telegram,
			ChatID:   			strconv.FormatInt(m.Chat.ID, 10),
		}
	if m.IsTopicMessage {
		addr.MessageThreadID = strconv.FormatInt(m.MessageThreadID, 10)
	}
	return message.Incoming{
		ID: strconv.FormatInt(m.MessageID, 10),
		Address: addr,
		From: message.User{
			ID:   strconv.FormatInt(m.From.ID, 10),
			Name: displayName(*m.From),
		},
		Text:   m.Text,
		SentAt: time.Unix(m.Date, 0).UTC(),
	}, true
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
	sm := sendMessage{Method: "sendMessage", ChatID: chatID, Text: out.Text}, nil
	if out.Address.MessageThreadID != "" {
		MessageThreadID, err := strconv.ParseInt(out.Address.MessageThreadID, 10, 64)
		if err != nil {
			return sendMessage{}, fmt.Errorf("bad thread id %q: %w", out.Address.ChatID, out.Address.MessageThreadID, err)
		}
		sm.MessageThreadID = MessageThreadID
	}
	return sm
}

// displayName prefers the real name; username is optional in Telegram.
func displayName(u User) string {
	if name := strings.TrimSpace(u.FirstName + " " + u.LastName); name != "" {
		return name
	}
	return u.Username
}