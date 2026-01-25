package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"` // Mass Assignment target
}

type Wallet struct {
	gorm.Model
	UserID   uint    `json:"user_id"`
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
}

type Transaction struct {
	gorm.Model
	FromWalletID uint
	ToWalletID   uint
	Amount       float64
	Date         time.Time
}

// DTOs
type TransferRequest struct {
	FromWalletID uint    `json:"from_wallet_id"`
	ToWalletID   uint    `json:"to_wallet_id"`
	Amount       float64 `json:"amount"`
}
