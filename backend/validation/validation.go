package validation

import (
	"errors"
	"go_pakito/models"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/websocket"
)

var v *validator.Validate = validator.New(validator.WithRequiredStructEnabled())

func IsValidMsg(msg *models.ChatView, err error) (int, string){
	if err != nil {
		if websocket.IsCloseError(err, websocket.CloseGoingAway) {
			return websocket.CloseNormalClosure, "Bye!"
		} else {
			return websocket.CloseInvalidFramePayloadData, err.Error()
		}
	}
	if v.Struct(msg) != nil {
		return websocket.ClosePolicyViolation, "Invalid JSON"
	}
	return 0, ""
}

func IsValidChat(chat *models.CreateChatData) error{
	var err error
	if err = IsValidJSON(chat); err != nil {
		return err
	}
	if chat.Name == "" && len(chat.UserIDs) != 1 {
		return errors.New("Invalid JSON")
	}
	return err
}

func IsValidJSON[T any](t *T) error{
	return v.Struct(t)
}