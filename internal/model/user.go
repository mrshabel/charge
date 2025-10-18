package model

type User struct {
	Model

	// whatsapp or telegram account id
	AccountID   string `json:"accountId" gorm:"uniqueIndex"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	PhoneNumber string `json:"phoneNumber"`
}

type RegisterUserReq struct {
	// whatsapp or telegram account id
	AccountID   string `json:"accountId"`
	Email       string `json:"email" binding:"required,email"`
	Username    string `json:"username" binding:"required,gte=5"`
	PhoneNumber string `json:"phoneNumber" binding:"required,eq=10"`
}

type UpdateUserReq struct {
	AccountID   string `json:"accountId" binding:"required"`
	Email       string `json:"email,omitempty"`
	Username    string `json:"username,omitempty"`
	PhoneNumber string `json:"phoneNumber,omitempty"`
}
