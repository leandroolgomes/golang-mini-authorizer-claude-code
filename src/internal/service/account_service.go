package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/domain"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/repository"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type AccountService struct {
	accountRepo repository.AccountRepository
	logger      *zap.Logger
}

func NewAccountService(
	accountRepo repository.AccountRepository,
	logger *zap.Logger,
) *AccountService {
	return &AccountService{
		accountRepo: accountRepo,
		logger:      logger,
	}
}

func (s *AccountService) ValidateAccount(ctx context.Context, accountID uuid.UUID) (*domain.Account, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		if err == domain.ErrAccountNotFound {
			s.logger.Warn("Account not found", zap.String("account_id", accountID.String()))
			return nil, domain.NewAuthorizationError(
				domain.ReasonCodeAccountNotFound,
				"account not found",
				err,
			)
		}
		s.logger.Error("Failed to get account", 
			zap.Error(err),
			zap.String("account_id", accountID.String()),
		)
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	
	if !account.IsActive() {
		s.logger.Warn("Account is not active", 
			zap.String("account_id", accountID.String()),
			zap.String("status", string(account.Status)),
		)
		return nil, domain.NewAuthorizationError(
			domain.ReasonCodeAccountInactive,
			"account is inactive",
			domain.ErrAccountInactive,
		)
	}
	
	return account, nil
}

func (s *AccountService) ValidateBalance(account *domain.Account, amount decimal.Decimal, transactionType domain.TransactionType) error {
	if transactionType != domain.TransactionTypeDebit {
		return nil
	}
	
	if !account.HasSufficientBalance(amount) {
		s.logger.Warn("Insufficient balance", 
			zap.String("account_id", account.ID.String()),
			zap.String("current_balance", account.Balance.String()),
			zap.String("requested_amount", amount.String()),
		)
		return domain.NewAuthorizationError(
			domain.ReasonCodeInsufficientBalance,
			"insufficient balance",
			domain.ErrInsufficientBalance,
		)
	}
	
	return nil
}

func (s *AccountService) UpdateBalance(ctx context.Context, accountID uuid.UUID, amount decimal.Decimal, transactionType domain.TransactionType) error {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return fmt.Errorf("failed to get account for balance update: %w", err)
	}
	
	var newBalance decimal.Decimal
	
	switch transactionType {
	case domain.TransactionTypeDebit:
		if err := account.Debit(amount); err != nil {
			return err
		}
		newBalance = account.Balance
	case domain.TransactionTypeCredit:
		account.Credit(amount)
		newBalance = account.Balance
	default:
		return fmt.Errorf("invalid transaction type: %s", transactionType)
	}
	
	err = s.accountRepo.UpdateBalance(ctx, accountID, newBalance)
	if err != nil {
		s.logger.Error("Failed to update account balance",
			zap.Error(err),
			zap.String("account_id", accountID.String()),
			zap.String("new_balance", newBalance.String()),
		)
		return fmt.Errorf("failed to update account balance: %w", err)
	}
	
	s.logger.Info("Account balance updated successfully",
		zap.String("account_id", accountID.String()),
		zap.String("new_balance", newBalance.String()),
		zap.String("transaction_type", string(transactionType)),
		zap.String("amount", amount.String()),
	)
	
	return nil
}