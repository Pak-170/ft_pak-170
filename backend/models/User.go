package models

import "encoding/json"

type User struct {
	ID				uint	`gorm:"primaryKey"`
	Username		string	`gorm:"username" json:"username"`
	Alias			*string	`gorm:"alias" json:"alias"`
	PasswordHash	string	`gorm:"password_hash" json:"-"`
	Avatar			*string `gorm:"column:avatar" json:"avatar"`
	TOTPSecret   *string `gorm:"column:totp_secret" json:"-"`
	TOTPEnabled  bool    `gorm:"column:totp_enabled" json:"totp_enabled"`
	TOTPLastStep *int64  `gorm:"column:totp_last_step" json:"-"`
}

func (User) TableName() string {
	return "users"
}

func (u User) MarshalJSON() ([]byte, error) {
	type Alias User
	return json.Marshal(&struct {
		InfoType		string	`json:"infoType"`
		*Alias
	}{
		InfoType: "chat",
		Alias: (*Alias)(&u),
	})
}