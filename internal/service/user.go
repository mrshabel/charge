package service

import (
	"charge/internal/db"
	"charge/internal/model"
	"fmt"

	"github.com/google/uuid"
)

type UserService struct {
	db *db.DB
}

func NewUserService(db *db.DB) *UserService {
	return &UserService{
		db: db,
	}
}

// crud ops on user model
func (s *UserService) CreateUser(user *model.User) (*model.User, error) {
	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetUserByID(id uuid.UUID) (*model.User, error) {
	return s.getUserByField("id", id)
}

func (s *UserService) GetUserByAccountID(accountID string) (*model.User, error) {
	return s.getUserByField("account_id", accountID)
}

func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	return s.getUserByField("email", email)
}

func (s *UserService) GetUserByUsername(username string) (*model.User, error) {
	return s.getUserByField("username", username)
}

func (s *UserService) GetAllUsers(skip int, limit int) ([]model.User, int64, error) {
	var totalCount int64
	var users []model.User

	// get total count with paginated records
	if err := s.db.Model(&model.User{}).Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	if err := s.db.Limit(limit).Offset(skip).Order("created_at desc").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, totalCount, nil
}

func (s *UserService) UpdateUserByAccountID(accountID string, user *model.User) (*model.User, error) {
	if err := s.db.Model(&model.User{}).Where("account_id = ?", accountID).
		Updates(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) getUserByField(field string, value any) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, fmt.Sprintf("%s = ?", field), value).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
