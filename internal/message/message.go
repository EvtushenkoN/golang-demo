package message

import "time"

type Platform string

const Telegram Platform = "telegram"

type Address struct {
	Platform 			Platform
	ChatID   			string
	MessageThreadID 	string
}

type User struct {
	ID   string
	Name string
}

type Incoming struct {
	ID      string 
	Address Address
	From    User
	Text    string
	SentAt  time.Time
}

type Outgoing struct {
	Address Address
	Text    string
}