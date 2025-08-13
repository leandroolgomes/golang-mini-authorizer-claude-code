package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/domain"
	"github.com/shopspring/decimal"
)

type TransactionRepository interface {
	Create(ctx context.Context, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	ExistsByID(ctx context.Context, id uuid.UUID) (bool, error)
	GetByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.Transaction, error)
}

type PostgresTransactionRepository struct {
	db *sql.DB
}

func NewPostgresTransactionRepository(db *sql.DB) TransactionRepository {
	return &PostgresTransactionRepository{db: db}
}

func (r *PostgresTransactionRepository) Create(ctx context.Context, transaction *domain.Transaction) error {
	query := `
		INSERT INTO transactions (
			id, account_id, amount, type, status, reason_code, 
			reason_message, metadata, processed_at, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	
	var metadataJSON []byte
	var err error
	
	if transaction.Metadata != nil {
		metadataJSON, err = json.Marshal(transaction.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}
	
	_, err = r.db.ExecContext(ctx, query,
		transaction.ID,
		transaction.AccountID,
		transaction.Amount.String(),
		transaction.Type,
		transaction.Status,
		transaction.ReasonCode,
		transaction.ReasonMessage,
		metadataJSON,
		transaction.ProcessedAt,
		transaction.CreatedAt,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	
	return nil
}

func (r *PostgresTransactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	query := `
		SELECT id, account_id, amount, type, status, reason_code, 
		       reason_message, metadata, processed_at, created_at
		FROM transactions 
		WHERE id = $1
	`
	
	var transaction domain.Transaction
	var amountStr string
	var metadataJSON []byte
	
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&transaction.ID,
		&transaction.AccountID,
		&amountStr,
		&transaction.Type,
		&transaction.Status,
		&transaction.ReasonCode,
		&transaction.ReasonMessage,
		&metadataJSON,
		&transaction.ProcessedAt,
		&transaction.CreatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	
	amount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse amount: %w", err)
	}
	transaction.Amount = amount
	
	if metadataJSON != nil {
		err = json.Unmarshal(metadataJSON, &transaction.Metadata)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}
	
	return &transaction, nil
}

func (r *PostgresTransactionRepository) ExistsByID(ctx context.Context, id uuid.UUID) (bool, error) {
	query := `SELECT 1 FROM transactions WHERE id = $1 LIMIT 1`
	
	var exists int
	err := r.db.QueryRowContext(ctx, query, id).Scan(&exists)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("failed to check transaction existence: %w", err)
	}
	
	return exists == 1, nil
}

func (r *PostgresTransactionRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.Transaction, error) {
	query := `
		SELECT id, account_id, amount, type, status, reason_code, 
		       reason_message, metadata, processed_at, created_at
		FROM transactions 
		WHERE account_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.QueryContext(ctx, query, accountID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions by account: %w", err)
	}
	defer rows.Close()
	
	var transactions []*domain.Transaction
	
	for rows.Next() {
		var transaction domain.Transaction
		var amountStr string
		var metadataJSON []byte
		
		err := rows.Scan(
			&transaction.ID,
			&transaction.AccountID,
			&amountStr,
			&transaction.Type,
			&transaction.Status,
			&transaction.ReasonCode,
			&transaction.ReasonMessage,
			&metadataJSON,
			&transaction.ProcessedAt,
			&transaction.CreatedAt,
		)
		
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		
		amount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse amount: %w", err)
		}
		transaction.Amount = amount
		
		if metadataJSON != nil {
			err = json.Unmarshal(metadataJSON, &transaction.Metadata)
			if err != nil {
				return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
		}
		
		transactions = append(transactions, &transaction)
	}
	
	return transactions, nil
}