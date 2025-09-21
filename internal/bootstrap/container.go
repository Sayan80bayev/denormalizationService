package bootstrap

import (
	"denormalizationService/internal/config"
	"fmt"
	"github.com/Sayan80bayev/go-project/pkg/caching"
	"github.com/Sayan80bayev/go-project/pkg/logging"
	"github.com/Sayan80bayev/go-project/pkg/messaging"
	storage "github.com/Sayan80bayev/go-project/pkg/objectStorage"
)

type Container struct {
	Redis       caching.CacheService
	FileStorage storage.FileStorage
	Producer    messaging.Producer
	Consumer    messaging.Consumer
	Config      *config.Config
}

func Init() (*Container, error) {
	logger := logging.GetLogger()

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Fatal("Error loading configuration:", err)
		return nil, err
	}

	// Инициализация Redis
	cacheService, err := initRedis(cfg)
	if err != nil {
		return nil, err
	}

	//Kafka producer
	//producer, err := messaging.NewKafkaProducer(cfg.KafkaBrokers[0], "posts-events")
	//if err != nil {
	//	return nil, err
	//}

	consumer, err := initKafkaConsumer(cfg)
	if err != nil {
		return nil, err
	}

	logger.Info("✅ Dependencies initialized successfully")

	return &Container{
		Redis: cacheService,
		//Producer: producer,
		Consumer: consumer,
		Config:   cfg,
	}, nil
}

func initRedis(cfg *config.Config) (*caching.RedisService, error) {
	logger := logging.GetLogger()
	redisCache, err := caching.NewRedisService(caching.RedisConfig{
		DB:       0,
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPass,
	})

	if err != nil {
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	logger.Info("Redis connected")
	return redisCache, nil
}

func initKafkaConsumer(cfg *config.Config) (*messaging.KafkaConsumer, error) {
	logging.GetLogger().Info("Kafka broker: ", cfg.KafkaBrokers[0])
	consumer, err := messaging.NewKafkaConsumer(messaging.ConsumerConfig{
		BootstrapServers: cfg.KafkaBrokers[0],
		GroupID:          "post-group",
		Topics:           []string{cfg.KafkaTopic},
	})

	if err != nil {
		logging.GetLogger().Fatal("Error initializing Kafka consumer:", err)
		return nil, err
	}

	return consumer, nil
}

// buildJWKSURL собирает полный путь до JWKS эндпоинта Keycloak
//func buildJWKSURL(cfg *config.Config) string {
//	return fmt.Sprintf("%s/realms/%s/protocol/openid-connect/certs", cfg.KeycloakURL, cfg.KeycloakRealm)
//}
