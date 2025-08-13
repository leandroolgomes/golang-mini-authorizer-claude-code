package domain

import "errors"

var (
	ErrAccountNotFound        = errors.New("account not found")
	ErrAccountInactive        = errors.New("account is inactive")
	ErrInsufficientBalance    = errors.New("insufficient balance")
	ErrDuplicateTransaction   = errors.New("duplicate transaction")
	ErrInvalidTransactionID   = errors.New("invalid transaction ID")
	ErrInvalidAccountID       = errors.New("invalid account ID")
	ErrInvalidAmount          = errors.New("invalid amount")
	ErrInvalidTransactionType = errors.New("invalid transaction type")
	ErrBusinessRuleViolation  = errors.New("business rule violation")
)

type AuthorizationError struct {
	Code    string
	Message string
	Err     error
}

func (e *AuthorizationError) Error() string {
	return e.Message
}

func NewAuthorizationError(code, message string, err error) *AuthorizationError {
	return &AuthorizationError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

const (
	ReasonCodeSuccess              = "SUCCESS"
	ReasonCodeAccountNotFound      = "ACCOUNT_NOT_FOUND"
	ReasonCodeAccountInactive      = "ACCOUNT_INACTIVE"
	ReasonCodeInsufficientBalance  = "INSUFFICIENT_BALANCE"
	ReasonCodeDuplicateTransaction = "DUPLICATE_TRANSACTION"
	ReasonCodeInvalidFormat        = "INVALID_FORMAT"
	ReasonCodeBusinessRule         = "BUSINESS_RULE_VIOLATION"
	ReasonCodeSystemError          = "SYSTEM_ERROR"
)