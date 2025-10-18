package service

import (
	"charge/internal/db"
	"charge/internal/model"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

type PaymentService struct {
	db *db.DB
}

func NewPaymentService(db *db.DB) *PaymentService {
	return &PaymentService{
		db: db,
	}
}

func (s *PaymentService) CreatePayment(payment *model.Payment) (*model.Payment, error) {
	if err := s.db.Create(&payment).Error; err != nil {
		return nil, err
	}
	return payment, nil
}

func (s *PaymentService) GetPaymentByID(id uuid.UUID) (*model.Payment, error) {
	return s.getPaymentByField("id", id)
}

func (s *PaymentService) GetPaymentByReference(reference string) (*model.Payment, error) {
	return s.getPaymentByField("reference", reference)
}

func (s *PaymentService) GetPaymentsByUserID(userID uuid.UUID) ([]model.Payment, error) {
	var payments []model.Payment
	if err := s.db.Where("user_id = ?", userID).Find(&payments).Error; err != nil {
		return nil, err
	}
	return payments, nil
}

func (s *PaymentService) GetAllPayments(skip int, limit int) ([]model.Payment, int64, error) {
	var totalCount int64
	var payments []model.Payment

	// get total count
	if err := s.db.Model(&model.Payment{}).Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	// get paginated records with user
	if err := s.db.Preload("User").
		Limit(limit).
		Offset(skip).
		Order("created_at desc").
		Find(&payments).Error; err != nil {
		return nil, 0, err
	}

	return payments, totalCount, nil
}

func (s *PaymentService) UpdatePaymentStatus(reference string, status model.PaymentStatus) (*model.Payment, error) {
	var updated model.Payment
	if err := s.db.Model(&model.Payment{}).
		Where("reference = ?", reference).
		Clauses(clause.Returning{}).
		Update("status", status).Scan(&updated).Error; err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *PaymentService) GetPaymentsByStatus(status model.PaymentStatus) ([]model.Payment, error) {
	var payments []model.Payment
	if err := s.db.Where("status = ?", status).Find(&payments).Error; err != nil {
		return nil, err
	}
	return payments, nil
}

func (s *PaymentService) updatePaymentField(id uuid.UUID, field string, value any) (*model.Payment, error) {
	var updated model.Payment
	if err := s.db.Model(&model.Payment{}).
		Where("id = ?", id).
		Clauses(clause.Returning{}).
		Update(field, value).Scan(&updated).Error; err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *PaymentService) getPaymentByField(field string, value any) (*model.Payment, error) {
	var payment model.Payment
	if err := s.db.Preload("User").First(&payment, fmt.Sprintf("%s = ?", field), value).Error; err != nil {
		return nil, err
	}
	return &payment, nil
}
