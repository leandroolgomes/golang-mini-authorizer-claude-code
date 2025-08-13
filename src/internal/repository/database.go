package repository

import (
	"database/sql"
	"fmt"
	"time"
	_ "github.com/lib/pq"
)

type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func NewDatabase(config *DatabaseConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host,
		config.Port,
		config.User,
		config.Password,
		config.Database,
		config.SSLMode,
	)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
	
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	
	return db, nil
}

func CreateTables(db *sql.DB) error {
	queries := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		
		`CREATE TABLE IF NOT EXISTS accounts (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			client_id UUID NOT NULL,
			balance DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			status VARCHAR(20) NOT NULL DEFAULT 'ATIVA',
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		
		`CREATE INDEX IF NOT EXISTS idx_accounts_client_id ON accounts(client_id)`,
		`CREATE INDEX IF NOT EXISTS idx_accounts_status ON accounts(status)`,
		
		`CREATE TABLE IF NOT EXISTS transactions (
			id UUID PRIMARY KEY,
			account_id UUID NOT NULL REFERENCES accounts(id),
			amount DECIMAL(15,2) NOT NULL,
			type VARCHAR(10) NOT NULL,
			status VARCHAR(20) NOT NULL,
			reason_code VARCHAR(50),
			reason_message TEXT,
			metadata JSONB,
			processed_at TIMESTAMP,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		
		`CREATE INDEX IF NOT EXISTS idx_transactions_account_id ON transactions(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_status ON transactions(status)`,
		
		`CREATE TABLE IF NOT EXISTS business_rules (
			id VARCHAR(100) PRIMARY KEY,
			name VARCHAR(200) NOT NULL,
			type VARCHAR(50) NOT NULL,
			enabled BOOLEAN NOT NULL DEFAULT true,
			priority INTEGER NOT NULL DEFAULT 0,
			conditions JSONB NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		
		`CREATE INDEX IF NOT EXISTS idx_business_rules_type ON business_rules(type)`,
		`CREATE INDEX IF NOT EXISTS idx_business_rules_enabled ON business_rules(enabled)`,
		`CREATE INDEX IF NOT EXISTS idx_business_rules_priority ON business_rules(priority)`,
	}
	
	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query %s: %w", query, err)
		}
	}
	
	return nil
}