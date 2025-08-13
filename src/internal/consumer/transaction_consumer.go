package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/domain"
	"go.uber.org/zap"
)

type TransactionProcessor interface {
	ProcessTransaction(ctx context.Context, req *domain.TransactionRequest) error
}

type KafkaConsumerConfig struct {
	BootstrapServers string
	GroupID          string
	Topic            string
	AutoOffsetReset  string
}

type TransactionConsumer struct {
	consumer  *kafka.Consumer
	processor TransactionProcessor
	logger    *zap.Logger
	stopCh    chan struct{}
}

func NewTransactionConsumer(
	config *KafkaConsumerConfig,
	processor TransactionProcessor,
	logger *zap.Logger,
) (*TransactionConsumer, error) {
	
	kafkaConfig := &kafka.ConfigMap{
		"bootstrap.servers":  config.BootstrapServers,
		"group.id":           config.GroupID,
		"auto.offset.reset":  config.AutoOffsetReset,
		"enable.auto.commit": false,
	}
	
	consumer, err := kafka.NewConsumer(kafkaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka consumer: %w", err)
	}
	
	err = consumer.Subscribe(config.Topic, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to topic %s: %w", config.Topic, err)
	}
	
	return &TransactionConsumer{
		consumer:  consumer,
		processor: processor,
		logger:    logger,
		stopCh:    make(chan struct{}),
	}, nil
}

func (tc *TransactionConsumer) Start(ctx context.Context) error {
	tc.logger.Info("Starting transaction consumer")
	
	for {
		select {
		case <-ctx.Done():
			tc.logger.Info("Context cancelled, stopping consumer")
			return ctx.Err()
		case <-tc.stopCh:
			tc.logger.Info("Stop signal received, stopping consumer")
			return nil
		default:
			msg, err := tc.consumer.ReadMessage(100 * time.Millisecond)
			if err != nil {
				if err.(kafka.Error).Code() == kafka.ErrTimedOut {
					continue
				}
				tc.logger.Error("Failed to read message", zap.Error(err))
				continue
			}
			
			if err := tc.handleMessage(ctx, msg); err != nil {
				tc.logger.Error("Failed to handle message", 
					zap.Error(err),
					zap.String("topic", *msg.TopicPartition.Topic),
					zap.Int32("partition", msg.TopicPartition.Partition),
					zap.String("offset", msg.TopicPartition.Offset.String()),
				)
				continue
			}
			
			if _, err := tc.consumer.CommitMessage(msg); err != nil {
				tc.logger.Error("Failed to commit message", zap.Error(err))
			}
		}
	}
}

func (tc *TransactionConsumer) Stop() {
	tc.logger.Info("Stopping transaction consumer")
	close(tc.stopCh)
	
	if err := tc.consumer.Close(); err != nil {
		tc.logger.Error("Failed to close consumer", zap.Error(err))
	}
}

func (tc *TransactionConsumer) handleMessage(ctx context.Context, msg *kafka.Message) error {
	var transactionReq domain.TransactionRequest
	
	if err := json.Unmarshal(msg.Value, &transactionReq); err != nil {
		tc.logger.Error("Failed to unmarshal transaction request", 
			zap.Error(err),
			zap.ByteString("message", msg.Value),
		)
		return fmt.Errorf("failed to unmarshal transaction request: %w", err)
	}
	
	tc.logger.Info("Processing transaction",
		zap.String("transaction_id", transactionReq.ID.String()),
		zap.String("account_id", transactionReq.AccountID.String()),
		zap.String("type", string(transactionReq.Type)),
		zap.String("amount", transactionReq.Amount.String()),
	)
	
	if err := tc.processor.ProcessTransaction(ctx, &transactionReq); err != nil {
		tc.logger.Error("Failed to process transaction",
			zap.Error(err),
			zap.String("transaction_id", transactionReq.ID.String()),
		)
		return fmt.Errorf("failed to process transaction: %w", err)
	}
	
	tc.logger.Info("Transaction processed successfully",
		zap.String("transaction_id", transactionReq.ID.String()),
	)
	
	return nil
}