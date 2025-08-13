package rules

import (
	"fmt"
	"sort"
	"sync"

	"github.com/leandrogomes/golang-mini-authorizer/src/internal/domain"
	"go.uber.org/zap"
)

type InMemoryRuleEngine struct {
	rules  map[string]*domain.BusinessRule
	mutex  sync.RWMutex
	logger *zap.Logger
}

func NewInMemoryRuleEngine(logger *zap.Logger) domain.RuleEngine {
	engine := &InMemoryRuleEngine{
		rules:  make(map[string]*domain.BusinessRule),
		logger: logger,
	}
	
	engine.loadDefaultRules()
	return engine
}

func (re *InMemoryRuleEngine) loadDefaultRules() {
	defaultRules := []*domain.BusinessRule{
		{
			ID:       "business_hours_debit",
			Name:     "Business Hours Debit Restriction",
			Type:     domain.BusinessRuleTypeTimeWindow,
			Enabled:  true,
			Priority: 1,
			Conditions: map[string]interface{}{
				"start_hour":        6.0,
				"end_hour":          22.0,
				"transaction_types": []string{string(domain.TransactionTypeDebit)},
			},
		},
		{
			ID:       "max_debit_amount",
			Name:     "Maximum Debit Amount Limit",
			Type:     domain.BusinessRuleTypeAmountLimit,
			Enabled:  true,
			Priority: 2,
			Conditions: map[string]interface{}{
				"max_amount":        10000.0,
				"transaction_types": []string{string(domain.TransactionTypeDebit)},
			},
		},
		{
			ID:       "weekend_debit_restriction",
			Name:     "Weekend Debit Restriction",
			Type:     domain.BusinessRuleTypeDayOfWeek,
			Enabled:  false,
			Priority: 3,
			Conditions: map[string]interface{}{
				"allowed_days":      []interface{}{1.0, 2.0, 3.0, 4.0, 5.0}, // Monday to Friday
				"transaction_types": []string{string(domain.TransactionTypeDebit)},
			},
		},
	}
	
	for _, rule := range defaultRules {
		re.rules[rule.ID] = rule
	}
	
	re.logger.Info("Loaded default business rules", zap.Int("count", len(defaultRules)))
}

func (re *InMemoryRuleEngine) EvaluateRules(ctx *domain.RuleContext) error {
	re.mutex.RLock()
	defer re.mutex.RUnlock()
	
	var rules []*domain.BusinessRule
	for _, rule := range re.rules {
		if rule.Enabled && re.ruleAppliesTo(rule, ctx.Transaction) {
			rules = append(rules, rule)
		}
	}
	
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Priority < rules[j].Priority
	})
	
	re.logger.Debug("Evaluating business rules",
		zap.String("transaction_id", ctx.Transaction.ID.String()),
		zap.Int("rule_count", len(rules)),
	)
	
	for _, rule := range rules {
		if err := rule.Evaluate(ctx); err != nil {
			re.logger.Warn("Business rule violation",
				zap.String("rule_id", rule.ID),
				zap.String("rule_name", rule.Name),
				zap.String("transaction_id", ctx.Transaction.ID.String()),
				zap.Error(err),
			)
			return err
		}
		
		re.logger.Debug("Business rule passed",
			zap.String("rule_id", rule.ID),
			zap.String("rule_name", rule.Name),
			zap.String("transaction_id", ctx.Transaction.ID.String()),
		)
	}
	
	return nil
}

func (re *InMemoryRuleEngine) ruleAppliesTo(rule *domain.BusinessRule, transaction *domain.TransactionRequest) bool {
	transactionTypes, exists := rule.Conditions["transaction_types"]
	if !exists {
		return true
	}
	
	types, ok := transactionTypes.([]string)
	if !ok {
		return true
	}
	
	transactionTypeStr := string(transaction.Type)
	for _, t := range types {
		if t == transactionTypeStr {
			return true
		}
	}
	
	return false
}

func (re *InMemoryRuleEngine) AddRule(rule *domain.BusinessRule) error {
	re.mutex.Lock()
	defer re.mutex.Unlock()
	
	if rule.ID == "" {
		return fmt.Errorf("rule ID cannot be empty")
	}
	
	re.rules[rule.ID] = rule
	
	re.logger.Info("Business rule added",
		zap.String("rule_id", rule.ID),
		zap.String("rule_name", rule.Name),
		zap.String("rule_type", string(rule.Type)),
	)
	
	return nil
}

func (re *InMemoryRuleEngine) RemoveRule(ruleID string) error {
	re.mutex.Lock()
	defer re.mutex.Unlock()
	
	rule, exists := re.rules[ruleID]
	if !exists {
		return fmt.Errorf("rule not found: %s", ruleID)
	}
	
	delete(re.rules, ruleID)
	
	re.logger.Info("Business rule removed",
		zap.String("rule_id", ruleID),
		zap.String("rule_name", rule.Name),
	)
	
	return nil
}

func (re *InMemoryRuleEngine) GetRules() []*domain.BusinessRule {
	re.mutex.RLock()
	defer re.mutex.RUnlock()
	
	rules := make([]*domain.BusinessRule, 0, len(re.rules))
	for _, rule := range re.rules {
		rules = append(rules, rule)
	}
	
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Priority < rules[j].Priority
	})
	
	return rules
}