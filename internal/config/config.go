package config

import (
	"github.com/Sayan80bayev/go-project/pkg/logging"
	"github.com/spf13/viper"
)

type Config struct {
	Port string `mapstructure:"PORT"`

	RedisAddr string `mapstructure:"REDIS_ADDR"`
	RedisPass string `mapstructure:"REDIS_PASS"`

	KafkaBrokers        []string `mapstructure:"KAFKA_BROKERS"`
	KafkaTopic          string   `mapstructure:"KAFKA_TOPIC"`
	KafkaProducerTopic  string   `mapstructure:"KAFKA_PRODUCER_TOPIC"`
	KafkaConsumerGroup  string   `mapstructure:"KAFKA_CONSUMER_GROUP"`
	KafkaConsumerTopics []string `mapstructure:"KAFKA_CONSUMER_TOPICS"`

	UserServiceURL  string `mapstructure:"USER_SERVICE_URL"`
	UserServiceGRPC string `mapstructure:"USER_SERVICE_GRPC"`
	PostServiceURL  string `mapstructure:"POST_SERVICE_URL"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigFile("config/config.yaml")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		logging.Instance.Errorf("Couldn't load config.yaml: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
