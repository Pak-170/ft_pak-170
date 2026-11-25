package models



type Notification struct {
	ID			uint		`validator:"required" gorm:"primaryKey"`
	Type		string		`validator:"required" gorm:"type"`
	Text		string		`validator:"required" gorm:"text"`
	UserID		uint		`json:"-" gorm:"user_id"`
	New			bool		`validator:"required" gorm:"new"`
	DestChatId	*uint		`json:"-" gorm:"dest_chat_id"`
	DestUserId	*uint		`json:"-" gorm:"dest_user_id"`
	DestID		*uint		`json:"destination_id" gorm:"-"`
	DestUser	*string		`json:"destination_user" gorm:"-"`
	//Time		*time.Time	`validator:"required" gorm:"time"`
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

/* func (n Notification) MarshalJSON() ([]byte, error) {
	type Alias Notification
	return json.Marshal(&struct {
		InfoType		string	`json:"infoType"`
		*Alias
	}{
		InfoType: "chat",
		Alias: (*Alias)(&n),
	})
} */

// func (n *Notification) UnmarshalJSON(b []byte) (error) {
// 	if err := json.Unmarshal(b, n); err != nil {
// 		return err
// 	}
// 	if n.DestID != "" {

// 	}
// 	return nil
// }
