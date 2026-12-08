package models

import (
	"encoding/json"
)

type Notification struct {
	ID			uint		`validator:"required" gorm:"primaryKey"`
	Type		string		`validator:"required" gorm:"type"`
	Text		string		`validator:"required" gorm:"text"`
	UserID		uint		`json:"-" gorm:"user_id"`
	New			bool		`validator:"required" gorm:"new"`
	DestChatId	*uint		`json:"-" gorm:"dest_chat_id"`
	DestUserId	*uint		`json:"-" gorm:"dest_user_id"`
	DestID		*uint		`json:"destination_id,omitempty" gorm:"-"`
	DestUser	*string		`json:"destination_user,omitempty" gorm:"-"`
}

func (Notification) TableName() string {
	return "notifications"
}

func NewNotification(t string, text string, userID uint, destChatID *uint, destUserID *uint) Notification {
	return Notification{
		Type: t,
		Text: text,
		UserID: userID,
		New: true,
		DestChatId: destChatID,
		DestUserId: destUserID,
	}
}

func (n Notification) MarshalJSON() ([]byte, error) {
	type Alias Notification
	if n.DestChatId != nil {
		n.DestID = n.DestChatId
	}
	if n.DestUserId != nil {
		// Por ahora no implementamos esto así que este dolor de cabeza lo reservo para otro momento jeje
	}
	return json.Marshal(&struct {
		InfoType		string	`json:"infoType"`
		*Alias
	}{
		InfoType: "notification",
		Alias: (*Alias)(&n),
	})
}

