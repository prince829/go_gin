package config

import (
	"fmt"
	user "go-gin-api/modules/user/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var PostgresDB *gorm.DB

func InitDB() {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", AppConfig.DB.host, AppConfig.DB.username, AppConfig.DB.password, AppConfig.DB.name, AppConfig.DB.port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database")
	}
	// Migrate the schema
	err = db.AutoMigrate(&user.UserModel{})
	if err != nil {
		log.Fatal("Auto migration failed")
	}
	PostgresDB = db
	log.Println("Database connected successfully")
}
