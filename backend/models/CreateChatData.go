package models

/* type CreateChatData struct {
	InfoType	string	`validate:"required" json:"infoType"`
	Name		string	`json:"name"`
	ChatType	string	`validate:"required" json:"type"`
	UserIDs		[]uint	`validate:"required" json:"userIDs"`
} */

type CreateChatData struct {
	InfoType	string	`validate:"required,eq=chat" json:"infoType"`
	Name		string	`json:"name"`
	ChatType	string	`validate:"required,oneof='group' 'individual'" json:"type"`
	UserIDs		[]uint	`validate:"required" json:"userIDs"`
}