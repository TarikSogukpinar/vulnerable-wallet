package handlers

import (
	"time"
	"vulnerable-wallet/database"
	"vulnerable-wallet/models"

	"github.com/gofiber/fiber/v2"
)

// --- HANDLERS ---

// 1. IDOR (Read)
func GetWallet(c *fiber.Ctx) error {
	id := c.Params("id")
	var wallet models.Wallet
	// VULNERABILITY: No check if the authenticated user owns this wallet.
	if err := database.DB.First(&wallet, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Not found"})
	}
	return c.JSON(wallet)
}

// 1. IDOR (Data Leak - Transactions)
func GetTransactions(c *fiber.Ctx) error {
	id := c.Params("id")
	var txs []models.Transaction
	// VULNERABILITY: No check if the authenticated user owns the wallet involved in transactions.
	database.DB.Where("from_wallet_id = ? OR to_wallet_id = ?", id, id).Find(&txs)
	return c.JSON(txs)
}

// 2. IDOR (Write) + RACE CONDITION
func Transfer(c *fiber.Ctx) error {
	req := new(models.TransferRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Bad Request"})
	}

	// VULNERABILITY: Race Condition
	// No DB transaction or locking mechanism used here.
	
	var sender models.Wallet
	if err := database.DB.First(&sender, req.FromWalletID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Sender wallet not found"})
	}

	// Classic Balance Check (Vulnerable to race condition)
	if sender.Balance < req.Amount {
		return c.Status(400).JSON(fiber.Map{"error": "Insufficient Balance"})
	}

	// Artificial Delay to make Race Condition easier to reproduce
	time.Sleep(100 * time.Millisecond) 

	// Deduct and Add
	var receiver models.Wallet
	database.DB.First(&receiver, req.ToWalletID)
	
	sender.Balance -= req.Amount
	receiver.Balance += req.Amount
	
	database.DB.Save(&sender)
	database.DB.Save(&receiver)

	// Record Transaction
	database.DB.Create(&models.Transaction{
		FromWalletID: sender.ID, 
		ToWalletID: receiver.ID, 
		Amount: req.Amount, 
		Date: time.Now(),
	})

	return c.JSON(fiber.Map{"status": "Transfer Successful", "remaining_balance": sender.Balance})
}

// 3. MASS ASSIGNMENT (User Update)
func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	
	if err := database.DB.First(&user, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	// VULNERABILITY: Binding JSON body directly to the User model.
	// Attacker can include {"is_admin": true} to escalate privileges.
	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Parse error"})
	}

	database.DB.Save(&user)
	return c.JSON(user)
}
