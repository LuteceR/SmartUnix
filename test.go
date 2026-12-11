package main

import (
	"fmt"
	"log"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	LlamaServer  LlamaServerConfig `yaml:"LlamaServer"`
	Qdrant       QdrantConfig      `yaml:"Qdrant"`
	Kafka        KafkaConfig       `yaml:"kafka"`
	Redis        RedisConfig       `yaml:"redis"`
	GoogleAPIKey string            `yaml:"GOOGLE_API_KEY"`
}

type LlamaServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type QdrantConfig struct {
	Host     string `yaml:"host"`
	PortHTTP int    `yaml:"portHTTP"`
	PortgRPC int    `yaml:"portgRPC"`
}

type KafkaConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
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

	return &config, nil
}

func main() {
	cfg, err := LoadConfig("config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	cfg.GoogleAPIKey = os.ExpandEnv(cfg.GoogleAPIKey)
	fmt.Print(cfg.GoogleAPIKey)
}
