package config

import (
	"os"
)

type KafkaConfig struct {
	Brokers []string
	Topic   string
}

func LoadKafkaConfig() KafkaConfig {
	brokersEnv := os.Getenv("KAFKA_BROKERS")
	topic := os.Getenv("KAFKA_TOPIC")

	brokers := []string{}
	if brokersEnv != "" {
		brokers = append(brokers, brokersEnv)
	} else {
		brokers = append(brokers, "localhost:9092") // default broker
	}

	if topic == "" {
		topic = "default_topic" // default topic
	}

	return KafkaConfig{
		Brokers: brokers,
		Topic:   topic,
	}
}