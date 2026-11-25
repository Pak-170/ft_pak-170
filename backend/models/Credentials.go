package models

type Credentials struct {
	Username string  `validate:"required" json:"username" form:"username"`
	Password string  `validate:"required" json:"password" form:"password"`
	Alias    *string `json:"alias" form:"alias"`
}
