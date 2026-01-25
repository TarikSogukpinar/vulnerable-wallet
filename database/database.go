package database

import (
	"fmt"
	"log"
	"vulnerable-wallet/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	var err error
	DB, err = gorm.Open(sqlite.Open("wallet.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	log.Println("Connected to database")

	// Migration
	DB.AutoMigrate(&models.User{}, &models.Wallet{}, &models.Transaction{})

	// Seed Data
	var count int64
	DB.Model(&models.User{}).Count(&count)
	if count == 0 {
		// Victim (ID: 1)
		DB.Create(&models.User{Username: "victim_ceo", IsAdmin: false})
		DB.Create(&models.Wallet{UserID: 1, Balance: 1000.0, Currency: "USD"})

		// Attacker (ID: 2)
		DB.Create(&models.User{Username: "hacker_joe", IsAdmin: false})
		DB.Create(&models.Wallet{UserID: 2, Balance: 0.0, Currency: "USD"})

		fmt.Println("✅ Data seeded. Victim Balance: 1000$")
	}
}
