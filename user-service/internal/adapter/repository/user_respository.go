package repository

import (
	"context"
	"errors"
	"github.com/labstack/gommon/log"
	"gorm.io/gorm"
	"user-service/internal/core/domain/entity"
	"user-service/internal/core/domain/model"
)

type UserRepositoryInterface interface {
	GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error)
}

type UserRepository struct {
	db *gorm.DB
}

func (u UserRepository) GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error) {
	//TODO implement me
	modelUser := model.User{}

	if err := u.db.Where("email = ? AND is_verified = ?", email, true).
		Preload("Roles").First(&modelUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Infof("[User-Repository] GetUserByEmail : user not found")
			return nil, err
		}
		log.Errorf("[User-Repository] GetUserByEmail : %v", err)
		return nil, err
	}
	return &entity.UserEntity{
		ID:         modelUser.ID,
		Name:       modelUser.Name,
		Email:      email,
		Password:   modelUser.Password,
		RoleName:   modelUser.Roles[0].Name,
		Address:    modelUser.Address,
		Lat:        modelUser.Lat,
		Lng:        modelUser.Lng,
		Phone:      modelUser.Phone,
		Photo:      modelUser.Phone,
		IsVerified: modelUser.IsVerified,
	}, nil
}

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &UserRepository{db: db}
}
