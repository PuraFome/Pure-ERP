package auth

import (
	"fmt"
	"os"
	"time"
)

type SessionConfig struct {
	Idle     time.Duration
	Absolute time.Duration
}

func SessionConfigFromEnv() (SessionConfig, error) {
	idle, err := durationFromEnv("SESSION_IDLE_TIMEOUT", 12*time.Hour)
	if err != nil {
		return SessionConfig{}, err
	}
	absolute, err := durationFromEnv("SESSION_ABSOLUTE_TIMEOUT", 7*24*time.Hour)
	if err != nil {
		return SessionConfig{}, err
	}
	if idle <= 0 || absolute < idle {
		return SessionConfig{}, fmt.Errorf("SESSION_ABSOLUTE_TIMEOUT deve ser maior ou igual a SESSION_IDLE_TIMEOUT")
	}
	return SessionConfig{Idle: idle, Absolute: absolute}, nil
}

func durationFromEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s inválido: use uma duração como 12h", name)
	}
	return duration, nil
}
