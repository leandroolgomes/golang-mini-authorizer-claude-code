package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/domain"
	"github.com/shopspring/decimal"
	_ "github.com/lib/pq"
)

type AccountRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)
	UpdateBalance(ctx context.Context, id uuid.UUID, newBalance decimal.Decimal) error
	Create(ctx context.Context, account *domain.Account) error
	GetByClientID(ctx context.Context, clientID uuid.UUID) ([]*domain.Account, error)
}

type PostgresAccountRepository struct {
	db *sql.DB
}

func NewPostgresAccountRepository(db *sql.DB) AccountRepository {
	return &PostgresAccountRepository{db: db}
}

func (r *PostgresAccountRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	query := `
		SELECT id, client_id, balance, status, created_at, updated_at 
		FROM accounts 
		WHERE id = $1
	`
	
	var account domain.Account
	var balanceStr string
	
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&account.ID,
		&account.ClientID,
		&balanceStr,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrAccountNotFound
		}
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	
	balance, err := decimal.NewFromString(balanceStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse balance: %w", err)
	}
	account.Balance = balance
	
	return &account, nil
}

func (r *PostgresAccountRepository) UpdateBalance(ctx context.Context, id uuid.UUID, newBalance decimal.Decimal) error {
	query := `
		UPDATE accounts 
		SET balance = $1, updated_at = $2 
		WHERE id = $3
	`
	
	result, err := r.db.ExecContext(ctx, query, newBalance.String(), time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return domain.ErrAccountNotFound
	}
	
	return nil
}

func (r *PostgresAccountRepository) Create(ctx context.Context, account *domain.Account) error {
	query := `
		INSERT INTO accounts (id, client_id, balance, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	
	_, err := r.db.ExecContext(ctx, query,
		account.ID,
		account.ClientID,
		account.Balance.String(),
		account.Status,
		account.CreatedAt,
		account.UpdatedAt,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}
	
	return nil
}

func (r *PostgresAccountRepository) GetByClientID(ctx context.Context, clientID uuid.UUID) ([]*domain.Account, error) {
	query := `
		SELECT id, client_id, balance, status, created_at, updated_at 
		FROM accounts 
		WHERE client_id = $1
	`
	
	rows, err := r.db.QueryContext(ctx, query, clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get accounts by client: %w", err)
	}
	defer rows.Close()
	
	var accounts []*domain.Account
	
	for rows.Next() {
		var account domain.Account
		var balanceStr string
		
		err := rows.Scan(
			&account.ID,
			&account.ClientID,
			&balanceStr,
			&account.Status,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		
		if err != nil {
			return nil, fmt.Errorf("failed to scan account: %w", err)
		}
		
		balance, err := decimal.NewFromString(balanceStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse balance: %w", err)
		}
		account.Balance = balance
		
		accounts = append(accounts, &account)
	}
	
	return accounts, nil
}