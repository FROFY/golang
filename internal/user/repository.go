package user

import (
	"context"

	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (s *UserRepo) Create(ctx context.Context, user *User) error {
	return s.db.WithContext(ctx).Create(user).Error
}

func (s *UserRepo) GetAll(ctx context.Context) ([]User, error) {
	var users []User
	err := s.db.WithContext(ctx).Find(&users).Error

	return users, err
}

func (s *UserRepo) GetByID(ctx context.Context, id uint) (User, error) {
	var user User
	err := s.db.WithContext(ctx).First(&user, id).Error

	return user, err
}

func (s *UserRepo) GetAllWithFilters(ctx context.Context, filter UserRequestFilter) ([]User, error) {
	var users []User

	q := s.db.WithContext(ctx).Model(&User{})

	err := q.Limit(filter.Limit).Offset(filter.Offset).Find(&users).Error

	return users, err
}
