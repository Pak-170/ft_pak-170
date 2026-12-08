package Notification

import (
	"context"
	"fmt"
	"go_pakito/Session"
	"go_pakito/dbp"
	"go_pakito/models"

	"gorm.io/gorm"

	"log"
)

type notification interface{
	Notify(s *session.Session) error
}


type NewChat struct{
	Chat	*models.Chat
}

func notifySession[T any](s *session.Session, recvChan chan T, send T) {
	select {
	case recvChan <- send:
	default:
		s.CloseSession()
	}
}

func (n *NewChat)Notify(ctx context.Context, db *gorm.DB, activeSessions map[uint64]session.Session) error {
	users, err := dbp.SelectUsersOfChat(ctx, db, n.Chat.ID)
	if err != nil {
		return err
	}

	for _, user := range users {

		if n.Chat.Owner != user.ID {
			notif := models.NewNotification("chat", "New chat", user.ID, &n.Chat.ID, nil)
			err = dbp.InsertAny(ctx, db, &notif)
			if err != nil {
				return err
			}
		}

		sessions, err := dbp.SelectAnyWhere[models.Session](ctx, db, "user_id = ?", user.ID)
		if err != nil {
			return err
		}

		for _, sessionDB := range sessions {
			session, exists := activeSessions[sessionDB.ID]
			if exists == true {
				notifySession(&session, session.SendChatInfo, n.Chat)
			}
		}
	}
	return err
}


type NewMsg struct{
	Msg	*models.ChatView
}
func (n *NewMsg)Notify(ctx context.Context, db *gorm.DB, activeSessions map[uint64]session.Session) error {
	users, err := dbp.SelectUsersOfChat(ctx, db, n.Msg.ChatID)
	if err != nil {
		return err
	}

	for _, user := range users {

		if user.Username != n.Msg.Username {
			notif := models.NewNotification("msg",
				fmt.Sprintf("%v, tienes nuevos mensajes.", user.Username), user.ID, nil, nil)
			oldNotif, err := dbp.SelectAnyWhere[models.Notification](ctx, db,
				"type = 'msg' AND user_id = ?", user.ID)
			if err != nil {
				return err
			}
	
			switch len(oldNotif) {
			case 0:
				err = dbp.InsertAny(ctx, db, &notif)
			case 1:
				_, err = dbp.UpdateOne(ctx, db, oldNotif[0].ID, "new", true)
			default:
				log.Println("Por qué hemos entrado en el default de las notifications??")
			}
			if err != nil {
				return err
			}
		}


		sessions, err := dbp.SelectAnyWhere[models.Session](ctx, db, "user_id = ?", user.ID)
		if err != nil {
			return err
		}
		for _, sessionDB := range sessions {
			session, exists := activeSessions[sessionDB.ID]
			if exists == true && session.GetHashedToken() != n.Msg.SenderHashToken {
				notifySession(&session, session.SendMsg, n.Msg)
			}
		}
	}
	return err
}


