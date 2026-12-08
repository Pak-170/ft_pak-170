package models

import (
	"time"
)


type Message struct {
	ID			uint `gorm:"primaryKey"`
	SenderID	uint
	ChatID		uint
	Msg			string
	Time		time.Time
}

func (Message) TableName() string {
	return "messages"
}

func NewMessage(senderID uint, chatID uint, msg string, sendTime time.Time) Message {
	return Message{
		SenderID: senderID,
		ChatID: chatID,
		Msg: msg,
		Time: sendTime,
	}
}