package service

import (
	"charge/internal/db"
	"charge/internal/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

type SessionService struct {
	db *db.DB
}

func NewSessionService(db *db.DB) *SessionService {
	return &SessionService{
		db: db,
	}
}

// crud ops on Session model

func (s *SessionService) CreateSession(Session *model.Session) (*model.Session, error) {
	if err := s.db.Create(&Session).Error; err != nil {
		return nil, err
	}
	return Session, nil
}

// GetCurrentSessionByAccountID retrieves the current active session in the last 3 minutes
func (s *SessionService) GetCurrentSessionByAccountID(accountID string) (*model.Session, error) {
	var session model.Session
	windowDeadline := time.Now().Add(-3 * time.Minute)
	if err := s.db.Where("account_id = ? AND state = ? AND created_at > ?", accountID, model.AwaitingConfirmation, windowDeadline).Preload("User").Preload("Payment").First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (s *SessionService) GetSessionByReference(reference string) (*model.Session, error) {
	var session model.Session
	err := s.db.Where("reference = ?", reference).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (s *SessionService) GetAllSessionsByUserID(userID uuid.UUID) ([]model.Session, error) {
	var sessions []model.Session
	if err := s.db.Where("user_id = ?", userID).Preload("User").Preload("Payment").Find(&sessions).Error; err != nil {
		return nil, err
	}

	return sessions, nil
}

func (s *SessionService) GetAllSessions(skip int, limit int) ([]model.Session, int64, error) {
	var totalCount int64
	var sessions []model.Session

	// get total count
	if err := s.db.Model(&model.Session{}).Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	// get paginated records with user preloaded
	if err := s.db.Preload("User").Preload("Payment").
		Limit(limit).
		Offset(skip).
		Order("created_at desc").
		Find(&sessions).Error; err != nil {
		return nil, 0, err
	}

	return sessions, totalCount, nil
}

func (s *SessionService) UpdateSessionStatus(id uuid.UUID, status model.SessionState) (*model.Session, error) {
	var updated model.Session
	if err := s.db.Model(&model.Session{}).
		Where("id = ?", id).
		Clauses(clause.Returning{}).
		Update("state", status).Scan(&updated).Error; err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *SessionService) DeleteSession(id uuid.UUID) error {
	return s.db.Delete(&model.Session{}, id).Error
}

// HasActiveSession checks if the account has a current active session
func (s *SessionService) HasActiveSession(accountID string) (bool, error) {
	var count int64
	err := s.db.Model(&model.Session{}).
		Where("account_id = ? AND status != ?", accountID, model.IdleSession).
		Count(&count).Error
	return count > 0, err
}
