package configs

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
)

var JwtKey = []byte("my_secret_key")

func ConnectMySQL() *gorm.DB {
	dsn := "root:my-secret-pw@tcp(127.0.0.1:3306)/New_project?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal(err)
	}
	return db
}
