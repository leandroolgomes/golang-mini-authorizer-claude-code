package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/leandrogomes/golang-mini-authorizer/src/internal/config"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/consumer"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/middleware"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/publisher"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/repository"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/rules"
	"github.com/leandrogomes/golang-mini-authorizer/src/internal/service"
)

func main() {
	fx.New(
		fx.Provide(
			config.Load,
			NewLogger,
			NewDatabase,
			NewRepositories,
			NewServices,
			NewKafkaPublisher,
			NewKafkaConsumer,
			NewHTTPServer,
		),
		fx.Invoke(
			RunApplication,
		),
	).Run()
}

type Repositories struct {
	Account     repository.AccountRepository
	Transaction repository.TransactionRepository
}

type Services struct {
	Account     *service.AccountService
	Transaction *service.TransactionService
}

func NewLogger(cfg *config.Config) (*zap.Logger, error) {
	var logger *zap.Logger
	var err error

	if cfg.Logging.Format == "json" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create logger: %w", err)
	}

	return logger, nil
}

func NewDatabase(cfg *config.Config, logger *zap.Logger) (*sql.DB, error) {
	dbConfig := &repository.DatabaseConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Database:        cfg.Database.Database,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	}

	db, err := repository.NewDatabase(dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := repository.CreateTables(db); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	logger.Info("Database connection established")
	return db, nil
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{
		Account:     repository.NewPostgresAccountRepository(db),
		Transaction: repository.NewPostgresTransactionRepository(db),
	}
}

func NewServices(repos *Repositories, logger *zap.Logger, publisher *publisher.TransactionPublisher) *Services {
	ruleEngine := rules.NewInMemoryRuleEngine(logger)
	accountService := service.NewAccountService(repos.Account, logger)
	transactionService := service.NewTransactionService(
		repos.Transaction,
		accountService,
		ruleEngine,
		publisher,
		logger,
	)

	return &Services{
		Account:     accountService,
		Transaction: transactionService,
	}
}

func NewKafkaPublisher(cfg *config.Config, logger *zap.Logger) (*publisher.TransactionPublisher, error) {
	publisherConfig := &publisher.KafkaPublisherConfig{
		BootstrapServers: cfg.Kafka.BootstrapServers,
		AuthorizedTopic:  cfg.Kafka.Topics.MoneyMovementAuthorized,
		RejectedTopic:    cfg.Kafka.Topics.MoneyMovementRejected,
		ReversedTopic:    cfg.Kafka.Topics.MoneyMovementReversed,
		DeliveryTimeout:  cfg.Kafka.DeliveryTimeout,
	}

	return publisher.NewTransactionPublisher(publisherConfig, logger)
}

func NewKafkaConsumer(cfg *config.Config, services *Services, logger *zap.Logger) (*consumer.TransactionConsumer, error) {
	consumerConfig := &consumer.KafkaConsumerConfig{
		BootstrapServers: cfg.Kafka.BootstrapServers,
		GroupID:          cfg.Kafka.ConsumerGroupID,
		Topic:            cfg.Kafka.Topics.MoneyMovement,
		AutoOffsetReset:  "earliest",
	}

	return consumer.NewTransactionConsumer(consumerConfig, services.Transaction, logger)
}

func NewHTTPServer(cfg *config.Config, logger *zap.Logger) *http.Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(middleware.LoggingMiddleware(logger))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
		})
	})

	router.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ready",
			"timestamp": time.Now().Unix(),
		})
	})

	return &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
}

func RunApplication(
	lc fx.Lifecycle,
	cfg *config.Config,
	logger *zap.Logger,
	server *http.Server,
	kafkaConsumer *consumer.TransactionConsumer,
	kafkaPublisher *publisher.TransactionPublisher,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting Transaction Authorizer",
				zap.String("version", "1.0.0"),
				zap.Int("port", cfg.Server.Port),
			)

			go func() {
				logger.Info("Starting HTTP server", zap.String("addr", server.Addr))
				if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Fatal("HTTP server failed", zap.Error(err))
				}
			}()

			go func() {
				logger.Info("Starting Kafka consumer")
				if err := kafkaConsumer.Start(context.Background()); err != nil {
					logger.Error("Kafka consumer failed", zap.Error(err))
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Shutting down Transaction Authorizer")

			shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()

			kafkaConsumer.Stop()
			kafkaPublisher.Close()

			if err := server.Shutdown(shutdownCtx); err != nil {
				logger.Error("HTTP server shutdown failed", zap.Error(err))
				return err
			}

			logger.Info("Transaction Authorizer stopped")
			return nil
		},
	})

}