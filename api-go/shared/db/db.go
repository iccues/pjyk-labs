package db

import (
	"shared/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var db *gorm.DB

func InitDB() (err error) {
	if db != nil {
		return
	}

	dsn := config.Get().Database.DSN

	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	return
}

func GetDb() *gorm.DB {
	return db
}
