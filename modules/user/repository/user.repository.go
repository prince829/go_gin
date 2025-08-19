package repository

import (
	"errors"
	"go-gin-api/config"
	user "go-gin-api/modules/user/models"

	"gorm.io/gorm"
)

type UserRepository struct{}

func NewRepository() *UserRepository {
	return &UserRepository{}
}
func (r *UserRepository) CreateUser(u *user.UserModel) error {
	return config.PostgresDB.Create(u).Error
}

func (r *UserRepository) GetById(id uint) (*user.UserModel, error) {
	var u user.UserModel
	err := config.PostgresDB.First(u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}
func (r *UserRepository) GetByField(u *user.UserModel) (*user.UserModel, error) {
	var m user.UserModel
	err := config.PostgresDB.Where(u).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}
