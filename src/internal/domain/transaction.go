package domain

import (
	"time"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionType string
type TransactionStatus string

const (
	TransactionTypeDebit  TransactionType = "DEBITO"
	TransactionTypeCredit TransactionType = "CREDITO"
)

const (
	TransactionStatusAuthorized TransactionStatus = "AUTHORIZED"
	TransactionStatusRejected   TransactionStatus = "REJECTED"
)

type Transaction struct {
	ID              uuid.UUID         `json:"id" db:"id"`
	AccountID       uuid.UUID         `json:"account_id" db:"account_id"`
	Amount          decimal.Decimal   `json:"amount" db:"amount"`
	Type            TransactionType   `json:"type" db:"type"`
	Status          TransactionStatus `json:"status" db:"status"`
	ReasonCode      string           `json:"reason_code" db:"reason_code"`
	ReasonMessage   string           `json:"reason_message" db:"reason_message"`
	Metadata        map[string]interface{} `json:"metadata" db:"metadata"`
	ProcessedAt     *time.Time       `json:"processed_at" db:"processed_at"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
}

type TransactionRequest struct {
	ID        uuid.UUID              `json:"id"`
	AccountID uuid.UUID              `json:"account_id"`
	Amount    decimal.Decimal        `json:"amount"`
	Type      TransactionType        `json:"type"`
	Metadata  map[string]interface{} `json:"metadata"`
	Timestamp time.Time              `json:"timestamp"`
}

func (tr *TransactionRequest) Validate() error {
	if tr.ID == uuid.Nil {
		return ErrInvalidTransactionID
	}
	if tr.AccountID == uuid.Nil {
		return ErrInvalidAccountID
	}
	if tr.Amount.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidAmount
	}
	if tr.Type != TransactionTypeDebit && tr.Type != TransactionTypeCredit {
		return ErrInvalidTransactionType
	}
	return nil
}

func (tr *TransactionRequest) ToTransaction(status TransactionStatus, reasonCode, reasonMessage string) *Transaction {
	now := time.Now()
	return &Transaction{
		ID:            tr.ID,
		AccountID:     tr.AccountID,
		Amount:        tr.Amount,
		Type:          tr.Type,
		Status:        status,
		ReasonCode:    reasonCode,
		ReasonMessage: reasonMessage,
		Metadata:      tr.Metadata,
		ProcessedAt:   &now,
		CreatedAt:     now,
	}
}