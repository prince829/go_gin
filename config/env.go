package config

import (
	"log"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

// DBHost    string `validate:"required,hostname|ip"`
type Config struct {
	Port      string `validate:"required,numeric"`
	JWTSecret string `validate:"required,min=10"`
	DB        DBConfig
}

type DBConfig struct {
	host     string `validate:"required, hostname|ip"`
	port     string `validate:"required,numeric"`
	username string `validate:"required"`
	password string `validate:"required"`
	name     string `validate:"required"`
}

var AppConfig Config

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found. Falling back to system env variables")
	}

	AppConfig = Config{
		Port:      os.Getenv("PORT"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		DB: DBConfig{
			host:     os.Getenv("DB_HOST"),
			port:     os.Getenv("DB_PORT"),
			username: os.Getenv("DB_USER"),
			password: os.Getenv("DB_PASSWORD"),
			name:     os.Getenv("DB_NAME"),
		},
	}

	validateConfig(AppConfig)
}
func validateConfig(cfg Config) {
	validate := validator.New()
	err := validate.Struct(cfg)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			log.Fatalf("Invalid config: %s", err)
		}
	}
}
