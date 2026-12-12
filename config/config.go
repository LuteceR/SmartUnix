package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	LlamaServer    LlamaServerConfig `yaml:"LlamaServer"`
	Qdrant         QdrantConfig      `yaml:"Qdrant"`
	Kafka          KafkaConfig       `yaml:"kafka"`
	Redis          RedisConfig       `yaml:"redis"`
	GoogleAPIKey   string            `yaml:"GOOGLE_API_KEY"`
	EmbeddingModel string            `yaml:"EMBEDDING_MODEL_NAME"`
}

type LlamaServerConfig struct {
	Host  string `yaml:"host"`
	Port  int    `yaml:"port"`
	Model string `yaml:"model"`
}

type QdrantConfig struct {
	Collection string `yaml:"collection"`
	Host       string `yaml:"host"`
	PortHTTP   int    `yaml:"portHTTP"`
	PortgRPC   int    `yaml:"portgRPC"`
	VectorSize int    `yaml:"vector_size"`
}

type KafkaConfig struct {
	Host                string `yaml:"host"`
	Port                int    `yaml:"port"`
	BookUpsertTopicName string `yaml:"book_upsert_topic_name"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)

	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	config.GoogleAPIKey = os.ExpandEnv(config.GoogleAPIKey)
	return &config, nil
}
