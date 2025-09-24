package seeds

import (
	"gorm.io/gorm"
	"log"
	"user-service/internal/core/domain/model"
	"user-service/utils/conv"
)

func SeedAdmin(db *gorm.DB) {
	bytes, err := conv.HashPassword("password")
	if err != nil {
		log.Fatalf("hash password err: %v", err.Error(), err)

	}

	modelRole := model.Role{}
	err = db.Where("name = ?", "Super Admin").First(&modelRole).Error
	if err != nil {
		log.Fatalf("error getting role: %v", err.Error(), err)
	}

	admin := model.User{
		Name:       "Super Admin",
		Email:      "super@gmail.com",
		Password:   bytes,
		Address:    "jln Alamat",
		IsVerified: true,
		Roles:      []model.Role{modelRole},
	}

	if err := db.FirstOrCreate(&admin, model.User{Email: "super@gmail.com"}).Error; err != nil {
		log.Fatalf("error creating user: %v", err)
	} else {
		log.Printf("Admin %s created", admin.Name)
	}
}
