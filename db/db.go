package db

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	//connection - no password
	dsn := "root:@tcp(127.0.0.1:3306)/TicketMaster?charset=utf8mb4&parseTime=True&loc=Local"

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}

	log.Println("Database connected")
}

func GetDB() *gorm.DB {
	return DB
}
