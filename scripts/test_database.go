package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	_ "github.com/lib/pq"
)

func main() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DATABASE_HOST", "localhost"),
		getEnv("DATABASE_PORT", "5432"),
		getEnv("DATABASE_USER", "postgres"),
		getEnv("DATABASE_PASSWORD", "password"),
		getEnv("DATABASE_NAME", "authorizer"),
	)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Printf("✅ Database connection successful\n")

	ctx := context.Background()
	
	// Test account lookup
	accountID := "123e4567-e89b-12d3-a456-426614174000"
	var balance decimal.Decimal
	var status string
	
	query := "SELECT balance, status FROM accounts WHERE id = $1"
	err = db.QueryRowContext(ctx, query, accountID).Scan(&balance, &status)
	if err != nil {
		log.Fatal("Failed to get account:", err)
	}

	fmt.Printf("✅ Account found: Balance=%s, Status=%s\n", balance.String(), status)

	// Test transaction creation
	transactionID := uuid.New()
	insertQuery := `
		INSERT INTO transactions (id, account_id, amount, type, status, reason_code, reason_message, processed_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	
	now := time.Now()
	_, err = db.ExecContext(ctx, insertQuery,
		transactionID,
		accountID,
		"50.00",
		"DEBITO",
		"AUTHORIZED",
		"SUCCESS",
		"test transaction",
		&now,
		now,
	)
	
	if err != nil {
		log.Fatal("Failed to insert transaction:", err)
	}

	fmt.Printf("✅ Transaction created successfully: ID=%s\n", transactionID)

	// Test balance update
	newBalance := balance.Sub(decimal.NewFromFloat(50.00))
	updateQuery := "UPDATE accounts SET balance = $1, updated_at = $2 WHERE id = $3"
	_, err = db.ExecContext(ctx, updateQuery, newBalance.String(), time.Now(), accountID)
	if err != nil {
		log.Fatal("Failed to update balance:", err)
	}

	fmt.Printf("✅ Balance updated to: %s\n", newBalance.String())

	// Verify the update
	err = db.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = $1", accountID).Scan(&balance)
	if err != nil {
		log.Fatal("Failed to verify balance:", err)
	}

	fmt.Printf("✅ Verified final balance: %s\n", balance.String())

	fmt.Printf("\n🎉 Database operations test completed successfully!\n")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}