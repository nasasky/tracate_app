package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPPort             string
	DatabaseURL          string
	MQTTBroker           string
	MQTTClientID         string
	MQTTUser             string
	MQTTPassword         string
	MQTTStateTopic       string
	MQTTAckTopic         string
	MQTTBindTopic        string
	MQTTCmdTopicFmt      string
	DeviceOfflineTimeout time.Duration
	CommandAckTimeout    time.Duration
	JWTSecret            string
	JWTExpireHours       int
}

func Load() Config {
	offlineSec := getEnvInt("DEVICE_OFFLINE_SECONDS", 15)
	if offlineSec < 5 {
		offlineSec = 5
	}
	ackTimeoutSec := getEnvInt("COMMAND_ACK_TIMEOUT_SECONDS", 10)
	if ackTimeoutSec < 3 {
		ackTimeoutSec = 3
	}
	jwtExpire := getEnvInt("JWT_EXPIRE_HOURS", 24)
	if jwtExpire < 1 {
		jwtExpire = 24
	}

	return Config{
		HTTPPort:             getEnv("HTTP_PORT", ":8080"),
		DatabaseURL:          getEnv("DATABASE_URL", "postgres://postgres:postgres@127.0.0.1:5432/esp32mq?sslmode=disable"),
		MQTTBroker:           getEnv("MQTT_BROKER", "tcp://106.53.203.219:1883"),
		MQTTClientID:         getEnv("MQTT_CLIENT_ID", "esp32mq-backend-001"),
		MQTTUser:             getEnv("MQTT_USER", ""),
		MQTTPassword:         getEnv("MQTT_PASSWORD", ""),
		MQTTStateTopic:       getEnv("MQTT_STATE_TOPIC", "device/+/state"),
		MQTTAckTopic:         getEnv("MQTT_ACK_TOPIC", "device/+/ack"),
		MQTTBindTopic:        getEnv("MQTT_BIND_TOPIC", "device/+/bind"),
		MQTTCmdTopicFmt:      getEnv("MQTT_CMD_TOPIC_FMT", "device/%s/cmd"),
		DeviceOfflineTimeout: time.Duration(offlineSec) * time.Second,
		CommandAckTimeout:    time.Duration(ackTimeoutSec) * time.Second,
		JWTSecret:            getEnv("JWT_SECRET", "esp32mq-dev-secret-change-in-production"),
		JWTExpireHours:       jwtExpire,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
