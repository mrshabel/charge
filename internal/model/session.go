package model

import "github.com/google/uuid"

type Session struct {
	Model

	UserID    uuid.UUID    `json:"userId"`
	AccountID string       `json:"accountId"`
	PaymentID uuid.UUID    `json:"paymentId"`
	State     SessionState `json:"state" gorm:"type:varchar(50);default:'idle'"`
	Recipient string       `json:"recipient" gorm:"type:varchar(13)"`
	Reference string       `json:"reference" gorm:"uniqueIndex"`

	User    User    `json:"user" gorm:"foreignKey:UserID"`
	Payment Payment `json:"payment" gorm:"foreignKey:PaymentID"`
}

type SessionState string

const (
	IdleSession          SessionState = "idle"
	AwaitingConfirmation SessionState = "awaiting_confirmation"
	CompletedSession     SessionState = "completed"
)
