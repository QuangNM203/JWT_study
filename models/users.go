package models

import (
	"awesomeProject/configs"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var DB = configs.ConnectMySQL()

type User struct {
	ID       int    `json:"id" gorm:"primaryKey; column:id"`
	Username string `json:"username" gorm:"unique; column:user_name"`
	Password string `json:"password" gorm:"column:password"`
}

func (user *User) TableName() string { return "user" }

func (user *User) Create() error {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	user.Password = string(hashedPassword)

	if err := DB.Create(&user).Error; err != nil {
		return fmt.Errorf("error MySQL Creating user: %v", err)
	}

	return nil
}

func CheckUserName(userName string) (*User, error) {
	user := User{}
	if err := DB.Where("user_name = ? ", userName).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid Username")
		}

		return nil, fmt.Errorf("error MySQL Finding user: %v", err)
	}

	return &user, nil
}

func CheckUserPassword(user *User, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return fmt.Errorf("invalid Password")
	}

	return nil
}

func GetUserbyUserId(userId string) (*User, error) {
	user := User{}
	if err := DB.Where("id = ? ", userId).First(&user).Error; err != nil {
		return nil, fmt.Errorf("error MySQL Finding user: %v", err)
	}

	return &user, nil
}
