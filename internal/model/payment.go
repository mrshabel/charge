package model

import "github.com/google/uuid"

type Payment struct {
	Model

	UserID    uuid.UUID     `json:"userId"`
	Reference string        `json:"reference" gorm:"uniqueIndex"`
	Status    PaymentStatus `json:"status" gorm:"type:varchar(50)"`
	Amount    float64       `json:"amount"`
	Recipient string        `json:"recipient" gorm:"type:varchar(13)"`

	User User `json:"user" gorm:"foreignKey:UserID"`
}

type PaymentStatus string

const (
	InitiatedPayment PaymentStatus = "initiated"
	Success          PaymentStatus = "success"
	Failed           PaymentStatus = "failed"
)
