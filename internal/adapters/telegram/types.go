package telegram

// Only the fields we use. Telegram sends many more; encoding/json ignores them.
// https://core.telegram.org/bots/api#update

type Update struct {
	UpdateID 		int64    	`json:"update_id"`
	Message  		*Message 	`json:"message"` // nil for other update types (edits, callbacks...)
}

type Message struct {
	MessageID 		int64  `json:"message_id"`
	IsTopicMessage  bool   `json:"is_topic_message"`
	MessageThreadID	int64	 `json:"message_thread_id"`
	From      		*User  `json:"from"` // nil for channel posts
	Chat      		Chat   `json:"chat"`
	Date      		int64  `json:"date"` // Unix seconds
	Text      		string `json:"text"`
}

type User struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"` // "private", "group", "supergroup", "channel"
}

// sendMessage is the method we return in the webhook response body.
// https://core.telegram.org/bots/api#making-requests-when-getting-updates
type sendMessage struct {
	Method 			string 	`json:"method"` // always "sendMessage"
	ChatID 			int64  	`json:"chat_id"`
	MessageThreadID int64 	`json:"message_thread_id,omitempty"`
	Text   			string 	`json:"text"`
}