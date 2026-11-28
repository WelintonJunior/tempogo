package infraestructure

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Db *gorm.DB

type SqlConfig struct {
	Host     string
	User     string
	Password string
	DbName   string
	Port     string
}

func GetSqlConfig() SqlConfig {
	sqlConfig := SqlConfig{
		Host:     os.Getenv("DB_HOST"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASS"),
		DbName:   os.Getenv("DB_NAME"),
		Port:     os.Getenv("DB_PORT"),
	}

	return sqlConfig
}

func NewSqlDbConnection(sqlConfig SqlConfig) (*gorm.DB, error) {
	var err error

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=America/Sao_Paulo",
		sqlConfig.Host, sqlConfig.User, sqlConfig.Password, sqlConfig.DbName, sqlConfig.Port)
	Db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})

	if err != nil {
		return nil, err
	}

	return Db, nil
}
