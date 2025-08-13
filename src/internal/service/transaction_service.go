package service

import (
	"context"
	"fmt"
	"time"

	"github.com/leandrogomes/golang-mini-authorizer/src/internal/domain"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/publisher"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/repository"
	"go.uber.org/zap"
)

type TransactionService struct {
	transactionRepo repository.TransactionRepository
	accountService  *AccountService
	ruleEngine      domain.RuleEngine
	publisher       *publisher.TransactionPublisher
	logger          *zap.Logger
}

func NewTransactionService(
	transactionRepo repository.TransactionRepository,
	accountService *AccountService,
	ruleEngine domain.RuleEngine,
	publisher *publisher.TransactionPublisher,
	logger *zap.Logger,
) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
		accountService:  accountService,
		ruleEngine:      ruleEngine,
		publisher:       publisher,
		logger:          logger,
	}
}

func (s *TransactionService) ProcessTransaction(ctx context.Context, req *domain.TransactionRequest) error {
	s.logger.Info("Processing transaction",
		zap.String("transaction_id", req.ID.String()),
		zap.String("account_id", req.AccountID.String()),
		zap.String("type", string(req.Type)),
		zap.String("amount", req.Amount.String()),
	)

	if err := req.Validate(); err != nil {
		return s.rejectTransaction(ctx, req, domain.ReasonCodeInvalidFormat, err.Error())
	}

	exists, err := s.transactionRepo.ExistsByID(ctx, req.ID)
	if err != nil {
		return fmt.Errorf("failed to check transaction existence: %w", err)
	}
	if exists {
		return s.rejectTransaction(ctx, req, domain.ReasonCodeDuplicateTransaction, "duplicate transaction")
	}

	account, err := s.accountService.ValidateAccount(ctx, req.AccountID)
	if err != nil {
		if authErr, ok := err.(*domain.AuthorizationError); ok {
			return s.rejectTransaction(ctx, req, authErr.Code, authErr.Message)
		}
		return fmt.Errorf("failed to validate account: %w", err)
	}

	if err := s.accountService.ValidateBalance(account, req.Amount, req.Type); err != nil {
		if authErr, ok := err.(*domain.AuthorizationError); ok {
			return s.rejectTransaction(ctx, req, authErr.Code, authErr.Message)
		}
		return fmt.Errorf("failed to validate balance: %w", err)
	}

	ruleContext := &domain.RuleContext{
		Transaction: req,
		Account:     account,
		Timestamp:   time.Now(),
	}

	if err := s.ruleEngine.EvaluateRules(ruleContext); err != nil {
		if authErr, ok := err.(*domain.AuthorizationError); ok {
			return s.rejectTransaction(ctx, req, authErr.Code, authErr.Message)
		}
		return fmt.Errorf("failed to evaluate rules: %w", err)
	}

	if err := s.accountService.UpdateBalance(ctx, req.AccountID, req.Amount, req.Type); err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	return s.authorizeTransaction(ctx, req)
}

func (s *TransactionService) authorizeTransaction(ctx context.Context, req *domain.TransactionRequest) error {
	transaction := req.ToTransaction(
		domain.TransactionStatusAuthorized,
		domain.ReasonCodeSuccess,
		"transaction authorized",
	)

	if err := s.transactionRepo.Create(ctx, transaction); err != nil {
		s.logger.Error("Failed to persist authorized transaction",
			zap.Error(err),
			zap.String("transaction_id", req.ID.String()),
		)
		return fmt.Errorf("failed to persist transaction: %w", err)
	}

	if err := s.publisher.PublishAuthorized(transaction); err != nil {
		s.logger.Error("Failed to publish authorized transaction",
			zap.Error(err),
			zap.String("transaction_id", req.ID.String()),
		)
	}

	s.logger.Info("Transaction authorized successfully",
		zap.String("transaction_id", req.ID.String()),
		zap.String("account_id", req.AccountID.String()),
	)

	return nil
}

func (s *TransactionService) rejectTransaction(ctx context.Context, req *domain.TransactionRequest, reasonCode, reasonMessage string) error {
	transaction := req.ToTransaction(
		domain.TransactionStatusRejected,
		reasonCode,
		reasonMessage,
	)

	if err := s.transactionRepo.Create(ctx, transaction); err != nil {
		s.logger.Error("Failed to persist rejected transaction",
			zap.Error(err),
			zap.String("transaction_id", req.ID.String()),
		)
		return fmt.Errorf("failed to persist transaction: %w", err)
	}

	if err := s.publisher.PublishRejected(transaction); err != nil {
		s.logger.Error("Failed to publish rejected transaction",
			zap.Error(err),
			zap.String("transaction_id", req.ID.String()),
		)
	}

	s.logger.Info("Transaction rejected",
		zap.String("transaction_id", req.ID.String()),
		zap.String("account_id", req.AccountID.String()),
		zap.String("reason_code", reasonCode),
		zap.String("reason_message", reasonMessage),
	)

	return nil
}