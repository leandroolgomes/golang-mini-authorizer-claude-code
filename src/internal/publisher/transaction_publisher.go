package publisher

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/domain"
	"go.uber.org/zap"
)

type KafkaPublisherConfig struct {
	BootstrapServers      string
	AuthorizedTopic       string
	RejectedTopic         string
	ReversedTopic         string
	DeliveryTimeout       time.Duration
}

type TransactionPublisher struct {
	producer *kafka.Producer
	config   *KafkaPublisherConfig
	logger   *zap.Logger
}

type TransactionEvent struct {
	ID            string                 `json:"id"`
	AccountID     string                 `json:"account_id"`
	Amount        string                 `json:"amount"`
	Type          string                 `json:"type"`
	Status        string                 `json:"status"`
	ReasonCode    string                 `json:"reason_code"`
	ReasonMessage string                 `json:"reason_message"`
	Metadata      map[string]interface{} `json:"metadata"`
	ProcessedAt   time.Time             `json:"processed_at"`
	CreatedAt     time.Time             `json:"created_at"`
}

func NewTransactionPublisher(
	config *KafkaPublisherConfig,
	logger *zap.Logger,
) (*TransactionPublisher, error) {
	
	kafkaConfig := &kafka.ConfigMap{
		"bootstrap.servers": config.BootstrapServers,
		"acks":              "all",
		"retries":           3,
		"retry.backoff.ms":  100,
		"delivery.timeout.ms": int(config.DeliveryTimeout.Milliseconds()),
	}
	
	producer, err := kafka.NewProducer(kafkaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka producer: %w", err)
	}
	
	return &TransactionPublisher{
		producer: producer,
		config:   config,
		logger:   logger,
	}, nil
}

func (tp *TransactionPublisher) PublishAuthorized(transaction *domain.Transaction) error {
	return tp.publishTransaction(transaction, tp.config.AuthorizedTopic)
}

func (tp *TransactionPublisher) PublishRejected(transaction *domain.Transaction) error {
	return tp.publishTransaction(transaction, tp.config.RejectedTopic)
}

func (tp *TransactionPublisher) PublishReversed(transaction *domain.Transaction) error {
	return tp.publishTransaction(transaction, tp.config.ReversedTopic)
}

func (tp *TransactionPublisher) publishTransaction(transaction *domain.Transaction, topic string) error {
	event := &TransactionEvent{
		ID:            transaction.ID.String(),
		AccountID:     transaction.AccountID.String(),
		Amount:        transaction.Amount.String(),
		Type:          string(transaction.Type),
		Status:        string(transaction.Status),
		ReasonCode:    transaction.ReasonCode,
		ReasonMessage: transaction.ReasonMessage,
		Metadata:      transaction.Metadata,
		ProcessedAt:   *transaction.ProcessedAt,
		CreatedAt:     transaction.CreatedAt,
	}
	
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal transaction event: %w", err)
	}
	
	message := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny,
		},
		Key:   []byte(transaction.AccountID.String()),
		Value: data,
	}
	
	deliveryChan := make(chan kafka.Event, 1)
	
	err = tp.producer.Produce(message, deliveryChan)
	if err != nil {
		return fmt.Errorf("failed to produce message: %w", err)
	}
	
	select {
	case e := <-deliveryChan:
		msg := e.(*kafka.Message)
		if msg.TopicPartition.Error != nil {
			tp.logger.Error("Failed to deliver message",
				zap.Error(msg.TopicPartition.Error),
				zap.String("topic", topic),
				zap.String("transaction_id", transaction.ID.String()),
			)
			return fmt.Errorf("failed to deliver message: %w", msg.TopicPartition.Error)
		}
		
		tp.logger.Info("Message delivered successfully",
			zap.String("topic", topic),
			zap.String("transaction_id", transaction.ID.String()),
			zap.Int32("partition", msg.TopicPartition.Partition),
			zap.String("offset", msg.TopicPartition.Offset.String()),
		)
		
	case <-time.After(tp.config.DeliveryTimeout):
		return fmt.Errorf("message delivery timeout after %v", tp.config.DeliveryTimeout)
	}
	
	return nil
}

func (tp *TransactionPublisher) Close() {
	tp.producer.Flush(int(tp.config.DeliveryTimeout.Milliseconds()))
	tp.producer.Close()
}