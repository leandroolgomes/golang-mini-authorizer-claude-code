package domain

import (
	"time"
	"github.com/shopspring/decimal"
)

type BusinessRuleType string

const (
	BusinessRuleTypeTimeWindow    BusinessRuleType = "TIME_WINDOW"
	BusinessRuleTypeAmountLimit   BusinessRuleType = "AMOUNT_LIMIT"
	BusinessRuleTypeDayOfWeek     BusinessRuleType = "DAY_OF_WEEK"
	BusinessRuleTypeAccountType   BusinessRuleType = "ACCOUNT_TYPE"
)

type BusinessRule struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Type        BusinessRuleType `json:"type"`
	Enabled     bool             `json:"enabled"`
	Priority    int              `json:"priority"`
	Conditions  map[string]interface{} `json:"conditions"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type RuleContext struct {
	Transaction *TransactionRequest `json:"transaction"`
	Account     *Account           `json:"account"`
	Timestamp   time.Time          `json:"timestamp"`
}

type RuleEngine interface {
	EvaluateRules(ctx *RuleContext) error
	AddRule(rule *BusinessRule) error
	RemoveRule(ruleID string) error
	GetRules() []*BusinessRule
}

func (rule *BusinessRule) Evaluate(ctx *RuleContext) error {
	if !rule.Enabled {
		return nil
	}

	switch rule.Type {
	case BusinessRuleTypeTimeWindow:
		return rule.evaluateTimeWindow(ctx)
	case BusinessRuleTypeAmountLimit:
		return rule.evaluateAmountLimit(ctx)
	case BusinessRuleTypeDayOfWeek:
		return rule.evaluateDayOfWeek(ctx)
	case BusinessRuleTypeAccountType:
		return rule.evaluateAccountType(ctx)
	}

	return nil
}

func (rule *BusinessRule) evaluateTimeWindow(ctx *RuleContext) error {
	startHour, ok := rule.Conditions["start_hour"].(float64)
	if !ok {
		return nil
	}
	endHour, ok := rule.Conditions["end_hour"].(float64)
	if !ok {
		return nil
	}

	currentHour := float64(ctx.Timestamp.Hour())
	if currentHour < startHour || currentHour > endHour {
		return NewAuthorizationError(
			ReasonCodeBusinessRule,
			"transaction outside allowed time window",
			ErrBusinessRuleViolation,
		)
	}
	return nil
}

func (rule *BusinessRule) evaluateAmountLimit(ctx *RuleContext) error {
	maxAmount, ok := rule.Conditions["max_amount"].(float64)
	if !ok {
		return nil
	}

	limit := decimal.NewFromFloat(maxAmount)
	if ctx.Transaction.Amount.GreaterThan(limit) {
		return NewAuthorizationError(
			ReasonCodeBusinessRule,
			"transaction amount exceeds limit",
			ErrBusinessRuleViolation,
		)
	}
	return nil
}

func (rule *BusinessRule) evaluateDayOfWeek(ctx *RuleContext) error {
	allowedDays, ok := rule.Conditions["allowed_days"].([]interface{})
	if !ok {
		return nil
	}

	currentDay := int(ctx.Timestamp.Weekday())
	for _, day := range allowedDays {
		if dayInt, ok := day.(float64); ok && int(dayInt) == currentDay {
			return nil
		}
	}

	return NewAuthorizationError(
		ReasonCodeBusinessRule,
		"transaction not allowed on this day",
		ErrBusinessRuleViolation,
	)
}

func (rule *BusinessRule) evaluateAccountType(ctx *RuleContext) error {
	return nil
}